package shop

import (
	"fmt"
	"strings"
)

// mainWarehouse is the one that there is from the start.
const mainWarehouse = "MAIN"

// shelf is what there is of a product in a warehouse.
type shelf struct {
	stock    Quantity // all there is, with what is reserved
	reserved Quantity
}

func (s shelf) free() Quantity { return s.stock - s.reserved }

func (s shelf) plus(other shelf) shelf {
	return shelf{stock: s.stock + other.stock, reserved: s.reserved + other.reserved}
}

// write is what the shelf has, when it is that of the item.
func (s shelf) write(i item) string {
	if s.reserved == 0 {
		return i.write(s.stock)
	}
	return fmt.Sprintf("%s (%s reserved)", i.write(s.stock), i.write(s.reserved))
}

type warehouse struct {
	name    string
	shelves map[string]shelf // by SKU; a product that never was here has none, which is the same as an empty one
}

func newWarehouse(name string) *warehouse {
	return &warehouse{name: name, shelves: map[string]shelf{}}
}

func (w *warehouse) change(sku string, by shelf) { w.shelves[sku] = w.shelves[sku].plus(by) }

func (w *warehouse) receive(sku string, qty Quantity) { w.change(sku, shelf{stock: qty, reserved: 0}) }

// move takes only from what is free.
func (w *warehouse) move(sku string, qty Quantity, to *warehouse) error {
	if w.shelves[sku].free() < qty {
		return fmt.Errorf("not enough %s in %s", sku, w.name)
	}
	w.change(sku, shelf{stock: -qty, reserved: 0})
	to.receive(sku, qty)
	return nil
}

// portion is what an order takes of a product from one warehouse.
type portion struct {
	item
	from *warehouse
	qty  Quantity
}

func (p portion) reserve() { p.from.change(p.sku, shelf{stock: 0, reserved: p.qty}) }
func (p portion) release() { p.from.change(p.sku, shelf{stock: 0, reserved: -p.qty}) }

// leave is for what was reserved.
func (p portion) leave() { p.from.change(p.sku, shelf{stock: -p.qty, reserved: -p.qty}) }

// choose says where to take a quantity from, and reserves nothing: whole from the first warehouse that has it free, or else
// what each one has. It says false when there is not enough in all of them.
func choose(warehouses []*warehouse, i item, qty Quantity) ([]portion, bool) {
	for _, w := range warehouses {
		if w.shelves[i.sku].free() >= qty {
			return []portion{{item: i, from: w, qty: qty}}, true
		}
	}
	var portions []portion
	left := qty
	for _, w := range warehouses {
		if taken := min(left, w.shelves[i.sku].free()); taken > 0 {
			portions = append(portions, portion{item: i, from: w, qty: taken})
			left -= taken
		}
	}
	return portions, left == 0
}

// parcel is what left of an order from a warehouse at once.
type parcel struct {
	number   int // in its order, from 1
	from     string
	portions []portion // in the order of the lines of the order
}

func (p parcel) String() string {
	var items []string
	for _, x := range p.portions {
		items = append(items, fmt.Sprintf("%s %s", x.write(x.qty), x.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", p.number, p.from, strings.Join(items, ", "))
}
