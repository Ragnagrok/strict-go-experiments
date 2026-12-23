package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// order is the one of that number. Error: "no order 7".
func (s Shop) order(n int) (Order, error) {
	if n < 1 || n > len(s.Orders) {
		return Order{}, fmt.Errorf("no order %d", n)
	}
	return s.Orders[n-1], nil
}

// withOrder is the shop with o in place of the order of its number, which there is. Nothing else changes: not Waiting, nor Stock.
func (s Shop) withOrder(o Order) Shop {
	s.Orders = slices.Clone(s.Orders)
	s.Orders[o.Number-1] = o
	return s
}

// checkState gives the error "order 7 is placed", with the state it is in, if it is in none of those.
func (o Order) checkState(allowed ...State) error {
	if !slices.Contains(allowed, o.State) {
		return fmt.Errorf("order %d is %s", o.Number, o.State)
	}
	return nil
}

// line is the index in o.Lines of the line of that SKU, or -1.
func (o Order) line(sku string) int {
	return slices.IndexFunc(o.Lines, func(l Line) bool { return l.SKU == sku })
}

// do adds an empty draft and, if the customer has no account, an empty one. It writes "order 1". No errors.
func (c NewOrder) do(s Shop) (Shop, string, error) {
	n := len(s.Orders) + 1
	s.Orders = slices.Concat(s.Orders, []Order{{Number: n, Customer: c.Customer, State: Draft}})
	if _, ok := s.Accounts[c.Customer]; !ok {
		s.Accounts = maps.Clone(s.Accounts)
		s.Accounts[c.Customer] = Account{}
	}
	return s, fmt.Sprintf("order %d\n", n), nil
}

// do adds a line, or adds to the one of that SKU. It writes nothing.
// Errors: that of order, that of product, that of checkUnit, that of checkState (Draft).
func (c Add) do(s Shop) (Shop, string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	p, err := s.product(c.SKU)
	if err != nil {
		return s, "", err
	}
	if err := checkUnit(c.SKU, p.Kilo, c.Qty); err != nil {
		return s, "", err
	}
	if err := o.checkState(Draft); err != nil {
		return s, "", err
	}
	return s.withOrder(o.billAdd(c.SKU, c.Qty)), "", nil
}

// billAdd is the order with q more of that SKU, in the line it has or in a new one, the last.
func (o Order) billAdd(sku string, q Qty) Order {
	if i := o.line(sku); i >= 0 {
		o.Lines = slices.Clone(o.Lines)
		o.Lines[i].Qty += q
	} else {
		o.Lines = slices.Concat(o.Lines, []Line{{SKU: sku, Qty: q}})
	}
	return o
}

// do takes the line away. It writes nothing.
// Errors: that of order, that of checkState (Draft), "order 7 has no APPLE".
func (c Remove) do(s Shop) (Shop, string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	if err := o.checkState(Draft); err != nil {
		return s, "", err
	}
	i := o.line(c.SKU)
	if i < 0 {
		return s, "", fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	o.Lines = slices.Concat(o.Lines[:i], o.Lines[i+1:])
	return s.withOrder(o), "", nil
}

// do gives the order that code, or none. It writes nothing.
// Errors: that of order, "no code SPRING" (not for none), that of checkState (Draft).
func (c Use) do(s Shop) (Shop, string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	if _, ok := s.Codes[c.Code]; !ok && c.Code != "" {
		return s, "", fmt.Errorf("no code %s", c.Code)
	}
	if err := o.checkState(Draft); err != nil {
		return s, "", err
	}
	o.Code = Code{Name: c.Code} // Shop.today fills the rest
	return s.withOrder(o), "", nil
}

// do writes the order: its lines, "code", "net", each "tax", "total", its parcels (each as Order.parcelText) and a "returned" for
// each line with returns. A draft is written with the terms of today. Error: that of order.
func (c Show) do(s Shop) (Shop, string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	o = s.today(o)
	b := o.bill()
	var w strings.Builder
	fmt.Fprintf(&w, "order %d %s: %s\n", o.Number, o.Customer, o.State)
	for i, l := range o.Lines {
		fmt.Fprintf(&w, "  %s x %s %s %s = %s\n", l.Qty.text(l.Kilo), l.SKU, l.Name, l.Price, b.Lines[i].Cost)
	}
	if o.Code.Name != "" {
		fmt.Fprintf(&w, "code %s -%s\n", o.Code.Name, b.Discount)
	}
	if o.Code.Name != "" || len(b.Taxes) > 0 {
		fmt.Fprintf(&w, "net %s\n", b.Net)
	}
	for _, t := range b.Taxes {
		fmt.Fprintf(&w, "tax %d%% %s\n", t.Rate, t.Tax)
	}
	fmt.Fprintf(&w, "total %s\n", b.Total)
	for i := range o.Parcels {
		w.WriteString(o.parcelText(i))
	}
	for _, l := range o.Lines {
		if l.Returned > 0 {
			fmt.Fprintf(&w, "returned %s %s %s\n", l.Returned.text(l.Kilo), l.SKU, l.Refunded)
		}
	}
	return s, w.String(), nil
}

// do writes "1 Ana Paz placed 5.00" for each order, or each in that state, by number. No errors.
func (c ListOrders) do(s Shop) (Shop, string, error) {
	var w strings.Builder
	for _, o := range s.Orders {
		if c.State == "" || o.State == c.State {
			fmt.Fprintf(&w, "%d %s %s %s\n", o.Number, o.Customer, o.State, s.today(o).bill().Total)
		}
	}
	return s, w.String(), nil
}
