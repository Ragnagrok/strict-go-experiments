package shop

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// State is where an order is: a draft, placed, sending (a part of it has left), shipped, cancelled, or waiting for
// stock, which is placed as soon as there is enough of every line.
type State int

// The states of an order.
const (
	Draft State = iota
	Placed
	Sending
	Shipped
	Cancelled
	Waiting
)

var stateNames = [...]string{"draft", "placed", "sending", "shipped", "cancelled", "waiting"}

func (st State) String() string { return stateNames[st] }

func isState(name string) bool { return slices.Contains(stateNames[:], name) }

// order is a customer's order: its number, its lines in the order they were added, the code it uses, and its parcels.
// waited is the place in the line of those that wait for stock, from 1: the one that began to wait first has the least.
type order struct {
	number     int
	customer   string
	state      State
	waited     int
	lines      []*line
	code       string    // "" for none
	frozenCode *discount // the discount of code when the order left the draft state
	parcels    []parcel
}

// line is a product and how much of it an order has. Its name, unit price and tax are frozen when the order
// leaves the draft state; until then the product's of now are the ones shown. alloc is how much of it is reserved in
// each warehouse and not yet sent.
type line struct {
	sku   string
	qty   Qty
	name  string
	price Money
	tax   int
	alloc map[string]Qty
	// returned is how much of the line came back, and refunded what was given back for it.
	returned Qty
	refunded Money
}

// reserved is how much of the line is reserved and not yet sent.
func (l *line) reserved() Qty {
	var n Qty
	for _, q := range l.alloc {
		n += q
	}
	return n
}

// parcel is what one warehouse sent in one go: its lines, as "2 APPLE", in the order of the order's lines.
type parcel struct {
	from  string
	items []string
}

// text is the line the shop writes for the parcel with number num.
func (p parcel) text(num int) string {
	return fmt.Sprintf("parcel %d from %s: %s\n", num, p.from, strings.Join(p.items, ", "))
}

// shown is a line of an order as the shop writes it.
type shown struct {
	sku, name string
	qty       Qty
	price     Money
	tax       int
}

func (s *Shop) findOrder(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

// stateError says that an order is not in the state a command needs.
func stateError(n int, st State) error { return fmt.Errorf("order %d is %s", n, st) }

func (s *Shop) newOrder(customer string) string {
	s.openAccount(customer)
	s.orders = append(s.orders, &order{number: len(s.orders) + 1, customer: customer})
	return fmt.Sprintf("order %d\n", len(s.orders))
}

func (s *Shop) add(n int, sku string, qty Qty) error {
	o, err := s.findOrder(n)
	if err != nil {
		return err
	}
	p, err := s.findProduct(sku)
	if err != nil {
		return err
	}
	if err := p.checkQty(sku, qty); err != nil {
		return err
	}
	if o.state != Draft {
		return stateError(n, o.state)
	}
	for _, l := range o.lines {
		if l.sku == sku {
			l.qty += qty
			return nil
		}
	}
	o.lines = append(o.lines, &line{sku: sku, qty: qty})
	return nil
}

func (s *Shop) remove(n int, sku string) error {
	o, err := s.findOrder(n)
	if err != nil {
		return err
	}
	if o.state != Draft {
		return stateError(n, o.state)
	}
	i := slices.IndexFunc(o.lines, func(l *line) bool { return l.sku == sku })
	if i < 0 {
		return fmt.Errorf("order %d has no %s", n, sku)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

// use gives an order the discount of a code, or none when code is "". Another code takes the place of the one it had.
func (s *Shop) use(n int, code string) error {
	o, err := s.findOrder(n)
	if err != nil {
		return err
	}
	if code != "" {
		if _, ok := s.codes[code]; !ok {
			return fmt.Errorf("no code %s", code)
		}
	}
	if o.state != Draft {
		return stateError(n, o.state)
	}
	o.code = code
	return nil
}

// place reserves what the order has, a line after another, each in the warehouses that have it. A line that has not
// that many free makes the order wait instead: nothing is reserved, the line that is short is named, and the order
// has the prices of this moment. The limit of the customer is looked at either way.
func (s *Shop) place(n int) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	if o.state != Draft {
		return "", stateError(n, o.state)
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", n)
	}
	allocs, short := s.allocateLines(o)
	if err := s.checkLimit(o); err != nil {
		return "", err
	}
	s.freeze(o)
	if short != "" {
		s.waiting++
		o.state, o.waited = Waiting, s.waiting
		return fmt.Sprintf("order %d waits for %s\n", n, short), nil
	}
	s.reserve(o, allocs)
	o.state = Placed
	return "", nil
}

// allocateLines says from where each line of an order would be reserved. short is the SKU of the first line that has
// not that much free, or "" when every line has.
func (s *Shop) allocateLines(o *order) (allocs []map[string]Qty, short string) {
	allocs = make([]map[string]Qty, len(o.lines))
	for i, l := range o.lines {
		alloc, ok := s.allocate(s.products[l.sku], l.qty)
		if !ok && short == "" {
			short = l.sku
		}
		allocs[i] = alloc
	}
	return allocs, short
}

// reserve reserves each line of an order in the warehouses that allocs names.
func (s *Shop) reserve(o *order, allocs []map[string]Qty) {
	for i, l := range o.lines {
		p := s.products[l.sku]
		for w, q := range allocs[i] {
			p.reserved[w] += q
		}
		l.alloc = allocs[i]
	}
}

// placeWaiting is run after each receive, return and cancel: the orders that wait are looked at, from the one that
// began to wait first, and each one that now has enough of every line is placed. It writes a line for each one placed.
func (s *Shop) placeWaiting() string {
	waiting := slices.DeleteFunc(slices.Clone(s.orders), func(o *order) bool { return o.state != Waiting })
	slices.SortFunc(waiting, func(a, b *order) int { return cmp.Compare(a.waited, b.waited) })
	var out strings.Builder
	for _, o := range waiting {
		if allocs, short := s.allocateLines(o); short == "" {
			s.reserve(o, allocs)
			o.state = Placed
			fmt.Fprintf(&out, "order %d placed\n", o.number)
		}
	}
	return out.String()
}

// ship sends what a placed or sending order has reserved in warehouse w, or in every warehouse when w is "": a parcel
// from each one that has some, in the order the warehouses were made. It writes the parcels it sends.
func (s *Shop) ship(n int, w string) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	if w != "" {
		if err := s.findWarehouse(w); err != nil {
			return "", err
		}
	}
	if o.state != Placed && o.state != Sending {
		return "", stateError(n, o.state)
	}
	if w != "" && !o.reservedIn(w) {
		return "", fmt.Errorf("order %d has nothing in %s", n, w)
	}
	var out strings.Builder
	for _, from := range s.warehouses {
		if w != "" && from != w {
			continue
		}
		var items []string
		for _, l := range o.lines {
			q := l.alloc[from]
			if q == 0 {
				continue
			}
			p := s.products[l.sku]
			items = append(items, p.count(q)+" "+l.sku)
			p.stock[from] -= q
			p.reserved[from] -= q
			delete(l.alloc, from)
		}
		if len(items) == 0 {
			continue
		}
		o.parcels = append(o.parcels, parcel{from: from, items: items})
		out.WriteString(o.parcels[len(o.parcels)-1].text(len(o.parcels)))
	}
	o.state = Sending
	if !o.anyReserved() {
		o.state = Shipped
	}
	return out.String(), nil
}

// reservedIn says whether the order has something reserved in warehouse w.
func (o *order) reservedIn(w string) bool {
	for _, l := range o.lines {
		if l.alloc[w] > 0 {
			return true
		}
	}
	return false
}

// anyReserved says whether the order has anything reserved, that is, anything yet to leave.
func (o *order) anyReserved() bool {
	for _, l := range o.lines {
		if l.reserved() > 0 {
			return true
		}
	}
	return false
}

// cancel cancels a draft, a waiting order, or a placed order, whose reservations end. A sending order ends as
// shipped: what has not left is no longer reserved nor in the order, and what did leave stays, at the prices it had.
func (s *Shop) cancel(n int) error {
	o, err := s.findOrder(n)
	if err != nil {
		return err
	}
	if o.state != Draft && o.state != Placed && o.state != Sending && o.state != Waiting {
		return stateError(n, o.state)
	}
	if o.hasReturns() {
		return fmt.Errorf("order %d has returns", n)
	}
	switch o.state {
	case Draft:
		s.freeze(o)
		o.state = Cancelled
	case Waiting:
		o.state = Cancelled
	case Placed:
		s.unreserve(o)
		o.state = Cancelled
	case Sending:
		for _, l := range o.lines {
			l.qty -= l.reserved()
		}
		s.unreserve(o)
		o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.qty == 0 })
		o.state = Shipped
	}
	return nil
}

