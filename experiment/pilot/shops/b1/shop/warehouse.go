package shop

import (
	"fmt"
	"slices"
	"strings"
)

// mainWarehouse is the one that there is from the start.
const mainWarehouse = "MAIN"

type warehouse struct {
	name     string
	have     map[string]Quantity // all there is of each SKU, with what is reserved
	reserved map[string]Quantity // what the parcels that are still here have of each SKU
}

func newWarehouse(name string) *warehouse {
	return &warehouse{name: name, have: map[string]Quantity{}, reserved: map[string]Quantity{}}
}

func (w *warehouse) free(sku string) Quantity { return w.have[sku] - w.reserved[sku] }

// packed is what a parcel has of a product.
type packed struct {
	sku  string
	unit Unit
	qty  Quantity
}

// parcel is what an order has in a warehouse, in the order of the lines of the order. It leaves whole.
type parcel struct {
	from    *warehouse
	content []packed
}

func (p parcel) reserve() {
	for _, c := range p.content {
		p.from.reserved[c.sku] += c.qty
	}
}

func (p parcel) release() {
	for _, c := range p.content {
		p.from.reserved[c.sku] -= c.qty
	}
}

func (p parcel) leave() {
	p.release()
	for _, c := range p.content {
		p.from.have[c.sku] -= c.qty
	}
}

// parcelLines writes the parcels, that are numbered from first.
func parcelLines(first int, parcels []parcel) string {
	var s strings.Builder
	for i, p := range parcels {
		content := make([]string, 0, len(p.content))
		for _, c := range p.content {
			content = append(content, c.unit.write(c.qty)+" "+c.sku)
		}
		fmt.Fprintf(&s, "parcel %d from %s: %s\n", first+i, p.from.name, strings.Join(content, ", "))
	}
	return s.String()
}

// pack shares the lines among the warehouses, which have enough together: a parcel for each one that gives something, in their
// order. It reserves nothing.
func pack(lines []*line, warehouses []*warehouse) []parcel {
	contents := make([][]packed, len(warehouses))
	for _, l := range lines { // each of another SKU, so that none takes what is for another
		for i, qty := range share(l.product.sku, l.qty, warehouses) {
			if qty > 0 {
				contents[i] = append(contents[i], packed{sku: l.product.sku, unit: l.product.unit, qty: qty})
			}
		}
	}
	var parcels []parcel
	for i, w := range warehouses {
		if len(contents[i]) > 0 {
			parcels = append(parcels, parcel{from: w, content: contents[i]})
		}
	}
	return parcels
}

// share is how many each warehouse gives: the first that has them all free, or else what each has free until there are enough.
func share(sku string, qty Quantity, warehouses []*warehouse) []Quantity {
	given := make([]Quantity, len(warehouses))
	if i := slices.IndexFunc(warehouses, func(w *warehouse) bool { return w.free(sku) >= qty }); i >= 0 {
		given[i] = qty
		return given
	}
	for i, w := range warehouses {
		given[i] = min(qty, w.free(sku))
		qty -= given[i]
	}
	return given
}
