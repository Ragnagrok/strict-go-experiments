package shop

import (
	"fmt"
	"slices"
)

// mainWarehouse is the warehouse there is from the start: where a receive with no warehouse puts what arrives.
const mainWarehouse = "MAIN"

// warehouseIndex is the place of the warehouse called name, in the order the warehouses were made, or -1.
func (s *Shop) warehouseIndex(name string) int { return slices.Index(s.warehouses, name) }

// addWarehouse makes a warehouse, with nothing in it. Every product gets a level for it, and every line of an order
// a place for it, so that the places of all of them are always those of the warehouses.
func (s *Shop) addWarehouse(c Warehouse) (string, error) {
	if s.warehouseIndex(c.Name) >= 0 {
		return "", fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.warehouses = append(s.warehouses, c.Name)
	for _, p := range s.products {
		p.stock = append(p.stock, level{onHand: 0, reserved: 0})
	}
	for _, o := range s.orders {
		for i := range o.lines {
			o.lines[i].alloc = append(o.lines[i].alloc, 0)
		}
	}
	return "", nil
}

// moveStock takes a quantity of a product from one warehouse to another. What is reserved does not move: only what
// is free can be taken.
func (s *Shop) moveStock(c Move) (string, error) {
	p, ok := s.products[c.SKU]
	if !ok {
		return "", fmt.Errorf("no product %s", c.SKU)
	}
	from := s.warehouseIndex(c.From)
	if from < 0 {
		return "", fmt.Errorf("no warehouse %s", c.From)
	}
	to := s.warehouseIndex(c.To)
	if to < 0 {
		return "", fmt.Errorf("no warehouse %s", c.To)
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	if p.stock[from].free() < c.Qty {
		return "", fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	p.stock[from].onHand -= c.Qty
	p.stock[to].onHand += c.Qty
	return "", nil
}