// unreserve takes back everything the order has reserved.
func (s *Shop) unreserve(o *order) {
	for _, l := range o.lines {
		p := s.products[l.sku]
		for w, q := range l.alloc {
			p.reserved[w] -= q
		}
		l.alloc = nil
	}
}

func (s *Shop) show(n int) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	b := s.billOf(o)
	var out strings.Builder
	fmt.Fprintf(&out, "order %d %s: %s\n", n, o.customer, o.state)
	for _, v := range b.lines {
		fmt.Fprintf(&out, "  %s x %s %s %s = %s\n", s.products[v.sku].count(v.qty), v.sku, v.name, v.price, v.cost())
	}
	if b.code != "" {
		fmt.Fprintf(&out, "code %s -%s\n", b.code, b.discount)
	}
	if b.code != "" || len(b.taxes) > 0 {
		fmt.Fprintf(&out, "net %s\n", b.net)
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&out, "tax %d%% %s\n", t.rate, t.amount)
	}
	fmt.Fprintf(&out, "total %s\n", b.total)
	for i, p := range o.parcels {
		out.WriteString(p.text(i + 1))
	}
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&out, "returned %s %s %s\n", s.products[l.sku].count(l.returned), l.sku, l.refunded)
		}
	}
	return out.String(), nil
}

// list writes the orders by number: those in the state only, or all of them when only is "".
func (s *Shop) list(only string) string {
	var b strings.Builder
	for i, o := range s.orders {
		if only != "" && o.state.String() != only {
			continue
		}
		fmt.Fprintf(&b, "%d %s %s %s\n", i+1, o.customer, o.state, s.billOf(o).total)
	}
	return b.String()
}

// freeze takes the names, unit prices, taxes and code of now, as an order leaves the draft state.
func (s *Shop) freeze(o *order) {
	for _, l := range o.lines {
		p := s.products[l.sku]
		l.name, l.price, l.tax = p.name, p.unitPrice(l.qty), p.tax
	}
	o.frozenCode = s.codeOf(o.code)
}

// views are the lines of an order as the shop writes them.
func (s *Shop) views(o *order) []shown {
	vs := make([]shown, 0, len(o.lines))
	for _, l := range o.lines {
		v := shown{sku: l.sku, name: l.name, qty: l.qty, price: l.price, tax: l.tax}
		if o.state == Draft {
			p := s.products[l.sku]
			v.name, v.price, v.tax = p.name, p.unitPrice(l.qty), p.tax
		}
		vs = append(vs, v)
	}
	return vs
}
