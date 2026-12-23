package shop

import (
	"fmt"
	"slices"
	"strings"
)

// mainWarehouse is there from the start, and is where things arrive if nothing else is said.
const mainWarehouse = "MAIN"

// shelf is what there is of a product in a warehouse, or in several.
type shelf struct {
	stock    quantity // with what is reserved
	reserved quantity // how much of it is for orders, and has not left yet
}

func (h shelf) free() quantity { return h.stock - h.reserved }

func (h shelf) plus(other shelf) shelf {
	return shelf{stock: h.stock + other.stock, reserved: h.reserved + other.reserved}
}

// write is as stock writes it, for a product that is sold so.
func (h shelf) write(m measure) string {
	if h.reserved == 0 {
		return m.write(h.stock)
	}
	return fmt.Sprintf("%s (%s reserved)", m.write(h.stock), m.write(h.reserved))
}

// change adds to what there is of the product in a warehouse, or takes from it what is negative.
func (p *product) change(warehouse string, by shelf) {
	p.shelves[warehouse] = p.shelves[warehouse].plus(by)
}

// everywhere is what there is in all the warehouses together.
func (p *product) everywhere() shelf {
	var all shelf
	for _, h := range p.shelves {
		all = all.plus(h)
	}
	return all
}

func (s *Shop) hasWarehouse(name string) bool { return slices.Contains(s.warehouses, name) }

func (s *Shop) checkWarehouse(name string) error {
	if !s.hasWarehouse(name) {
		return fmt.Errorf("no warehouse %s", name)
	}
	return nil
}

// reserve takes what is free of a product, of which there has to be enough, and says how much in each warehouse: all in the first one
// that has it or, if none has, what each one has until there is enough.
func (s *Shop) reserve(p *product, qty quantity) map[string]quantity {
	taken := map[string]quantity{}
	whole := slices.IndexFunc(s.warehouses, func(w string) bool { return p.shelves[w].free() >= qty })
	if whole >= 0 {
		taken[s.warehouses[whole]] = qty
	} else {
		for _, w := range s.warehouses {
			if n := min(qty, p.shelves[w].free()); n > 0 {
				taken[w] = n
				qty -= n
			}
		}
	}
	for w, n := range taken {
		p.change(w, shelf{stock: 0, reserved: n})
	}
	return taken
}

// reserveLines reserves all that the order has, of which there has to be enough, a line after another.
func (s *Shop) reserveLines(o *order) {
	for i, l := range o.lines {
		o.lines[i].reserved = s.reserve(s.products[l.sku], l.qty)
	}
}

// release ends what the order has reserved and has not been sent.
func (s *Shop) release(o *order) {
	for i, l := range o.lines {
		for w, n := range l.reserved {
			s.products[l.sku].change(w, shelf{stock: 0, reserved: -n})
		}
		o.lines[i].reserved = nil
	}
}

// keepSent leaves in the order only what has left, and ends the reservations of the rest.
func (s *Shop) keepSent(o *order) {
	for i, l := range o.lines {
		o.lines[i].qty = l.sent()
	}
	s.release(o)
	o.lines = slices.DeleteFunc(o.lines, func(l line) bool { return l.qty == 0 })
}

// parcel is what left a warehouse for an order at one time.
type parcel struct {
	number int // in its order, from 1
	from   string
	items  []parcelItem // in the order of the lines of the order
}

type parcelItem struct {
	sku  string
	qty  quantity
	sold measure
}

// String is the line that ship and show write.
func (p parcel) String() string {
	var items []string
	for _, it := range p.items {
		items = append(items, it.sold.write(it.qty)+" "+it.sku)
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", p.number, p.from, strings.Join(items, ", "))
}

// send makes a parcel of all that the order has reserved in the warehouse. It says false, and does nothing, if that is nothing.
func (s *Shop) send(o *order, warehouse string) (parcel, bool) {
	sent := parcel{number: len(o.parcels) + 1, from: warehouse, items: nil}
	for _, l := range o.lines {
		if n := l.reserved[warehouse]; n > 0 {
			sent.items = append(sent.items, parcelItem{sku: l.sku, qty: n, sold: l.sold.sold})
			s.products[l.sku].change(warehouse, shelf{stock: -n, reserved: -n})
			delete(l.reserved, warehouse)
		}
	}
	if len(sent.items) == 0 {
		return parcel{}, false
	}
	o.parcels = append(o.parcels, sent)
	return sent, true
}
