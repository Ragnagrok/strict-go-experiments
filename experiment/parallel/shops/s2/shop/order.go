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
	sending   state = "sending" // a part has left, and a part has not
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

func readState(s string) (state, bool) {
	return state(s), slices.Contains([]state{draft, waiting, placed, sending, shipped, cancelled}, state(s))
}

// owed says if the customer owes an order in this state.
func (s state) owed() bool { return s != draft && s != cancelled }

type order struct {
	number   int
	customer *customer
	state    state
	lines    []*line // in the order they were added, one for each product
	code     *code   // that of the shop while it is a draft, and then a copy; nil for none
	parcels  []parcel
}

type line struct {
	product  *product
	qty      Qty
	terms    terms          // once it is not a draft: see termsOf
	reserved map[string]Qty // by warehouse, only those that have some
	sent     Qty
	returned Qty
	refunded Money
}

type parcel struct {
	warehouse string
	items     []item
}

type item struct {
	product *product
	qty     Qty
}

func (o *order) termsOf(l *line) terms {
	if o.state == draft {
		return l.product.terms(l.qty)
	}
	return l.terms
}

// leaveDraft keeps the names, the prices and the code of now.
func (o *order) leaveDraft(to state) {
	for _, l := range o.lines {
		l.terms = l.product.terms(l.qty)
	}
	if o.code != nil {
		now := *o.code
		o.code = &now
	}
	o.state = to
}

func (o *order) errState() error { return fmt.Errorf("order %d is %s", o.number, o.state) }

func (o *order) lineOf(sku string) (*line, error) {
	for _, l := range o.lines {
		if l.product.sku == sku {
			return l, nil
		}
	}
	return nil, fmt.Errorf("order %d has no %s", o.number, sku)
}

// lacks gives the first product of which there is not enough free, or nil.
func (o *order) lacks() *product {
	for _, l := range o.lines {
		if l.product.all().free() < l.qty {
			return l.product
		}
	}
	return nil
}

// reserve is for a line of which there is enough free in all the warehouses together.
func (l *line) reserve(warehouses []string) {
	hold := func(w string, qty Qty) {
		l.product.change(w, 0, qty)
		l.reserved[w] = qty
	}
	for _, w := range warehouses {
		if l.product.stock[w].free() >= l.qty {
			hold(w, l.qty)
			return
		}
	}
	left := l.qty
	for _, w := range warehouses {
		if qty := min(left, l.product.stock[w].free()); qty > 0 {
			hold(w, qty)
			left -= qty
		}
	}
}

func (l *line) release() {
	for w, qty := range l.reserved {
		l.product.change(w, 0, -qty)
	}
	clear(l.reserved)
}

// send makes the parcel of what is reserved in a warehouse, or says false if there is nothing.
func (o *order) send(warehouse string) (parcel, bool) {
	p := parcel{warehouse: warehouse, items: nil}
	for _, l := range o.lines {
		qty, ok := l.reserved[warehouse]
		if !ok {
			continue
		}
		l.product.change(warehouse, -qty, -qty)
		delete(l.reserved, warehouse)
		l.sent += qty
		p.items = append(p.items, item{product: l.product, qty: qty})
	}
	if len(p.items) == 0 {
		return p, false
	}
	o.parcels = append(o.parcels, p)
	return p, true
}

func (o *order) allSent() bool {
	return !slices.ContainsFunc(o.lines, func(l *line) bool { return l.sent < l.qty })
}

func (p parcel) write(number int) string {
	var items []string
	for _, i := range p.items {
		items = append(items, i.product.write(i.qty)+" "+i.product.sku)
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", number, p.warehouse, strings.Join(items, ", "))
}

func (s *Shop) order(number int) (*order, error) {
	if number > len(s.orders) {
		return nil, fmt.Errorf("no order %d", number)
	}
	return s.orders[number-1], nil
}

func (s *Shop) reserve(o *order) {
	for _, l := range o.lines {
		l.reserve(s.warehouses)
	}
	o.state = placed
}

// placeWaiting is for when there may be more free than before. It says which orders are placed.
func (s *Shop) placeWaiting() string {
	var out strings.Builder
	var still []*order
	for _, o := range s.waiting {
		if o.lacks() != nil {
			still = append(still, o)
			continue
		}
		s.reserve(o)
		fmt.Fprintf(&out, "order %d placed\n", o.number)
	}
	s.waiting = still
	return out.String()
}

func (c newOrder) do(s *Shop) (string, error) {
	who, ok := s.customers[c.customer]
	if !ok {
		who = &customer{name: c.customer, orders: nil, paid: 0, limit: nil}
		s.customers[c.customer] = who
	}
	o := &order{number: len(s.orders) + 1, customer: who, state: draft, lines: nil, code: nil, parcels: nil}
	s.orders = append(s.orders, o)
	who.orders = append(who.orders, o)
	return fmt.Sprintf("order %d\n", o.number), nil
}

func (c addLine) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.qty); err != nil {
		return "", err
	}
	if o.state != draft {
		return "", o.errState()
	}
	if l, err := o.lineOf(c.sku); err == nil {
		l.qty += c.qty
		return "", nil
	}
	o.lines = append(o.lines, &line{product: p, qty: c.qty, terms: terms{name: "", price: 0, tax: 0},
		reserved: map[string]Qty{}, sent: 0, returned: 0, refunded: 0})
	return "", nil
}

