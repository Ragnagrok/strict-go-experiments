package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func (s *Shop) stock() string {
	var out strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p, ok := s.products[sku]
		if !ok {
			continue
		}
		fmt.Fprintf(&out, "%s %s\n", p.sku, p.inAll().write(p.sold))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if p.shelves[w].there > 0 {
				fmt.Fprintf(&out, "  %s %s\n", w, p.shelves[w].write(p.sold))
			}
		}
	}
	return out.String()
}

// write is for a product that is sold so.
func (s shelf) write(sold Measure) string {
	if s.reserved == 0 {
		return sold.write(s.there)
	}
	return fmt.Sprintf("%s (%s reserved)", sold.write(s.there), sold.write(s.reserved))
}

func listParcels(parcels []parcel) string {
	var out strings.Builder
	for _, p := range parcels {
		fmt.Fprintln(&out, p)
	}
	return out.String()
}

func (o *order) show() string {
	var out strings.Builder
	b := o.bill()
	fmt.Fprintf(&out, "order %d %s: %s\n", o.number, o.customer.name, o.state)
	for _, l := range b.lines {
		fmt.Fprintf(&out, "  %s x %s %s %v = %v\n", l.sold.write(l.qty), l.sku, l.name, l.price, l.cost())
	}
	if b.coded {
		fmt.Fprintf(&out, "code %s -%v\n", b.code.name, b.taken())
	}
	if b.coded || len(b.taxes) > 0 {
		fmt.Fprintf(&out, "net %v\n", b.net())
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&out, "tax %v %v\n", t.rate, t.amount)
	}
	fmt.Fprintf(&out, "total %v\n", b.total())
	out.WriteString(listParcels(o.parcels))
	for i, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&out, "returned %s %s %v\n", l.product.sold.write(l.returned), l.product.sku, o.refundedFor(i))
		}
	}
	return out.String()
}

func (s *Shop) listOrders(c ListOrders) string {
	var out strings.Builder
	for _, o := range s.orders {
		if slices.Contains(c.States, o.state) {
			fmt.Fprintf(&out, "%d %s %s %v\n", o.number, o.customer.name, o.state, o.bill().total())
		}
	}
	return out.String()
}

func (c *customer) balance() string {
	switch owes := c.owes(); {
	case owes > 0:
		return fmt.Sprintf("%s owes %v\n", c.name, owes)
	case owes < 0:
		return fmt.Sprintf("%s is owed %v\n", c.name, -owes)
	}
	return fmt.Sprintf("%s owes nothing\n", c.name)
}

func (s *Shop) listCustomers() string {
	var out strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		c, ok := s.customers[name]
		if !ok {
			continue
		}
		out.WriteString(c.balance())
	}
	return out.String()
}
