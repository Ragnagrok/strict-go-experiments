package shop

import (
	"fmt"
	"slices"
	"strings"
)

type state string

const (
	draft     state = "draft"
	waiting   state = "waiting" // placed, but there is not enough: nothing is reserved
	placed    state = "placed"
	sending   state = "sending" // a part has left
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

var states = []state{draft, waiting, placed, sending, shipped, cancelled}

// owed says if the customer owes the orders in this state.
func (st state) owed() bool { return st != draft && st != cancelled }

type order struct {
	number   int
	customer *customer
	state    state
	lines    []*line // one for each SKU, in the order they were added
	code     *code   // nil if it has none
	parcels  []parcel
}

// line has, of its item, only the SKU and the quantity while the order is a
// draft: the rest is that of today, until freeze keeps it.
type line struct {
	item
	reserved map[string]Quantity // by warehouse
	sent     Quantity
	returned Quantity
	refunded Money
}

type parcel struct {
	from  string
	items []item
}

func (o *order) is() error { return fmt.Errorf("order %d is %s", o.number, o.state) }

func (o *order) line(sku string) (*line, error) {
	i := slices.IndexFunc(o.lines, func(l *line) bool { return l.sku == sku })
	if i < 0 {
		return nil, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	return o.lines[i], nil
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 })
}

func (s *Shop) order(n int) (*order, error) {
	if n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) draft(n int) (*order, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	if o.state != draft {
		return nil, o.is()
	}
	return o, nil
}

// bill is on the terms of today for a draft, and on those kept for the rest.
func (s *Shop) bill(o *order) bill {
	items := make([]item, len(o.lines))
	for i, l := range o.lines {
		items[i] = l.item
		if o.state == draft {
			items[i] = s.today(l.sku, l.qty)
		}
	}
	c := o.code
	if o.state == draft && c != nil {
		c = s.codes[c.name]
	}
	return newBill(items, c)
}

func (s *Shop) today(sku string, q Quantity) item {
	p := s.products[sku]
	return item{sku: sku, qty: q, name: p.name, price: p.priceFor(q), tax: p.tax, measure: p.measure}
}

// freeze takes an order out of draft, and keeps the terms of this moment.
func (s *Shop) freeze(o *order, to state) {
	b := s.bill(o)
	for i, l := range o.lines {
		l.item = b.lines[i].item
	}
	o.code, o.state = b.code, to
}

func (s *Shop) newOrder(name string) string {
	c, ok := s.customers[name]
	if !ok {
		c = &customer{name: name}
		s.customers[name] = c
	}
	o := &order{number: len(s.orders) + 1, customer: c, state: draft}
	s.orders, c.orders = append(s.orders, o), append(c.orders, o)
	return fmt.Sprintf("order %d\n", o.number)
}

func (s *Shop) add(n int, sku string, q Quantity) (string, error) {
	if _, err := s.order(n); err != nil {
		return "", err
	}
	p, err := s.product(sku)
	if err != nil {
		return "", err
	}
	if err := p.admits(q); err != nil {
		return "", err
	}
	o, err := s.draft(n)
	if err != nil {
		return "", err
	}
	if l, err := o.line(sku); err == nil {
		l.qty += q
	} else {
		o.lines = append(o.lines, &line{item: item{sku: sku, qty: q}})
	}
	return "", nil
}

func (s *Shop) remove(n int, sku string) (string, error) {
	o, err := s.draft(n)
	if err != nil {
		return "", err
	}
	if _, err := o.line(sku); err != nil {
		return "", err
	}
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.sku == sku })
	return "", nil
}

func (s *Shop) useCode(n int, name string) (string, error) {
	if _, err := s.order(n); err != nil {
		return "", err
	}
	c, ok := s.codes[name]
	if !ok {
		return "", fmt.Errorf("no code %s", name)
	}
	o, err := s.draft(n)
	if err != nil {
		return "", err
	}
	o.code = c
	return "", nil
}

func (s *Shop) useNoCode(n int) (string, error) {
	o, err := s.draft(n)
	if err != nil {
		return "", err
	}
	o.code = nil
	return "", nil
}

func (s *Shop) place(n int) (string, error) {
	o, err := s.draft(n)
	if err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", n)
	}
	if err := s.checkLimit(o.customer, s.bill(o).total); err != nil {
		return "", err
	}
	s.freeze(o, waiting)
	if short := s.short(o); short != nil {
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", n, short.sku), nil
	}
	s.reserveAll(o)
	return "", nil
}

// short is the first line of which there is not enough free, or nil.
func (s *Shop) short(o *order) *line {
	for _, l := range o.lines {
		if s.products[l.sku].all().free() < l.qty {
			return l
		}
	}
	return nil
}

func (s *Shop) reserveAll(o *order) {
	for _, l := range o.lines {
		l.reserved = s.reserve(s.products[l.sku], l.qty)
	}
	o.state = placed
}

