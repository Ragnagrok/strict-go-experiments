package shop

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// state is where an order is.
type state int

const (
	draft state = iota
	placed
	sending // some of it has left, and some has not
	shipped
	cancelled
	waiting // there is not enough of some line: nothing of the order is reserved, and it waits for more
)

func (st state) String() string {
	switch st {
	case draft:
		return "draft"
	case placed:
		return "placed"
	case sending:
		return "sending"
	case shipped:
		return "shipped"
	case cancelled:
		return "cancelled"
	case waiting:
		return "waiting"
	default:
		panic(fmt.Sprintf("no such state: %d", int(st)))
	}
}

// order is a customer's order. Its lines are in the order they were added. While it is a draft, its
// code is the one there is now; after that, frozen is the code as it was when the order left the draft.
// While it is placed or sending, holds is what is still reserved for it, and parcels is what has left.
type order struct {
	customer string
	state    state
	lines    []line
	code     string // the code the order uses, "" for none
	frozen   Code
	holds    []hold
	parcels  []parcel   // in the order they left, numbered from 1
	returns  []returned // what has come back, one for each SKU that has any
	waitedAt int        // the count of waits when it began to wait; 0 if it has not waited
}

// line is some of a SKU in an order. While the order is a draft, its name, price and tax are those of
// the product now; after that, they are those of the moment the order left the draft.
type line struct {
	sku   string
	qty   quantity
	name  string
	price int // the unit price, in cents
	tax   int // a percent
}

// hold is some of a SKU that is reserved for an order, in one warehouse.
type hold struct {
	sku string
	wh  string
	qty quantity
}

// parcel is what left one warehouse at once, in the order of the lines of the order.
type parcel struct {
	from  string
	items []item
}

// item is some of a SKU in a parcel.
type item struct {
	sku string
	qty quantity
}

// newOrder is a new draft order with no lines and no code.
func newOrder(customer string) order {
	return order{
		customer: customer,
		state:    draft,
		lines:    nil,
		code:     "",
		frozen:   Code{Name: "", Off: Off{Percent: false, Value: 0}, SKUs: nil},
		holds:    nil,
		parcels:  nil,
		returns:  nil,
		waitedAt: 0,
	}
}

// heldAt is how much of a SKU the order has reserved in a warehouse.
func (o *order) heldAt(sku, wh string) quantity {
	n := quantity(0)
	for _, h := range o.holds {
		if h.sku == sku && h.wh == wh {
			n += h.qty
		}
	}
	return n
}

// heldFor is how much of a SKU the order has reserved, in all the warehouses.
func (o *order) heldFor(sku string) quantity {
	n := quantity(0)
	for _, h := range o.holds {
		if h.sku == sku {
			n += h.qty
		}
	}
	return n
}

// heldIn says whether the order has anything reserved in a warehouse.
func (o *order) heldIn(wh string) bool {
	return slices.ContainsFunc(o.holds, func(h hold) bool { return h.wh == wh })
}

// settle makes an order shipped when nothing of it is reserved any more, and sending while something is.
func (o *order) settle() {
	if len(o.holds) == 0 {
		o.state = shipped
	} else {
		o.state = sending
	}
}

// shippedLines are the lines of a sending order as far as it has left: what is still reserved is not in it.
func (o *order) shippedLines() []line {
	var ls []line
	for _, l := range o.lines {
		if n := l.qty - o.heldFor(l.sku); n > 0 {
			l.qty = n
			ls = append(ls, l)
		}
	}
	return ls
}

// index says where order n is in s.orders.
func (s *Shop) index(n int) (int, error) {
	if n < 1 || n > len(s.orders) {
		return 0, fmt.Errorf("no order %d", n)
	}
	return n - 1, nil
}

// current is a line with the name, unit price and tax that its product has now.
func (s *Shop) current(l line) line {
	p, ok := s.products[l.sku]
	if !ok {
		return l
	}
	return line{sku: l.sku, qty: l.qty, name: p.name, price: p.unitPrice(l.qty), tax: p.tax}
}

// view is the lines of an order, with the names, prices and taxes that they show.
func (s *Shop) view(o order) []line {
	ls := make([]line, 0, len(o.lines))
	for _, l := range o.lines {
		if o.state == draft {
			ls = append(ls, s.current(l))
		} else {
			ls = append(ls, l)
		}
	}
	return ls
}

// freeze makes the order keep the names, prices, taxes and code that it has now.
func (s *Shop) freeze(o *order) {
	for j := range o.lines {
		o.lines[j] = s.current(o.lines[j])
	}
	if o.code != "" {
		o.frozen = s.codes[o.code]
	}
}

func (s *Shop) open(c Open) string {
	s.orders = append(s.orders, newOrder(c.Customer))
	s.accountOf(c.Customer)
	return fmt.Sprintf("order %d\n", len(s.orders))
}

