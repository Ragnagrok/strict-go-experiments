package shop

import (
	"slices"

	"shop/internal/amount"
)

// Warehouse is the name of a place where products are kept.
type Warehouse string

// Main is the warehouse that there is from the start.
const Main Warehouse = "MAIN"

// Holding is how many there are of a product, and how many of those are reserved.
type Holding struct {
	Count    amount.Quantity
	Reserved amount.Quantity
}

func (h Holding) free() amount.Quantity {
	return h.Count - h.Reserved
}

// portion is a part of a line of an order, and the warehouse in which it is reserved.
type portion struct {
	warehouse Warehouse
	quantity  amount.Quantity
}

// place is where a product is kept.
type place struct {
	sku       SKU
	warehouse Warehouse
}

// inventory is what there is of each product in each warehouse.
type inventory struct {
	warehouses []Warehouse // in the order in which they were made
	holdings   map[place]Holding
}

func newInventory() *inventory {
	return &inventory{warehouses: []Warehouse{Main}, holdings: map[place]Holding{}}
}

func (inv *inventory) has(w Warehouse) bool {
	return slices.Contains(inv.warehouses, w)
}

// change adds to what there is, and to what is reserved, in a place.
func (inv *inventory) change(at place, count, reserved amount.Quantity) {
	h := inv.holdings[at]
	inv.holdings[at] = Holding{Count: h.Count + count, Reserved: h.Reserved + reserved}
}

func (inv *inventory) free(at place) amount.Quantity {
	return inv.holdings[at].free()
}

// find looks for this many that are free: all in the first warehouse that has them, or else what each has, in order,
// until there is enough. It reserves nothing.
func (inv *inventory) find(sku SKU, q amount.Quantity) ([]portion, bool) {
	var parts []portion
	missing := q
	for _, w := range inv.warehouses {
		free := inv.free(place{sku: sku, warehouse: w})
		if free >= q {
			return []portion{{warehouse: w, quantity: q}}, true
		}
		if taken := min(free, missing); taken > 0 {
			parts = append(parts, portion{warehouse: w, quantity: taken})
			missing -= taken
		}
	}
	return parts, missing == 0
}

func (inv *inventory) reserve(sku SKU, parts []portion) {
	for _, part := range parts {
		inv.change(place{sku: sku, warehouse: part.warehouse}, 0, part.quantity)
	}
}

func (inv *inventory) release(sku SKU, parts []portion) {
	for _, part := range parts {
		inv.change(place{sku: sku, warehouse: part.warehouse}, 0, -part.quantity)
	}
}

// send takes out what was reserved.
func (inv *inventory) send(sku SKU, part portion) {
	inv.change(place{sku: sku, warehouse: part.warehouse}, -part.quantity, -part.quantity)
}
