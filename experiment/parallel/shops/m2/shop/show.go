package shop

import (
	"fmt"
	"strings"
)

// show writes the answer of `show`. Error: `no order 7`.
func (s *Shop) show(c Show) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	b := s.bill(o)
	var w strings.Builder
	fmt.Fprintf(&w, "order %d %s: %s\n", o.number, o.customer, o.state)
	for i, l := range o.lines {
		t := b.lines[i].terms
		fmt.Fprintf(&w, "  %s x %s %s %s = %s\n", l.qty.text(t.kg), l.sku, t.name, t.price, b.lines[i].cost)
	}
	if o.code != "" {
		fmt.Fprintf(&w, "code %s -%s\n", o.code, b.taken)
	}
	if o.code != "" || len(b.taxes) > 0 {
		fmt.Fprintf(&w, "net %s\n", b.net)
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&w, "tax %d%% %s\n", t.percent, t.tax)
	}
	fmt.Fprintf(&w, "total %s\n", b.total)
	for i, p := range o.parcels {
		w.WriteString(p.text(i + 1))
	}
	for i, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&w, "returned %s %s %s\n", l.returned.text(b.lines[i].terms.kg), l.sku, l.refunded)
		}
	}
	return w.String(), nil
}

// listOrders writes the answer of `orders`. It has no errors.
func (s *Shop) listOrders(c ListOrders) (string, error) {
	var w strings.Builder
	for _, o := range s.orders {
		if c.State == "" || o.state == c.State {
			fmt.Fprintf(&w, "%d %s %s %s\n", o.number, o.customer, o.state, s.bill(o).total)
		}
	}
	return w.String(), nil
}
