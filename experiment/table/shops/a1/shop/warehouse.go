package shop

import (
	"fmt"
	"strings"
)

// firstWarehouse is there from the start, and what arrives goes to it if nothing else is said.
const firstWarehouse = "MAIN"

// amount is what there is of a product, in one warehouse or in all.
type amount struct {
	stock    Qty
	reserved Qty // of the stock, by the orders that have it to send
}

func (a amount) free() Qty { return a.stock - a.reserved }

func (a amount) plus(b amount) amount {
	return amount{stock: a.stock + b.stock, reserved: a.reserved + b.reserved}
}

// text is the amount as it is written for a product that is sold by the unit u.
func (a amount) text(u Unit) string {
	if a.reserved == 0 {
		return u.text(a.stock)
	}
	return fmt.Sprintf("%s (%s reserved)", u.text(a.stock), u.text(a.reserved))
}

type warehouse struct {
	name string
	has  map[string]amount // by SKU; one that is not here has none
}

func newWarehouse(name string) *warehouse {
	return &warehouse{name: name, has: map[string]amount{}}
}

func (w *warehouse) change(sku string, by amount) { w.has[sku] = w.has[sku].plus(by) }

// lot is a line of an order, or a part of it, in the warehouse where it is reserved.
type lot struct {
	in *warehouse
	line
}

func (l lot) reserve() { l.in.change(l.sku, amount{stock: 0, reserved: l.qty}) }
func (l lot) release() { l.in.change(l.sku, amount{stock: 0, reserved: -l.qty}) }
func (l lot) leave()   { l.in.change(l.sku, amount{stock: -l.qty, reserved: -l.qty}) }

// allot says where to reserve the line, and changes nothing: whole in the first warehouse that has it free, or else what
// each has, until there is enough. It is false if there is not enough in all of them.
func allot(l line, warehouses []*warehouse) ([]lot, bool) {
	for _, w := range warehouses {
		if w.has[l.sku].free() >= l.qty {
			return []lot{{in: w, line: l}}, true
		}
	}
	var lots []lot
	left := l.qty
	for _, w := range warehouses {
		if n := min(left, w.has[l.sku].free()); n > 0 {
			lots = append(lots, lot{in: w, line: line{sku: l.sku, qty: n, unit: l.unit}})
			left -= n
		}
	}
	return lots, left == 0
}

// allotAll is allot for each of the lines, which are of different SKUs, so what one takes does not count for the others.
// If there is not enough for them all, lacks is the first SKU of which there is not, and it is "" if there is.
func allotAll(lines []line, warehouses []*warehouse) (lots []lot, lacks string) {
	for _, l := range lines {
		of, ok := allot(l, warehouses)
		if !ok {
			return nil, l.sku
		}
		lots = append(lots, of...)
	}
	return lots, ""
}

// parcel is what left a warehouse at once for an order.
type parcel struct {
	n     int // in its order, from 1
	from  string
	lines []line
}

func (p parcel) String() string {
	parts := make([]string, len(p.lines))
	for i, l := range p.lines {
		parts[i] = l.String()
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", p.n, p.from, strings.Join(parts, ", "))
}
