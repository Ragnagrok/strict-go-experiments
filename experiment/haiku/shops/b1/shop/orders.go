package shop

import (
	"fmt"
	"slices"
	"strings"
)

// state is where an order is: a draft, placed, sending (some of it has left), shipped, cancelled, or waiting: an order
// that was placed but has a line with not that many free yet, so nothing is reserved for it and it waits (see waiting.go).
type state int

const (
	draft state = iota
	placed
	sending
	shipped
	cancelled
	waiting
)

func allStates() []state { return []state{draft, placed, sending, shipped, cancelled, waiting} }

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

// line is one product of an order, with its quantity (thousandths). Its name, unit price and tax rate are the product's
// while the order is a draft; from then on they are frozen in frozenName, frozenPrice and frozenRate. alloc is, by
// warehouse, how many of the quantity (thousandths) are reserved there and not sent yet.
type line struct {
	product     *product
	qty         int
	frozenName  string
	frozenPrice int // cents, a unit
	frozenRate  int // percent
	alloc       []int
	returned    int // thousandths of the quantity that have come back
	given       int // cents given back for those, so far
}

// unsent is how many of the line are reserved and not sent yet, in all the warehouses.
func (l line) unsent() int {
	n := 0
	for _, q := range l.alloc {
		n += q
	}
	return n
}

// sent is how many of the line have left the shop: the quantity, less what is still to send.
func (l line) sent() int { return l.qty - l.unsent() }

// order has its customer, its state, its lines in the order they were added, its code if it has one, and what it has
// sent. While it is a draft the code is codeName's code of today; from then on it is frozenCode. waitedAt is when it
// began to wait, in the order of the shop's waits; it is 0 for an order that has not waited.
type order struct {
	customer   string
	state      state
	lines      []line
	hasCode    bool
	codeName   string
	frozenCode discount
	parcels    []parcel // what has been sent, numbered from 1 in this order
	waitedAt   int
}

func blankOrder(customer string) *order {
	return &order{customer: customer, state: draft, lines: nil, hasCode: false, codeName: "", frozenCode: noDiscount(), parcels: nil, waitedAt: 0}
}

// view is the name, unit price and tax rate of a line now: those of the product while it is a draft, else the frozen ones.
func (o *order) view(l line) (name string, price, rate int) {
	if o.state == draft {
		return l.product.name, l.product.unitPrice(l.qty), l.product.tax
	}
	return l.frozenName, l.frozenPrice, l.frozenRate
}

// freeze keeps what the order costs as it is now: the names, unit prices and tax rates of its lines, and its code.
// It is called while the order is still a draft, as it leaves the draft, and as it begins to wait.
func (s *Shop) freeze(o *order) {
	o.frozenCode = s.codeOf(o)
	for i := range o.lines {
		p := o.lines[i].product
		o.lines[i].frozenName, o.lines[i].frozenPrice, o.lines[i].frozenRate = p.name, p.unitPrice(o.lines[i].qty), p.tax
	}
}

// lineOf is the index of the line of sku, or -1.
func (o *order) lineOf(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.product.sku == sku })
}

// short is the SKU of the first line of the order that has not as many free, in all the warehouses together, as it has
// of its product; false when every line has enough.
func (o *order) short() (string, bool) {
	for _, l := range o.lines {
		if l.qty > l.product.totalFree() {
			return l.product.sku, true
		}
	}
	return "", false
}

// unsent is how many of the order's products are reserved and not sent yet, in all the warehouses.
func (o *order) unsent() int {
	n := 0
	for _, l := range o.lines {
		n += l.unsent()
	}
	return n
}

// reservedIn is how many of the order's products are reserved in warehouse w and not sent yet.
func (o *order) reservedIn(w int) int {
	n := 0
	for _, l := range o.lines {
		n += l.alloc[w]
	}
	return n
}

// reserve takes what the order has out of what is free, each line in the warehouses (see product.split). The caller
// has checked that every line has enough free.
func (o *order) reserve() {
	for i := range o.lines {
		l := &o.lines[i]
		l.alloc = l.product.split(l.qty)
		for w, q := range l.alloc {
			l.product.stock[w].reserved += q
		}
	}
}

func (s *Shop) newOrder(c NewOrder) (string, error) {
	s.orders = append(s.orders, blankOrder(c.Customer))
	s.open(c.Customer)
	return fmt.Sprintf("order %d\n", len(s.orders)), nil
}

