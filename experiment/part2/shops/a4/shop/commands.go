package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// command is a line of the input, already read. do gives its answer, whole lines, or an error, and then it has changed nothing.
type command interface {
	do(s *Shop) (string, error)
}

type (
	setProduct struct {
		sku, name string
		price     money
		tax       percent
		sold      measure
	}
	setBulk struct {
		sku   string
		qty   quantity
		price money
	}
	setCode struct {
		code     string
		discount discount
	}
	useCode struct {
		order int
		code  string // "" for none
	}
	newWarehouse struct{ name string }
	receive      struct {
		sku string
		qty quantity
		to  string
	}
	move struct {
		sku      string
		qty      quantity
		from, to string
	}
	listStock struct{}
	newOrder  struct{ customer string }
	addLine   struct {
		order int
		sku   string
		qty   quantity
	}
	removeLine struct {
		order int
		sku   string
	}
	place struct{ order int }
	ship  struct {
		order int
		from  string // "" for all the warehouses
	}
	returnItems struct {
		order int
		sku   string
		qty   quantity
		to    string
	}
	pay struct {
		customer string
		amount   money
	}
	balance       struct{ customer string }
	listCustomers struct{}
	setLimit      struct {
		customer string
		limit    *money // nil for none
	}
	cancel     struct{ order int }
	show       struct{ order int }
	listOrders struct{ states []state }
)

func (c setProduct) do(s *Shop) (string, error) {
	it := item{name: c.name, price: c.price, tax: c.tax, sold: c.sold}
	if p, ok := s.products[c.sku]; ok {
		if p.sold != c.sold {
			return "", p.sold.notSoldSo(c.sku)
		}
		p.item = it
	} else {
		s.products[c.sku] = &product{item: it, bulk: map[quantity]money{}, shelves: map[string]shelf{}}
	}
	return "", nil
}

func (c setBulk) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.sold.check(c.sku, c.qty); err != nil {
		return "", err
	}
	p.bulk[c.qty] = c.price
	return "", nil
}

func (c setCode) do(s *Shop) (string, error) {
	for _, sku := range c.discount.skus {
		if _, err := s.product(sku); err != nil {
			return "", err
		}
	}
	s.codes[c.code] = c.discount
	return "", nil
}

func (c useCode) do(s *Shop) (string, error) {
	// The code is looked at before the state of the order.
	if _, err := s.order(c.order); err != nil {
		return "", err
	}
	if _, ok := s.codes[c.code]; !ok && c.code != "" {
		return "", fmt.Errorf("no code %s", c.code)
	}
	o, err := s.orderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	o.code = c.code
	return "", nil
}

func (c newWarehouse) do(s *Shop) (string, error) {
	if s.hasWarehouse(c.name) {
		return "", fmt.Errorf("warehouse %s exists", c.name)
	}
	s.warehouses = append(s.warehouses, c.name)
	return "", nil
}

func (c receive) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.to); err != nil {
		return "", err
	}
	if err := p.sold.check(c.sku, c.qty); err != nil {
		return "", err
	}
	p.change(c.to, shelf{stock: c.qty, reserved: 0})
	return s.placeWaiting(), nil
}

func (c move) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	for _, w := range []string{c.from, c.to} {
		if err := s.checkWarehouse(w); err != nil {
			return "", err
		}
	}
	if err := p.sold.check(c.sku, c.qty); err != nil {
		return "", err
	}
	if p.shelves[c.from].free() < c.qty {
		return "", fmt.Errorf("not enough %s in %s", c.sku, c.from)
	}
	p.change(c.from, shelf{stock: -c.qty, reserved: 0})
	p.change(c.to, shelf{stock: c.qty, reserved: 0})
	return "", nil
}

func (listStock) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		fmt.Fprintf(&b, "%s %s\n", sku, p.everywhere().write(p.sold))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if h := p.shelves[w]; h.stock > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w, h.write(p.sold))
			}
		}
	}
	return b.String(), nil
}

func (c newOrder) do(s *Shop) (string, error) {
	o := &order{number: len(s.orders) + 1, customer: c.customer, state: draft, lines: nil, code: "", given: discount{}, parcels: nil}
	s.orders = append(s.orders, o)
	a, ok := s.accounts[c.customer]
	if !ok {
		a = &account{name: c.customer, orders: nil, paid: 0, limit: nil}
		s.accounts[c.customer] = a
	}
	a.orders = append(a.orders, o)
	return fmt.Sprintf("order %d\n", o.number), nil
}

func (c addLine) do(s *Shop) (string, error) {
	// The product and the quantity are looked at before the state of the order.
	if _, err := s.order(c.order); err != nil {
		return "", err
	}
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.sold.check(c.sku, c.qty); err != nil {
		return "", err
	}
	o, err := s.orderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	if i := o.find(c.sku); i >= 0 {
		o.lines[i].qty += c.qty
	} else {
		o.lines = append(o.lines, line{sku: c.sku, qty: c.qty, sold: item{}, reserved: nil, returned: 0})
	}
	return "", nil
}

