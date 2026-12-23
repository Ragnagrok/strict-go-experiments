package shop

import (
	"fmt"
	"strings"
)

// Warehouse is the name of a place where there are products.
type Warehouse string

const (
	home     Warehouse = "MAIN" // the one that there is from the start
	anywhere Warehouse = ""     // all of them, for a command that may name one
)

// amounts is how many there are in each warehouse. One that is missing has none.
type amounts map[Warehouse]Qty

func (a amounts) total() Qty {
	var sum Qty
	for _, n := range a {
		sum += n
	}
	return sum
}

func (a amounts) add(more amounts) {
	for w, n := range more {
		a[w] += n
	}
}

func (a amounts) subtract(less amounts) {
	for w, n := range less {
		a[w] -= n
	}
}

// split is from where to take this many of a product, of which there are enough free: all from the first of the
// warehouses that has them, or else what each one has, in their order, until there are enough.
func (p *product) split(qty Qty, warehouses []Warehouse) amounts {
	for _, w := range warehouses {
		if p.free(w) >= qty {
			return amounts{w: qty}
		}
	}
	taken := amounts{}
	for _, w := range warehouses {
		if n := min(qty, p.free(w)); n > 0 {
			taken[w] = n
			qty -= n
		}
	}
	return taken
}

// parcel is what left a warehouse at once for an order.
type parcel struct {
	from  Warehouse
	items []item // in the order of the lines of the order
}

type item struct {
	sku  SKU
	qty  Qty
	unit Unit
}

// writeParcels has a line for each parcel of an order from the one at this index on.
func (o *order) writeParcels(b *strings.Builder, first int) {
	for i, p := range o.parcels[first:] {
		fmt.Fprintf(b, "parcel %d from %s: ", first+i+1, p.from)
		for j, it := range p.items {
			if j > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(b, "%s %s", it.unit.text(it.qty), it.sku)
		}
		b.WriteString("\n")
	}
}

// send makes a parcel of all that an order has reserved in a warehouse.
func (s *Shop) send(o *order, w Warehouse) {
	sent := parcel{from: w}
	for _, l := range o.lines {
		n := l.held[w]
		if n == 0 {
			continue
		}
		p := s.products[l.sku]
		p.count[w] -= n
		p.reserved[w] -= n
		delete(l.held, w)
		sent.items = append(sent.items, item{l.sku, n, l.unit})
	}
	o.parcels = append(o.parcels, sent)
}