func (c removeLine) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	if o.state != draft {
		return "", o.errState()
	}
	gone, err := o.lineOf(c.sku)
	if err != nil {
		return "", err
	}
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l == gone })
	return "", nil
}

func (c useCode) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	var used *code
	if c.code != "" {
		found, ok := s.codes[c.code]
		if !ok {
			return "", fmt.Errorf("no code %s", c.code)
		}
		used = found
	}
	if o.state != draft {
		return "", o.errState()
	}
	o.code = used
	return "", nil
}

func (c placeOrder) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	if o.state != draft {
		return "", o.errState()
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	if err := o.customer.checkLimit(o); err != nil {
		return "", err
	}
	if p := o.lacks(); p != nil {
		o.leaveDraft(waiting)
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, p.sku), nil
	}
	o.leaveDraft(placed)
	s.reserve(o)
	return "", nil
}

func (c shipOrder) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	from := s.warehouses
	if c.warehouse != "" {
		if err := s.checkWarehouse(c.warehouse); err != nil {
			return "", err
		}
		from = []string{c.warehouse}
	}
	if o.state != placed && o.state != sending {
		return "", o.errState()
	}
	var out strings.Builder
	for _, w := range from {
		if p, ok := o.send(w); ok {
			out.WriteString(p.write(len(o.parcels)))
		}
	}
	if out.Len() == 0 {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.warehouse)
	}
	o.state = sending
	if o.allSent() {
		o.state = shipped
	}
	return out.String(), nil
}

func (c cancelOrder) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	switch o.state {
	case draft:
		o.leaveDraft(cancelled)
	case waiting:
		s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
		o.state = cancelled
	case placed:
		for _, l := range o.lines {
			l.release()
		}
		o.state = cancelled
	case sending:
		if slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 }) {
			return "", fmt.Errorf("order %d has returns", o.number)
		}
		for _, l := range o.lines {
			l.release()
			l.qty = l.sent
		}
		o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.qty == 0 })
		o.state = shipped
	case shipped, cancelled:
		return "", o.errState()
	}
	return s.placeWaiting(), nil
}

func (c returnGoods) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.warehouse); err != nil {
		return "", err
	}
	if o.state != sending && o.state != shipped {
		return "", o.errState()
	}
	l, err := o.lineOf(c.sku)
	if err != nil {
		return "", err
	}
	if err := l.product.checkQty(c.qty); err != nil {
		return "", err
	}
	if l.returned+c.qty > l.sent {
		return "", fmt.Errorf("not enough %s was sent", c.sku)
	}
	l.product.change(c.warehouse, c.qty, 0)
	l.returned += c.qty
	paid := o.bill().lines[slices.Index(o.lines, l)].paid()
	before := l.refunded
	l.refunded = Money(mulDiv(int64(paid), int64(l.returned), int64(l.qty)))
	return fmt.Sprintf("refund %s\n", l.refunded-before) + s.placeWaiting(), nil
}

func (c showOrder) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "order %d %s: %s\n", o.number, o.customer.name, o.state)
	out.WriteString(o.writeBill())
	for i, p := range o.parcels {
		out.WriteString(p.write(i + 1))
	}
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&out, "returned %s %s %s\n", l.product.write(l.returned), l.product.sku, l.refunded)
		}
	}
	return out.String(), nil
}

func (c listOrders) do(s *Shop) (string, error) {
	var out strings.Builder
	for _, o := range s.orders {
		if c.state == "" || c.state == o.state {
			fmt.Fprintf(&out, "%d %s %s %s\n", o.number, o.customer.name, o.state, o.bill().total)
		}
	}
	return out.String(), nil
}
