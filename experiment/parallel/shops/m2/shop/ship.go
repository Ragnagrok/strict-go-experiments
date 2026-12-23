package shop

import (
	"fmt"
	"slices"
	"strings"
)

// ship writes the text of each parcel that it sends. Errors: `no order 7`, `no warehouse SOUTH`, `order 7 is draft` (if it is
// neither placed nor sending), `order 7 has nothing in SOUTH`.
func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	from := s.warehouses
	if c.Warehouse != "" {
		w, err := s.findWarehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		from = []*warehouse{w}
	}
	if o.state != placed && o.state != sending {
		return "", o.stateError()
	}
	var out strings.Builder
	for _, w := range from {
		p, some := o.shipFrom(w.name)
		if !some {
			continue
		}
		for _, i := range p.items {
			s.change(i.sku, w.name, -i.qty, -i.qty)
		}
		out.WriteString(p.text(len(o.parcels)))
	}
	if out.Len() == 0 {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.Warehouse)
	}
	return out.String(), nil
}

// shipFrom sends what a placed or sending order has reserved in a warehouse: it is a parcel more of the order, whose state
// is that of after. It says false, and changes nothing, if there is nothing. The stock is for the caller to change.
func (o *order) shipFrom(warehouse string) (parcel, bool) {
	p := parcel{warehouse: warehouse}
	for _, l := range o.lines {
		q := l.reserved[warehouse]
		if q == 0 {
			continue
		}
		p.items = append(p.items, item{sku: l.sku, qty: q, kg: l.terms.kg})
		l.sent += q
		delete(l.reserved, warehouse)
	}
	if len(p.items) == 0 {
		return parcel{}, false
	}
	o.parcels = append(o.parcels, p)
	o.state = shipped
	if slices.ContainsFunc(o.lines, func(l *line) bool { return len(l.reserved) > 0 }) {
		o.state = sending
	}
	return p, true
}

// text is the line of a parcel, with its "\n": `parcel 1 from MAIN: 2 APPLE, 1.25 kg PEAR`.
func (p parcel) text(number int) string {
	items := make([]string, len(p.items))
	for i, it := range p.items {
		items[i] = it.qty.text(it.kg) + " " + it.sku
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", number, p.warehouse, strings.Join(items, ", "))
}
