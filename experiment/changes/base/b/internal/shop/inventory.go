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

func (h Holding) plus(other Holding) Holding {
	return Holding{Count: h.Count + other.Count, Reserved: h.Reserved + other.Reserved}
}

// place is where a product is kept.
type place struct {
	sku       SKU
	warehouse Warehouse
}

// portion is a part of a line of an order, and the warehouse in which it is reserved.
type portion struct {
	warehouse Warehouse
	quantity  amount.Quantity
}

// inventory is what there is of each product in each warehouse, and how it came to be so.
type inventory struct {
	warehouses []Warehouse // in the order in which they were made
	holdings   map[place]Holding
	movements  map[SKU][]Movement // from the first
}

func newInventory() *inventory {
	return &inventory{
		warehouses: []Warehouse{Main},
		holdings:   map[place]Holding{},
		movements:  map[SKU][]Movement{},
	}
}

func (inv *inventory) has(w Warehouse) bool {
	return slices.Contains(inv.warehouses, w)
}

func (inv *inventory) at(p place) Holding {
	h, ok := inv.holdings[p]
	if !ok {
		return Holding{Count: 0, Reserved: 0}
	}
	return h
}

// total is what there is of a product in all the warehouses together.
func (inv *inventory) total(sku SKU) Holding {
	total := Holding{Count: 0, Reserved: 0}
	for _, w := range inv.warehouses {
		total = total.plus(inv.at(place{sku: sku, warehouse: w}))
	}
	return total
}

// change puts more of a product in a warehouse or, below 0, takes it out. Nothing else changes how many there are, so
// that the history of a product has all that happened to it.
func (inv *inventory) change(at place, q amount.Quantity, why Cause) {
	inv.holdings[at] = inv.at(at).plus(Holding{Count: q, Reserved: 0})
	inv.movements[at.sku] = append(inv.movements[at.sku], Movement{Quantity: q, Warehouse: at.warehouse, Cause: why})
}

// find looks for this many that are free: all in the first warehouse that has them, or else what each has, in order,
// until there is enough. It reserves nothing.
func (inv *inventory) find(sku SKU, q amount.Quantity) ([]portion, bool) {
	var parts []portion
	missing := q
	for _, w := range inv.warehouses {
		free := inv.at(place{sku: sku, warehouse: w}).free()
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

func (inv *inventory) reserve(sku SKU, part portion) {
	at := place{sku: sku, warehouse: part.warehouse}
	inv.holdings[at] = inv.at(at).plus(Holding{Count: 0, Reserved: part.quantity})
}

func (inv *inventory) release(sku SKU, part portion) {
	inv.reserve(sku, portion{warehouse: part.warehouse, quantity: -part.quantity})
}