// placeWaiting places the orders that wait of which there is enough now, and
// says which. It goes after all that may leave more free than there was.
func (s *Shop) placeWaiting() string {
	var out strings.Builder
	s.waiting = slices.DeleteFunc(s.waiting, func(o *order) bool {
		if s.short(o) != nil {
			return false
		}
		s.reserveAll(o)
		fmt.Fprintf(&out, "order %d placed\n", o.number)
		return true
	})
	return out.String()
}

func (s *Shop) shipFrom(n int, w string) (string, error) {
	o, err := s.order(n)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(w); err != nil {
		return "", err
	}
	return s.ship(o, []string{w}, fmt.Errorf("order %d has nothing in %s", n, w))
}

func (s *Shop) shipAll(n int) (string, error) {
	o, err := s.order(n)
	if err != nil {
		return "", err
	}
	return s.ship(o, s.warehouses, fmt.Errorf("order %d has nothing to send", n))
}

// ship sends what the order has in those warehouses, or is the error nothing.
func (s *Shop) ship(o *order, warehouses []string, nothing error) (string, error) {
	if o.state != placed && o.state != sending {
		return "", o.is()
	}
	before := len(o.parcels)
	for _, w := range warehouses {
		if p := s.pack(o, w); len(p.items) > 0 {
			o.parcels = append(o.parcels, p)
		}
	}
	if len(o.parcels) == before {
		return "", nothing
	}
	o.state = shipped
	if slices.ContainsFunc(o.lines, func(l *line) bool { return l.sent < l.qty }) {
		o.state = sending
	}
	return o.showParcels(before), nil
}

// pack takes out of a warehouse what the order has reserved there.
func (s *Shop) pack(o *order, w string) parcel {
	p := parcel{from: w}
	for _, l := range o.lines {
		q := l.reserved[w]
		if q == 0 {
			continue
		}
		s.products[l.sku].put(w, -q, -q)
		delete(l.reserved, w)
		l.sent += q
		packed := l.item
		packed.qty = q
		p.items = append(p.items, packed)
	}
	return p
}

func (s *Shop) cancel(n int) (string, error) {
	o, err := s.order(n)
	if err != nil {
		return "", err
	}
	switch o.state {
	case draft:
		s.freeze(o, cancelled)
	case waiting:
		s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
		o.state = cancelled
	case placed:
		s.release(o)
		o.state = cancelled
	case sending:
		if o.hasReturns() {
			return "", fmt.Errorf("order %d has returns", n)
		}
		s.release(o)
		o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.sent == 0 })
		for _, l := range o.lines {
			l.qty = l.sent
		}
		o.state = shipped
	default:
		return "", o.is()
	}
	return s.placeWaiting(), nil
}

// release ends the reservations of an order.
func (s *Shop) release(o *order) {
	for _, l := range o.lines {
		for w, q := range l.reserved {
			s.products[l.sku].put(w, 0, -q)
		}
		l.reserved = nil
	}
}

func (s *Shop) takeBack(n int, sku string, q Quantity, w string) (string, error) {
	o, err := s.order(n)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(w); err != nil {
		return "", err
	}
	if o.state != sending && o.state != shipped {
		return "", o.is()
	}
	l, err := o.line(sku)
	if err != nil {
		return "", err
	}
	p := s.products[sku]
	if err := p.admits(q); err != nil {
		return "", err
	}
	if l.returned+q > l.sent {
		return "", fmt.Errorf("not enough %s was sent", sku)
	}
	paid := s.bill(o).lines[slices.Index(o.lines, l)].total
	l.returned += q
	refunded := Money(proportion(int64(paid), int64(l.returned), int64(l.qty)))
	refund := refunded - l.refunded
	l.refunded = refunded
	p.put(w, q, 0)
	return fmt.Sprintf("refund %v\n", refund) + s.placeWaiting(), nil
}

func (s *Shop) showOrder(n int) (string, error) {
	o, err := s.order(n)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "order %d %s: %s\n", n, o.customer.name, o.state)
	out.WriteString(s.bill(o).String())
	out.WriteString(o.showParcels(0))
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&out, "returned %s %s %v\n", l.measure.write(l.returned), l.sku, l.refunded)
		}
	}
	return out.String(), nil
}

// showParcels writes the parcels after the first ones.
func (o *order) showParcels(after int) string {
	var out strings.Builder
	for i, p := range o.parcels[after:] {
		var items []string
		for _, it := range p.items {
			items = append(items, it.measure.write(it.qty)+" "+it.sku)
		}
		fmt.Fprintf(&out, "parcel %d from %s: %s\n", after+i+1, p.from, strings.Join(items, ", "))
	}
	return out.String()
}

func (s *Shop) showOrders(shown []state) string {
	var out strings.Builder
	for _, o := range s.orders {
		if slices.Contains(shown, o.state) {
			fmt.Fprintf(&out, "%d %s %s %v\n", o.number, o.customer.name, o.state, s.bill(o).total)
		}
	}
	return out.String()
}
