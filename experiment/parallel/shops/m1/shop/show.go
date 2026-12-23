package shop

import (
	"fmt"
	"strings"
)

// showOrder writes what `show` does: the order, its lines, code, net, taxes, total, parcels and returns. Error: `no order 7`.
func (s *Shop) showOrder(c ShowOrder) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	bill := s.bill(o)
	var b strings.Builder
	fmt.Fprintf(&b, "order %d %s: %s\n", o.Number, o.Customer, o.State)
	for i, l := range o.Lines {
		counted := bill.Lines[i]
		fmt.Fprintf(&b, "  %s x %s %s %s = %s\n",
			l.Qty.text(s.Products[l.SKU].Kilo), l.SKU, counted.Terms.Name, counted.Terms.Price, counted.Cost)
	}
	if o.Code != "" {
		fmt.Fprintf(&b, "code %s -%s\n", o.Code, bill.Discount)
	}
	if o.Code != "" || len(bill.Taxes) > 0 {
		fmt.Fprintf(&b, "net %s\n", bill.Net)
	}
	for _, t := range bill.Taxes {
		fmt.Fprintf(&b, "tax %d%% %s\n", t.Rate, t.Sum)
	}
	fmt.Fprintf(&b, "total %s\n", bill.Total)
	b.WriteString(s.shipText(o, 0))
	for _, l := range o.Lines {
		if l.Returned > 0 {
			fmt.Fprintf(&b, "returned %s %s %s\n", l.Returned.text(s.Products[l.SKU].Kilo), l.SKU, l.Refunded)
		}
	}
	return b.String(), nil
}

// listOrders writes `1 Ana Paz placed 5.00` for each order in that state, or for all, by number. It has no errors.
func (s *Shop) listOrders(c ListOrders) (string, error) {
	var b strings.Builder
	for _, o := range s.Orders {
		if c.State == "" || o.State == c.State {
			fmt.Fprintf(&b, "%d %s %s %s\n", o.Number, o.Customer, o.State, s.bill(o).Total)
		}
	}
	return b.String(), nil
}
