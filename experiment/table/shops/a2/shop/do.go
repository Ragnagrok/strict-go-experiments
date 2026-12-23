package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func (c setProduct) do(s *Shop) (string, error) {
	p, ok := s.products[c.sku]
	if !ok {
		p = &product{sku: c.sku, unit: c.unit, bulk: map[quantity]cents{}}
		s.products[c.sku] = p
	}
	if p.unit != c.unit {
		return "", p.errUnit()
	}
	p.label = c.label
	return "", nil
}

func (c setBulk) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.mustSell(c.from); err != nil {
		return "", err
	}
	p.bulk[c.from] = c.price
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

func (c addWarehouse) do(s *Shop) (string, error) {
	if _, err := s.warehouse(c.name); err == nil {
		return "", fmt.Errorf("warehouse %s exists", c.name)
	}
	s.warehouses = append(s.warehouses, newWarehouse(c.name))
	return "", nil
}

func (c receive) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.warehouse)
	if err != nil {
		return "", err
	}
	if err := p.mustSell(c.qty); err != nil {
		return "", err
	}
	w.change(c.sku, c.qty, 0)
	return s.placeWaiting(), nil
}

func (c move) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	from, err := s.warehouse(c.from)
	if err != nil {
		return "", err
	}
	to, err := s.warehouse(c.to)
	if err != nil {
		return "", err
	}
	if err := p.mustSell(c.qty); err != nil {
		return "", err
	}
	if from.stocks[c.sku].free() < c.qty {
		return "", fmt.Errorf("not enough %s in %s", c.sku, from.name)
	}
	from.change(c.sku, -c.qty, 0)
	to.change(c.sku, c.qty, 0)
	return "", nil
}

func (listStock) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		unit := s.products[sku].unit
		fmt.Fprintf(&b, "%s %s\n", sku, s.stock(sku).format(unit))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if st := w.stocks[sku]; st.count > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w.name, st.format(unit))
			}
		}
	}
	return b.String(), nil
}

func (c newOrder) do(s *Shop) (string, error) {
	who, ok := s.customers[c.customer]
	if !ok {
		who = &customer{name: c.customer}
		s.customers[c.customer] = who
	}
	o := &order{number: len(s.orders) + 1, customer: who, state: draft, returns: map[string]returned{}}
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
	if err := p.mustSell(c.qty); err != nil {
		return "", err
	}
	if err := o.must(draft); err != nil {
		return "", err
	}
	if i := o.find(c.sku); i >= 0 {
		o.lines[i].qty += c.qty
	} else {
		o.lines = append(o.lines, line{sku: c.sku, unit: p.unit, qty: c.qty})
	}
	return "", nil
}

func (c removeLine) do(s *Shop) (string, error) {
	o, err := s.orderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	i, err := o.mustFind(c.sku)
	if err != nil {
		return "", err
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return "", nil
}

func (c useCode) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	if _, ok := s.codes[c.code]; !ok && c.code != "" {
		return "", fmt.Errorf("no code %s", c.code)
	}
	if err := o.must(draft); err != nil {
		return "", err
	}
	o.code = c.code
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
	if owed := o.customer.owes() + s.bill(o).total(); !o.customer.limit.allows(owed) {
		return "", fmt.Errorf("%s would owe %v, over %v", o.customer.name, owed, o.customer.limit.most)
	}
	if sku, lacks := s.lacking(o.lines); lacks {
		s.leaveDraft(o, waiting)
		s.queue = append(s.queue, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku), nil
	}
	s.leaveDraft(o, placed)
	o.reserved = s.reserve(o.lines)
	return "", nil
}

// placeWaiting places the orders that wait and of which there is now enough, and says which. Every command that leaves more of a
// product free ends with it.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var still []*order
	for _, o := range s.queue {
		if _, lacks := s.lacking(o.lines); lacks {
			still = append(still, o)
			continue
		}
		o.state = placed
		o.reserved = s.reserve(o.lines)
		fmt.Fprintf(&b, "order %d placed\n", o.number)
	}
	s.queue = still
	return b.String()
}

func (c ship) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	if c.warehouse != "" {
		if _, err := s.warehouse(c.warehouse); err != nil {
			return "", err
		}
	}
	if err := o.must(placed, sending); err != nil {
		return "", err
	}
	var leaving, staying []parcel
	for _, p := range o.reserved {
		if c.warehouse == "" || c.warehouse == p.from.name {
			leaving = append(leaving, p)
		} else {
			staying = append(staying, p)
		}
	}
	if len(leaving) == 0 {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.warehouse)
	}
	for _, p := range leaving {
		p.leave()
	}
	before := len(o.sent)
	o.sent, o.reserved = append(o.sent, leaving...), staying
	o.state = shipped
	if len(staying) > 0 {
		o.state = sending
	}
	return o.parcelsAfter(before), nil
}

