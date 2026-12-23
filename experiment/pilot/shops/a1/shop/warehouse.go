package shop

import (
	"fmt"
	"strings"
)

// mainWarehouse is there from the start, and where what arrives goes if nothing else is said.
const mainWarehouse = "MAIN"

type warehouse struct {
	name    string
	shelves map[*product]shelf
}

func newWarehouse(name string) *warehouse {
	return &warehouse{name: name, shelves: map[*product]shelf{}}
}

// shelf is what there is of a product in some place.
type shelf struct {
	units    Qty // all there are, the reserved ones too
	reserved Qty
}

func (s shelf) free() Qty { return s.units - s.reserved }

func (s shelf) plus(other shelf) shelf {
	return shelf{units: s.units + other.units, reserved: s.reserved + other.reserved}
}

// in writes what there is of a product that is sold by this unit.
func (s shelf) in(u Unit) string {
	if s.reserved == 0 {
		return s.units.in(u)
	}
	return fmt.Sprintf("%s (%s reserved)", s.units.in(u), s.reserved.in(u))
}

// change adds these to what there is, or takes them if they are negative.
func (w *warehouse) change(p *product, by shelf) { w.shelves[p] = w.shelves[p].plus(by) }

// reservation is what a line of an order has in a warehouse, until it is sent.
type reservation struct {
	from *warehouse
	qty  Qty
}

// allocate says from where this many of a product would be taken, and false if there are not enough. It reserves nothing.
func allocate(warehouses []*warehouse, p *product, qty Qty) ([]reservation, bool) {
	for _, w := range warehouses {
		if w.shelves[p].free() >= qty {
			return []reservation{{from: w, qty: qty}}, true
		}
	}
	var parts []reservation
	for _, w := range warehouses {
		if part := min(w.shelves[p].free(), qty); part > 0 {
			parts = append(parts, reservation{from: w, qty: part})
			qty -= part
		}
	}
	return parts, qty == 0
}

// parcel is what left of an order from a warehouse at once.
type parcel struct {
	number int // in its order
	from   string
	items  []parcelItem // in the order of the lines
}

type parcelItem struct {
	sku  string
	unit Unit
	qty  Qty
}

func (p parcel) String() string {
	var items []string
	for _, i := range p.items {
		items = append(items, fmt.Sprintf("%s %s", i.qty.in(i.unit), i.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", p.number, p.from, strings.Join(items, ", "))
}