func (s *Shop) add(c Add) error {
	i, err := s.index(c.Order)
	if err != nil {
		return err
	}
	if _, ok := s.products[c.SKU]; !ok {
		return fmt.Errorf("no product %s", c.SKU)
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	o := &s.orders[i]
	if o.state != draft {
		return fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if j := slices.IndexFunc(o.lines, func(l line) bool { return l.sku == c.SKU }); j >= 0 {
		o.lines[j].qty += c.Qty
	} else {
		o.lines = append(o.lines, line{sku: c.SKU, qty: c.Qty, name: "", price: 0, tax: 0})
	}
	return nil
}

func (s *Shop) remove(c Remove) error {
	i, err := s.index(c.Order)
	if err != nil {
		return err
	}
	o := &s.orders[i]
	if o.state != draft {
		return fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	j := slices.IndexFunc(o.lines, func(l line) bool { return l.sku == c.SKU })
	if j < 0 {
		return fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	o.lines = slices.Delete(o.lines, j, j+1)
	return nil
}

// use gives a draft the code that it is to have, or none.
func (s *Shop) use(c Use) error {
	i, err := s.index(c.Order)
	if err != nil {
		return err
	}
	if _, ok := s.codes[c.Code]; c.Code != "" && !ok {
		return fmt.Errorf("no code %s", c.Code)
	}
	o := &s.orders[i]
	if o.state != draft {
		return fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	o.code = c.Code
	return nil
}

// allocate says what to reserve for qty of a SKU: all of it in the first warehouse, in the order they
// were made, that has all of it free; else what each warehouse has free, in that order, until there is
// enough. It says false when there is not enough in all of them together.
func (s *Shop) allocate(sku string, qty quantity) ([]hold, bool) {
	p, ok := s.products[sku]
	if !ok {
		return nil, false
	}
	for _, wh := range s.warehouses {
		if p.free(wh) >= qty {
			return []hold{{sku: sku, wh: wh, qty: qty}}, true
		}
	}
	var holds []hold
	left := qty
	for _, wh := range s.warehouses {
		if take := min(p.free(wh), left); take > 0 {
			holds = append(holds, hold{sku: sku, wh: wh, qty: take})
			left -= take
		}
	}
	return holds, left == 0
}

// allocateAll says what to reserve for all the lines of an order. It says the SKU of the first of its lines,
// in the order they were added, that has not enough free; and "" when all of them have enough.
func (s *Shop) allocateAll(lines []line) ([]hold, string) {
	var holds []hold
	for _, l := range lines {
		hs, ok := s.allocate(l.sku, l.qty)
		if !ok {
			return nil, l.sku
		}
		holds = append(holds, hs...)
	}
	return holds, ""
}

// reserve makes an order placed, with these holds.
func (s *Shop) reserve(o *order, holds []hold) {
	for _, h := range holds {
		s.adjust(h.sku, h.wh, 0, h.qty)
	}
	o.holds = holds
	o.state = placed
}

// checkLimit is the error of a customer who would owe more with this order than their limit.
func (s *Shop) checkLimit(o order) error {
	a := s.customers[o.customer]
	if !a.limited {
		return nil
	}
	if owed := s.owed(o.customer) + s.billOf(o).total; owed > a.limit {
		return fmt.Errorf("%s would owe %s, over %s", o.customer, money(owed), money(a.limit))
	}
	return nil
}

// place reserves what a draft has. When there is not enough of some line, the order waits instead, with
// what it has now as its prices, and nothing reserved for it.
func (s *Shop) place(c Place) (string, error) {
	i, err := s.index(c.Order)
	if err != nil {
		return "", err
	}
	o := &s.orders[i]
	if o.state != draft {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", c.Order)
	}
	holds, short := s.allocateAll(o.lines)
	if err := s.checkLimit(*o); err != nil {
		return "", err
	}
	s.freeze(o)
	if short != "" {
		s.waits++
		o.state, o.waitedAt = waiting, s.waits
		return fmt.Sprintf("order %d waits for %s\n", c.Order, short), nil
	}
	s.reserve(o, holds)
	return "", nil
}

// afterChange writes what a command wrote, said, and then a line for each order that waits and now has enough
// of every line, as placed: from the one that began to wait first. One that still has not enough goes on waiting.
func (s *Shop) afterChange(said string) string {
	var b strings.Builder
	b.WriteString(said)
	var queue []int
	for i, o := range s.orders {
		if o.state == waiting {
			queue = append(queue, i)
		}
	}
	slices.SortFunc(queue, func(x, y int) int {
		return cmp.Compare(s.orders[x].waitedAt, s.orders[y].waitedAt)
	})
	for _, i := range queue {
		o := &s.orders[i]
		holds, short := s.allocateAll(o.lines)
		if short != "" {
			continue
		}
		s.reserve(o, holds)
		fmt.Fprintf(&b, "order %d placed\n", i+1)
	}
	return b.String()
}

// send ships what a placed or sending order has reserved in one warehouse, as a parcel, and writes the
// parcel. It writes nothing when there is nothing there.
func (s *Shop) send(o *order, wh string, out *strings.Builder) {
	var items []item
	for _, l := range o.lines {
		if n := o.heldAt(l.sku, wh); n > 0 {
			items = append(items, item{sku: l.sku, qty: n})
			s.adjust(l.sku, wh, -n, -n)
		}
	}
	o.holds = slices.DeleteFunc(o.holds, func(h hold) bool { return h.wh == wh })
	if len(items) == 0 {
		return
	}
	o.parcels = append(o.parcels, parcel{from: wh, items: items})
	out.WriteString(s.parcelLine(len(o.parcels), o.parcels[len(o.parcels)-1]))
}

// parcelLine writes a parcel with its number, as in "parcel 1 from MAIN: 2 APPLE, 1 PEN".
func (s *Shop) parcelLine(number int, pc parcel) string {
	texts := make([]string, 0, len(pc.items))
	for _, it := range pc.items {
		texts = append(texts, fmt.Sprintf("%s %s", s.qtyText(it.sku, it.qty), it.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", number, pc.from, strings.Join(texts, ", "))
}

// ship sends all that the order has reserved, a parcel from each warehouse, in the order they were made.
func (s *Shop) ship(c Ship) (string, error) {
	i, err := s.index(c.Order)
	if err != nil {
		return "", err
	}
	o := &s.orders[i]
	if o.state != placed && o.state != sending {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	var out strings.Builder
	for _, wh := range s.warehouses {
		s.send(o, wh, &out)
	}
	o.settle()
	return out.String(), nil
}

// shipFrom sends what the order has reserved in one warehouse.
func (s *Shop) shipFrom(c ShipFrom) (string, error) {
	i, err := s.index(c.Order)
	if err != nil {
		return "", err
	}
	if !s.hasWarehouse(c.Warehouse) {
		return "", fmt.Errorf("no warehouse %s", c.Warehouse)
	}
	o := &s.orders[i]
	if o.state != placed && o.state != sending {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if !o.heldIn(c.Warehouse) {
		return "", fmt.Errorf("order %d has nothing in %s", c.Order, c.Warehouse)
	}
	var out strings.Builder
	s.send(o, c.Warehouse, &out)
	o.settle()
	return out.String(), nil
}

// unreserve ends the reservations of an order: what it had reserved is free again.
func (s *Shop) unreserve(o *order) {
	for _, h := range o.holds {
		s.adjust(h.sku, h.wh, 0, -h.qty)
	}
	o.holds = nil
}

func (s *Shop) cancel(c Cancel) error {
	i, err := s.index(c.Order)
	if err != nil {
		return err
	}
	o := &s.orders[i]
	if o.state != draft && o.state != placed && o.state != sending && o.state != waiting {
		return fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if o.hasReturns() {
		return fmt.Errorf("order %d has returns", c.Order)
	}
	if o.state == draft {
		s.freeze(o)
		o.state = cancelled
		return nil
	}
	if o.state == sending {
		// what has left stays in the order; what has not is taken out of it
		o.lines = o.shippedLines()
		s.unreserve(o)
		o.state = shipped
		return nil
	}
	s.unreserve(o)
	o.state = cancelled
	return nil
}

// show writes an order: its lines, the code and the taxes, its total, and the parcels that have left.
func (s *Shop) show(c Show) (string, error) {
	i, err := s.index(c.Order)
	if err != nil {
		return "", err
	}
	o := s.orders[i]
	b := s.billOf(o)
	var w strings.Builder
	fmt.Fprintf(&w, "order %d %s: %s\n", c.Order, o.customer, o.state)
	for _, p := range b.lines {
		fmt.Fprintf(&w, "  %s x %s %s %s = %s\n", s.qtyText(p.line.sku, p.line.qty), p.line.sku, p.line.name, money(p.line.price), money(p.gross))
	}
	if b.code != "" {
		fmt.Fprintf(&w, "code %s -%s\n", b.code, money(b.off))
	}
	if b.code != "" || len(b.taxes) > 0 {
		fmt.Fprintf(&w, "net %s\n", money(b.net))
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&w, "tax %d%% %s\n", t.rate, money(t.cents))
	}
	fmt.Fprintf(&w, "total %s\n", money(b.total))
	for n, pc := range o.parcels {
		w.WriteString(s.parcelLine(n+1, pc))
	}
	for _, l := range o.lines {
		if r := o.returnOf(l.sku); r.qty > 0 {
			fmt.Fprintf(&w, "returned %s %s %s\n", s.qtyText(l.sku, r.qty), l.sku, money(r.given))
		}
	}
	return w.String(), nil
}

// listOrders writes a line for each order, or only for those in the state wanted when filter is set.
func (s *Shop) listOrders(filter bool, want state) string {
	var b strings.Builder
	for i, o := range s.orders {
		if filter && o.state != want {
			continue
		}
		fmt.Fprintf(&b, "%d %s %s %s\n", i+1, o.customer, o.state, money(s.billOf(o).total))
	}
	return b.String()
}