func (s *Shop) addLine(c AddLine) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	p, ok := s.products[c.SKU]
	if !ok {
		return "", fmt.Errorf("no product %s", c.SKU)
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	if o.state != draft {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if i := o.lineOf(c.SKU); i >= 0 {
		o.lines[i].qty += c.Qty
		return "", nil
	}
	o.lines = append(o.lines, line{product: p, qty: c.Qty, frozenName: "", frozenPrice: 0, frozenRate: 0, alloc: make([]int, len(s.warehouses)), returned: 0, given: 0})
	return "", nil
}

func (s *Shop) removeLine(c RemoveLine) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	if o.state != draft {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	i := o.lineOf(c.SKU)
	if i < 0 {
		return "", fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return "", nil
}

// place places a draft: it is reserved, if every line has enough free in all the warehouses together. Otherwise it
// waits, with nothing reserved, and writes which product it waits for. Either way its prices are kept as they are now.
// The limit of its customer is checked first, as it would be if it were placed.
func (s *Shop) place(c Place) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	if o.state != draft {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", c.Order)
	}
	if err := s.checkLimit(o); err != nil {
		return "", err
	}
	if sku, short := o.short(); short {
		s.waitCount++
		o.waitedAt = s.waitCount
		s.freeze(o)
		o.state = waiting
		return fmt.Sprintf("order %d waits for %s\n", c.Order, sku), nil
	}
	o.reserve()
	s.freeze(o)
	o.state = placed
	return "", nil
}

// ship sends what a placed or sending order has reserved: in the warehouse it names, or else in all of them, a parcel
// from each one that has some, in the order the warehouses were made. The order is shipped when nothing is left.
func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	only := -1
	if c.Warehouse != "" {
		only = s.warehouseIndex(c.Warehouse)
		if only < 0 {
			return "", fmt.Errorf("no warehouse %s", c.Warehouse)
		}
	}
	if o.state != placed && o.state != sending {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	if only >= 0 && o.reservedIn(only) == 0 {
		return "", fmt.Errorf("order %d has nothing in %s", c.Order, c.Warehouse)
	}
	var out strings.Builder
	for w := range s.warehouses {
		if only >= 0 && w != only {
			continue
		}
		if p, ok := o.sendFrom(w); ok {
			out.WriteString(s.parcelText(len(o.parcels), p))
		}
	}
	o.state = sending
	if o.unsent() == 0 {
		o.state = shipped
	}
	return out.String(), nil
}

// cancel cancels a draft or a waiting order, and ends the reservations of a placed order. A sending order is shipped as
// it is: what has not left is no longer reserved nor in the order, and the lines that are left keep their prices.
func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	switch o.state {
	case draft:
		s.freeze(o)
		o.state = cancelled
	case placed:
		o.release()
		o.state = cancelled
	case waiting:
		o.state = cancelled
	case sending:
		if o.hasReturns() {
			return "", fmt.Errorf("order %d has returns", c.Order)
		}
		for i := range o.lines {
			o.lines[i].qty -= o.lines[i].unsent()
		}
		o.release()
		o.lines = slices.DeleteFunc(o.lines, func(l line) bool { return l.qty == 0 })
		o.state = shipped
	case shipped, cancelled:
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	return "", nil
}

// release ends the reservations of the order: what it has reserved is free again, and its lines stay as they are.
func (o *order) release() {
	for i := range o.lines {
		l := &o.lines[i]
		for w, q := range l.alloc {
			l.product.stock[w].reserved -= q
			l.alloc[w] = 0
		}
	}
}

// show writes the order: its lines, then the code and the net and the tax of each rate when there are any, then the
// total, then its parcels, then what has come back.
func (s *Shop) show(c Show) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	b := s.billOf(o)
	var sb strings.Builder
	fmt.Fprintf(&sb, "order %d %s: %s\n", c.Order, o.customer, o.state)
	for _, r := range b.rows {
		fmt.Fprintf(&sb, "  %s x %s %s %s = %s\n", qtyText(r.qty, r.kg), r.sku, r.name, formatAmount(r.price), formatAmount(r.gross))
	}
	if b.hasCode {
		fmt.Fprintf(&sb, "code %s -%s\n", b.codeName, formatAmount(b.discount))
	}
	if b.hasCode || len(b.taxes) > 0 {
		fmt.Fprintf(&sb, "net %s\n", formatAmount(b.net))
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&sb, "tax %d%% %s\n", t.rate, formatAmount(t.amount))
	}
	fmt.Fprintf(&sb, "total %s\n", formatAmount(b.total))
	for i, p := range o.parcels {
		sb.WriteString(s.parcelText(i+1, p))
	}
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&sb, "returned %s %s %s\n", qtyText(l.returned, l.product.kg), l.product.sku, formatAmount(l.given))
		}
	}
	return sb.String(), nil
}

// hasReturns says whether anything of the order has come back.
func (o *order) hasReturns() bool {
	for _, l := range o.lines {
		if l.returned > 0 {
			return true
		}
	}
	return false
}

// givenBack is what has been given back to the customer for the order's returns, in cents.
func (o *order) givenBack() int {
	n := 0
	for _, l := range o.lines {
		n += l.given
	}
	return n
}

// listOrders has a line for each order, by number, with its customer, state and total.
func (s *Shop) listOrders(c Orders) (string, error) {
	var b strings.Builder
	for i, o := range s.orders {
		if c.Only && o.state != c.State {
			continue
		}
		fmt.Fprintf(&b, "%d %s %s %s\n", i+1, o.customer, o.state, formatAmount(s.billOf(o).total))
	}
	return b.String(), nil
}
