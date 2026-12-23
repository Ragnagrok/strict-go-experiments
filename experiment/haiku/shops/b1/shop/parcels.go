package shop

import (
	"fmt"
	"strings"
)

// parcel is what one warehouse sends of an order: each product in it with how many, in the order of the order's lines.
type parcel struct {
	from  int // the place of the warehouse
	items []item
}

// item is a product in a parcel, with how many of it (thousandths), and whether it is sold by the kilo.
type item struct {
	sku string
	kg  bool
	qty int
}

// sendFrom sends what the order has reserved in warehouse w: it leaves that warehouse and is no longer reserved. The
// parcel is kept with the order, and the result is false when there was nothing to send from w.
func (o *order) sendFrom(w int) (parcel, bool) {
	p := parcel{from: w, items: nil}
	for i := range o.lines {
		l := &o.lines[i]
		q := l.alloc[w]
		if q == 0 {
			continue
		}
		p.items = append(p.items, item{sku: l.product.sku, kg: l.product.kg, qty: q})
		l.alloc[w] = 0
		l.product.stock[w].onHand -= q
		l.product.stock[w].reserved -= q
	}
	if len(p.items) == 0 {
		return p, false
	}
	o.parcels = append(o.parcels, p)
	return p, true
}

// parcelText is a parcel as the commands write it, numbered n: where it comes from, and what is in it.
func (s *Shop) parcelText(n int, p parcel) string {
	parts := make([]string, 0, len(p.items))
	for _, it := range p.items {
		parts = append(parts, fmt.Sprintf("%s %s", qtyText(it.qty, it.kg), it.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", n, s.warehouses[p.from], strings.Join(parts, ", "))
}
