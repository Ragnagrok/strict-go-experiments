package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// addWarehouse writes nothing. Error: `warehouse SOUTH exists`.
func (s *Shop) addWarehouse(c AddWarehouse) (string, error) {
	if slices.ContainsFunc(s.Warehouses, func(w *Warehouse) bool { return w.Name == c.Name }) {
		return "", fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.Warehouses = append(s.Warehouses, &Warehouse{Name: c.Name, Shelves: map[string]Shelf{}})
	return "", nil
}

// receive writes nothing, and does not look at the orders that wait. Errors: `no product APPLE`, `no warehouse SOUTH`, that of
// checkQty.
func (s *Shop) receive(c Receive) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	w, err := s.findWarehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	w.stockChange(c.SKU, c.Qty, 0)
	return "", nil
}

// move writes nothing. Errors: `no product APPLE`, `no warehouse SOUTH` (From first), that of checkQty,
// `not enough APPLE in SOUTH`, if what is free in From is less.
func (s *Shop) move(c Move) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	from, err := s.findWarehouse(c.From)
	if err != nil {
		return "", err
	}
	to, err := s.findWarehouse(c.To)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	if from.stockFree(c.SKU) < c.Qty {
		return "", fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	from.stockChange(c.SKU, -c.Qty, 0)
	to.stockChange(c.SKU, c.Qty, 0)
	return "", nil
}

// listStock writes what `stock` does. It has no errors.
func (s *Shop) listStock(ListStock) (string, error) {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.Products)) {
		kilo := s.Products[sku].Kilo
		b.WriteString(stockLine(sku, s.stockTotal(sku), kilo))
		if len(s.Warehouses) < 2 {
			continue
		}
		for _, w := range s.Warehouses {
			if shelf := w.Shelves[sku]; shelf.There > 0 {
				b.WriteString("  " + stockLine(w.Name, shelf, kilo))
			}
		}
	}
	return b.String(), nil
}

// stockLine is a line of `stock`, of a product or of a warehouse.
func stockLine(name string, shelf Shelf, kilo bool) string {
	line := name + " " + shelf.There.text(kilo)
	if shelf.Reserved > 0 {
		line += " (" + shelf.Reserved.text(kilo) + " reserved)"
	}
	return line + "\n"
}

// stockTotal is what there is of a product in all the warehouses together.
func (s *Shop) stockTotal(sku string) Shelf {
	var total Shelf
	for _, w := range s.Warehouses {
		total.There += w.Shelves[sku].There
		total.Reserved += w.Shelves[sku].Reserved
	}
	return total
}

// stockFree is what the warehouse has of a product and is not reserved.
func (w *Warehouse) stockFree(sku string) Qty {
	return w.Shelves[sku].There - w.Shelves[sku].Reserved
}

// stockChange adds to what the warehouse has of a product, and to what is reserved of it.
func (w *Warehouse) stockChange(sku string, there, reserved Qty) {
	shelf := w.Shelves[sku]
	shelf.There += there
	shelf.Reserved += reserved
	w.Shelves[sku] = shelf
}