// parcelsAfter writes the parcels that the order has sent, but for the first n.
func (o *order) parcelsAfter(n int) string {
	var b strings.Builder
	for i, p := range o.sent[n:] {
		fmt.Fprintf(&b, "parcel %d %v\n", n+i+1, p)
	}
	return b.String()
}

func (c cancel) do(s *Shop) (string, error) {
	o, err := s.orderIn(c.order, draft, waiting, placed, sending)
	if err != nil {
		return "", err
	}
	if len(o.returns) > 0 {
		return "", fmt.Errorf("order %d has returns", o.number)
	}
	for _, p := range o.reserved {
		p.release()
	}
	o.reserved = nil
	switch o.state {
	case draft:
		s.leaveDraft(o, cancelled)
	case waiting:
		s.queue = slices.DeleteFunc(s.queue, func(other *order) bool { return other == o })
		o.state = cancelled
	case sending:
		o.lines = o.linesSent()
		o.kept = o.kept.withLines(o.lines)
		o.state = shipped
	default:
		o.state = cancelled
	}
	return s.placeWaiting(), nil
}

// linesSent is the lines of the order with only what has left of each, without those of which nothing has.
func (o *order) linesSent() []line {
	var lines []line
	for _, l := range o.lines {
		if qty := o.quantitySent(l.sku); qty > 0 {
			lines = append(lines, l.with(qty))
		}
	}
	return lines
}

func (c returnGoods) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.warehouse)
	if err != nil {
		return "", err
	}
	if err := o.must(sending, shipped); err != nil {
		return "", err
	}
	i, err := o.mustFind(c.sku)
	if err != nil {
		return "", err
	}
	if err := s.products[c.sku].mustSell(c.qty); err != nil {
		return "", err
	}
	before := o.returns[c.sku]
	qty := before.qty + c.qty
	if qty > o.quantitySent(c.sku) {
		return "", fmt.Errorf("not enough %s was sent", c.sku)
	}
	now := returned{qty: qty, refunded: o.kept.lines[i].paidFor(qty)}
	o.returns[c.sku] = now
	w.change(c.sku, c.qty, 0)
	return fmt.Sprintf("refund %v\n", now.refunded-before.refunded) + s.placeWaiting(), nil
}

func (c pay) do(s *Shop) (string, error) {
	who, err := s.customer(c.customer)
	if err != nil {
		return "", err
	}
	who.paid += c.amount
	return "", nil
}

func (c setLimit) do(s *Shop) (string, error) {
	who, err := s.customer(c.customer)
	if err != nil {
		return "", err
	}
	who.limit = c.limit
	return "", nil
}

func (c showBalance) do(s *Shop) (string, error) {
	who, err := s.customer(c.customer)
	if err != nil {
		return "", err
	}
	return who.balance(), nil
}

func (listCustomers) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(s.customers[name].balance())
	}
	return b.String(), nil
}

func (c showOrder) do(s *Shop) (string, error) {
	o, err := s.order(c.order)
	if err != nil {
		return "", err
	}
	bill := s.bill(o)
	taxes := bill.taxes()
	var b strings.Builder
	fmt.Fprintf(&b, "order %d %s: %s\n", o.number, o.customer.name, o.state)
	for _, l := range bill.lines {
		fmt.Fprintf(&b, "  %s x %s %s %v = %v\n", l.quantity(), l.sku, l.label.name, l.label.price, l.cost())
	}
	if bill.code != "" {
		fmt.Fprintf(&b, "code %s -%v\n", bill.code, bill.off())
	}
	if bill.code != "" || len(taxes) > 0 {
		fmt.Fprintf(&b, "net %v\n", bill.net())
	}
	for _, t := range taxes {
		fmt.Fprintf(&b, "tax %d%% %v\n", t.rate, t.amount)
	}
	fmt.Fprintf(&b, "total %v\n", bill.total())
	b.WriteString(o.parcelsAfter(0))
	for _, l := range o.lines {
		if r, ok := o.returns[l.sku]; ok {
			fmt.Fprintf(&b, "returned %s %s %v\n", l.unit.format(r.qty), l.sku, r.refunded)
		}
	}
	return b.String(), nil
}

func (c listOrders) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, o := range s.orders {
		if slices.Contains(c.in, o.state) {
			fmt.Fprintf(&b, "%d %s %s %v\n", o.number, o.customer.name, o.state, s.bill(o).total())
		}
	}
	return b.String(), nil
}
