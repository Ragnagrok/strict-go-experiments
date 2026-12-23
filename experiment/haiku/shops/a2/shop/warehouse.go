package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// mainWarehouse is the warehouse there is from the start. receive puts what arrives in it when no other is named.
const mainWarehouse = "MAIN"

// item is some of a product in a parcel.
type item struct {
	sku string
	qty int // QTY
}

// parcel is what left an order from one warehouse, with its items in the order of the lines of the order.
type parcel struct {
	from  string
	items []item
}

// formatParcel writes a parcel with its number, as ship and show write it.
func (s *Shop) formatParcel(p parcel, number int) string {
	parts := make([]string, len(p.items))
	for i, it := range p.items {
		parts[i] = s.qtyText(it.sku, it.qty) + " " + it.sku
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", number, p.from, strings.Join(parts, ", "))
}

// reservedIn is the QTY of the order that is reserved in a warehouse.
func (o *order) reservedIn(wh string) int {
	n := 0
	for _, l := range o.lines {
		n += l.reserved[wh]
	}
	return n
}

// left is the QTY of the order that has not left yet.
func (o *order) left() int {
	n := 0
	for _, l := range o.lines {
		n += l.reservedTotal()
	}
	return n
}

func (s *Shop) hasWarehouse(name string) bool {
	return slices.Contains(s.warehouses, name)
}

func (s *Shop) findWarehouse(name string) error {
	if !s.hasWarehouse(name) {
		return fmt.Errorf("no warehouse %s", name)
	}
	return nil
}

// addWarehouse makes a warehouse, after the ones there are.
func (s *Shop) addWarehouse(name string) error {
	if s.hasWarehouse(name) {
		return fmt.Errorf("warehouse %s exists", name)
	}
	s.warehouses = append(s.warehouses, name)
	return nil
}

// receive puts Qty more of a product in its warehouse.
func (s *Shop) receive(c Receive) error {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return err
	}
	if err := s.findWarehouse(c.Warehouse); err != nil {
		return err
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	p.onHand[c.Warehouse] += c.Qty
	return nil
}

// move takes Qty of a product from one warehouse to another. What is reserved stays where it is.
func (s *Shop) move(c Move) error {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return err
	}
	if err := s.findWarehouse(c.From); err != nil {
		return err
	}
	if err := s.findWarehouse(c.To); err != nil {
		return err
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	if s.freeAt(c.SKU, c.From) < c.Qty {
		return fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	p.onHand[c.From] -= c.Qty
	p.onHand[c.To] += c.Qty
	return nil
}

// total is the QTY of a product the warehouses have, reserved or not.
func (s *Shop) total(sku string) int {
	n := 0
	for _, q := range s.products[sku].onHand {
		n += q
	}
	return n
}

// reservedAt is the QTY of a product that the orders that hold stock have reserved in a warehouse.
func (s *Shop) reservedAt(sku, wh string) int {
	n := 0
	for _, o := range s.orders {
		if i := o.lineOf(sku); i >= 0 && o.holds() {
			n += o.lines[i].reserved[wh]
		}
	}
	return n
}

// reserved is the QTY of a product that the orders have reserved, in all the warehouses.
func (s *Shop) reserved(sku string) int {
	n := 0
	for _, wh := range s.warehouses {
		n += s.reservedAt(sku, wh)
	}
	return n
}

// freeAt is the QTY of a product a warehouse has that is not reserved.
func (s *Shop) freeAt(sku, wh string) int {
	return s.products[sku].onHand[wh] - s.reservedAt(sku, wh)
}

// allocate says where a line of qty of a product is reserved: whole in the first warehouse, in the order they were
// made, that has all of it free; else what each has free, in that order, until there is enough. ok is false when there
// is not enough in all of them together.
func (s *Shop) allocate(sku string, qty int) (plan map[string]int, ok bool) {
	for _, wh := range s.warehouses {
		if s.freeAt(sku, wh) >= qty {
			return map[string]int{wh: qty}, true
		}
	}
	plan, left := map[string]int{}, qty
	for _, wh := range s.warehouses {
		if n := min(s.freeAt(sku, wh), left); n > 0 {
			plan[wh] = n
			left -= n
		}
	}
	return plan, left == 0
}

// ship sends what an order has reserved: in the warehouse from, when it is named, else in each warehouse, in the order
// they were made. It writes a parcel for each warehouse it sends from. The order is sending while some of it has not
// left, and shipped when all of it has.
func (s *Shop) ship(n int, from string) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	if from != "" {
		if err := s.findWarehouse(from); err != nil {
			return "", err
		}
	}
	if o.state != placed && o.state != sending {
		return "", fmt.Errorf("order %d is %s", n, o.state)
	}
	warehouses := s.warehouses
	if from != "" {
		if o.reservedIn(from) == 0 {
			return "", fmt.Errorf("order %d has nothing in %s", n, from)
		}
		warehouses = []string{from}
	}
	var out strings.Builder
	for _, wh := range warehouses {
		p := parcel{from: wh}
		for _, l := range o.lines {
			if q := l.reserved[wh]; q > 0 {
				p.items = append(p.items, item{sku: l.sku, qty: q})
			}
		}
		if len(p.items) == 0 {
			continue
		}
		for _, it := range p.items {
			s.products[it.sku].onHand[wh] -= it.qty
		}
		for _, l := range o.lines {
			delete(l.reserved, wh)
		}
		o.parcels = append(o.parcels, p)
		out.WriteString(s.formatParcel(p, len(o.parcels)))
	}
	if o.left() == 0 {
		o.state = shipped
	} else {
		o.state = sending
	}
	return out.String(), nil
}

// stock has a line for each product, with how many there are and how many are reserved. With more than one warehouse,
// a line follows for each warehouse that has any of it, in the order the warehouses were made.
func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		fmt.Fprintf(&b, "%s %s", sku, s.qtyText(sku, s.total(sku)))
		if r := s.reserved(sku); r > 0 {
			fmt.Fprintf(&b, " (%s reserved)", s.qtyText(sku, r))
		}
		b.WriteString("\n")
		if len(s.warehouses) < 2 {
			continue
		}
		for _, wh := range s.warehouses {
			if p.onHand[wh] == 0 {
				continue
			}
			fmt.Fprintf(&b, "  %s %s", wh, s.qtyText(sku, p.onHand[wh]))
			if r := s.reservedAt(sku, wh); r > 0 {
				fmt.Fprintf(&b, " (%s reserved)", s.qtyText(sku, r))
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}
