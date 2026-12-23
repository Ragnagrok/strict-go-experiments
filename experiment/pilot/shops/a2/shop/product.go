package shop

import (
	"fmt"
	"slices"
)

// product is what the shop knows of a SKU.
type product struct {
	label   label
	unit    Unit
	bulk    map[Qty]Money        // the price of each, from each quantity
	shelves map[Warehouse]*shelf // where there is, or was, any of it: see at
}

// shelf is what a warehouse has of a product.
type shelf struct {
	there    Qty // all that there is, with what is reserved
	reserved Qty // by the orders, and still to send
}

func (s shelf) free() Qty { return s.there - s.reserved }

// written is how much there is, and how much of that is reserved, if any is.
func (s shelf) written(u Unit) string {
	if s.reserved == 0 {
		return u.written(s.there)
	}
	return fmt.Sprintf("%s (%s reserved)", u.written(s.there), u.written(s.reserved))
}

func newProduct(l label, u Unit) *product {
	return &product{label: l, unit: u, bulk: map[Qty]Money{}, shelves: map[Warehouse]*shelf{}}
}

// labelFor is the label in a line with this much: its price is that of the largest quantity of bulk that it reaches.
func (p *product) labelFor(qty Qty) label {
	l, reached := p.label, Qty(0)
	for from, price := range p.bulk {
		if from <= qty && from > reached {
			l.price, reached = price, from
		}
	}
	return l
}

// at is the shelf of a warehouse, which can be changed.
func (p *product) at(w Warehouse) *shelf {
	s, ok := p.shelves[w]
	if !ok {
		s = &shelf{there: 0, reserved: 0}
		p.shelves[w] = s
	}
	return s
}

// all is what there is in all the warehouses together.
func (p *product) all() shelf {
	all := shelf{there: 0, reserved: 0}
	for _, s := range p.shelves {
		all.there += s.there
		all.reserved += s.reserved
	}
	return all
}

// allot says how much to take from each warehouse, without taking them: all from the first that has it free or, if none
// has, what each has free, in order, until there is enough. It says false if there is not enough in all of them.
func (p *product) allot(qty Qty, warehouses []Warehouse) (map[Warehouse]Qty, bool) {
	whole := slices.IndexFunc(warehouses, func(w Warehouse) bool { return p.at(w).free() >= qty })
	if whole >= 0 {
		return map[Warehouse]Qty{warehouses[whole]: qty}, true
	}
	from := map[Warehouse]Qty{}
	for _, w := range warehouses {
		if n := min(qty, p.at(w).free()); n > 0 {
			from[w] = n
			qty -= n
		}
	}
	return from, qty == 0
}