func (c removeLine) do(s *Shop) (string, error) {
	o, err := s.orderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	i, err := o.lineOf(c.sku)
	if err != nil {
		return "", err
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return "", nil
}

func (c place) do(s *Shop) (string, error) {
	o, err := s.orderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	a, err := s.account(o.customer)
	if err != nil {
		return "", err
	}
	if err := s.checkLimit(a, s.bill(o).total); err != nil {
		return "", err
	}
	if sku := s.missing(o); sku != "" {
		s.close(o, waiting)
		s.startWaiting(o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku), nil
	}
	s.close(o, placed)
	s.reserveLines(o)
	return "", nil
}

func (c ship) do(s *Shop) (string, error) {
	// The warehouse is looked at before the state of the order.
	if _, err := s.order(c.order); err != nil {
		return "", err
	}
	from := s.warehouses
	if c.from != "" {
		if err := s.checkWarehouse(c.from); err != nil {
			return "", err
		}
		from = []string{c.from}
	}
	o, err := s.orderIn(c.order, placed, sending)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, w := range from {
		if p, ok := s.send(o, w); ok {
			b.WriteString(p.String())
		}
	}
	// An order that is placed or sending has something somewhere, so this is only of one warehouse.
	if b.Len() == 0 {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.from)
	}
	o.state = shipped
	if o.hasReserved() {
		o.state = sending
	}
	return b.String(), nil
}

func (c returnItems) do(s *Shop) (string, error) {
	// The warehouse is looked at before the state of the order.
	if _, err := s.order(c.order); err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.to); err != nil {
		return "", err
	}
	o, err := s.orderIn(c.order, sending, shipped)
	if err != nil {
		return "", err
	}
	i, err := o.lineOf(c.sku)
	if err != nil {
		return "", err
	}
	l := &o.lines[i]
	if err := l.sold.sold.check(c.sku, c.qty); err != nil {
		return "", err
	}
	if l.sent()-l.returned < c.qty {
		return "", fmt.Errorf("not enough %s was sent", c.sku)
	}
	before := s.refunded(o)
	l.returned += c.qty
	s.products[c.sku].change(c.to, shelf{stock: c.qty, reserved: 0})
	refund := s.refunded(o) - before
	return fmt.Sprintf("refund %s\n", refund) + s.placeWaiting(), nil
}

func (c pay) do(s *Shop) (string, error) {
	a, err := s.account(c.customer)
	if err != nil {
		return "", err
	}
	a.paid += c.amount
	return "", nil
}

func (c balance) do(s *Shop) (string, error) {
	a, err := s.account(c.customer)
	if err != nil {
		return "", err
	}
	return s.balance(a), nil
}

func (listCustomers) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.accounts)) {
		b.WriteString(s.balance(s.accounts[name]))
	}
	return b.String(), nil
}

func (c setLimit) do(s *Shop) (string, error) {
	a, err := s.account(c.customer)
	if err != nil {
		return "", err
	}
	a.limit = c.limit
	return "", nil
}

func (c cancel) do(s *Shop) (string, error) {
	o, err := s.orderIn(c.order, draft, waiting, placed, sending)
	if err != nil {
		return "", err
	}
	if o.hasReturns() {
		return "", fmt.Errorf("order %d has returns", o.number)
	}
	switch o.state {
	case draft:
		s.close(o, cancelled)
	case sending:
		// What has left stays sold, at the prices it had.
		s.keepSent(o)
		o.state = shipped
	case waiting:
		s.stopWaiting(o)
		o.state = cancelled
	default:
		s.release(o)
		o.state = cancelled
	}
	return s.placeWaiting(), nil
}

func (c show) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "order %d %s: %s\n", o.number, o.customer, o.state)
	sum := s.bill(o)
	for _, l := range sum.lines {
		fmt.Fprintf(&b, "  %s x %s %s %s = %s\n", l.item.sold.write(l.qty), l.sku, l.item.name, l.item.price, l.cost)
	}
	if o.code != "" {
		fmt.Fprintf(&b, "code %s -%s\n", o.code, sum.off)
	}
	if o.code != "" || len(sum.taxes) > 0 {
		fmt.Fprintf(&b, "net %s\n", sum.net)
	}
	for _, t := range sum.taxes {
		fmt.Fprintf(&b, "tax %s %s\n", t.rate, t.amount)
	}
	fmt.Fprintf(&b, "total %s\n", sum.total)
	for _, p := range o.parcels {
		b.WriteString(p.String())
	}
	for i, l := range sum.lines {
		if n := o.lines[i].returned; n > 0 {
			fmt.Fprintf(&b, "returned %s %s %s\n", l.item.sold.write(n), l.sku, l.refund(n))
		}
	}
	return b.String(), nil
}

func (c listOrders) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, o := range s.orders {
		if slices.Contains(c.states, o.state) {
			fmt.Fprintf(&b, "%d %s %s %s\n", o.number, o.customer, o.state, s.bill(o).total)
		}
	}
	return b.String(), nil
}
