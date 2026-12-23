package shop

import (
	"fmt"
	"slices"
)

// Main is the warehouse that there is from the start.
const Main WarehouseName = "MAIN"

// Level is what there is of a product, in a warehouse or in all of them.
type Level struct {
	OnHand   Qty
	Reserved Qty // part of OnHand
}

func (l Level) free() Qty { return l.OnHand - l.Reserved }

// Movement is a time that some of a product came into a warehouse or left it.
type Movement struct {
	Qty       Qty // below zero if it left
	Warehouse WarehouseName
	Cause     Cause
}

// Cause is why some of a product moved.
type Cause struct {
	Command string
	Number  int // of the order or the purchase; 0 if there is none
}

func (c Cause) String() string {
	if c.Number == 0 {
		return c.Command
	}
	return fmt.Sprintf("%s %d", c.Command, c.Number)
}

// change adds to what there is in a warehouse, or takes from it if qty is below
// zero. Nothing else does, so that the history always explains what there is.
func (p *product) change(w WarehouseName, qty Qty, why Cause) {
	l := p.levels[w]
	l.OnHand += qty
	p.levels[w] = l
	p.history = append(p.history, Movement{Qty: qty, Warehouse: w, Cause: why})
}

// reserve adds to what is reserved in a warehouse, or takes from it if qty is
// below zero.
func (p *product) reserve(w WarehouseName, qty Qty) {
	l := p.levels[w]
	l.Reserved += qty
	p.levels[w] = l
}

// total is what there is in all the warehouses together.
func (p *product) total() Level {
	var sum Level
	for _, l := range p.levels {
		sum.OnHand += l.OnHand
		sum.Reserved += l.Reserved
	}
	return sum
}

func (s *Shop) checkWarehouse(w WarehouseName) error {
	if !slices.Contains(s.warehouses, w) {
		return fmt.Errorf("no warehouse %s", w)
	}
	return nil
}

// AddWarehouse makes a warehouse.
func (s *Shop) AddWarehouse(w WarehouseName) error {
	if slices.Contains(s.warehouses, w) {
		return fmt.Errorf("warehouse %s exists", w)
	}
	s.warehouses = append(s.warehouses, w)
	return nil
}

// Receive adds what arrives at a warehouse. It returns the orders that were
// waiting and are now placed.
func (s *Shop) Receive(sku SKU, qty Qty, w WarehouseName) ([]OrderNumber, error) {
	p, err := s.product(sku)
	if err != nil {
		return nil, err
	}
	if err := s.checkWarehouse(w); err != nil {
		return nil, err
	}
	if err := p.checkQty(qty); err != nil {
		return nil, err
	}
	p.change(w, qty, Cause{Command: "receive"})
	return s.placeWaiting(), nil
}

// Move takes what is free from a warehouse to another.
func (s *Shop) Move(sku SKU, qty Qty, from, to WarehouseName) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := s.checkWarehouse(from); err != nil {
		return err
	}
	if err := s.checkWarehouse(to); err != nil {
		return err
	}
	if err := p.checkQty(qty); err != nil {
		return err
	}
	if p.levels[from].free() < qty {
		return fmt.Errorf("not enough %s in %s", sku, from)
	}
	why := Cause{Command: "move"}
	p.change(from, -qty, why)
	p.change(to, qty, why)
	return nil
}

// SetMinimum sets the least that the shop wants to have of a product; 0 is no
// minimum.
func (s *Shop) SetMinimum(sku SKU, qty Qty) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.checkQty(qty); err != nil {
		return err
	}
	p.minimum = qty
	return nil
}

// ProductStock is what there is of a product.
type ProductStock struct {
	SKU   SKU
	Unit  Unit
	Total Level
	// Warehouses are those that have any, in the order they were made.
	Warehouses []WarehouseStock
}

// WarehouseStock is what there is of a product in a warehouse.
type WarehouseStock struct {
	Warehouse WarehouseName
	Level     Level
}

// HasWarehouses tells if the shop has more warehouses than the first.
func (s *Shop) HasWarehouses() bool { return len(s.warehouses) > 1 }

// Stock is what there is of every product, by SKU.
func (s *Shop) Stock() []ProductStock {
	var stock []ProductStock
	for _, p := range s.productsBySKU() {
		ps := ProductStock{SKU: p.sku, Unit: p.unit, Total: p.total()}
		for _, w := range s.warehouses {
			if l := p.levels[w]; l.OnHand > 0 {
				ps.Warehouses = append(ps.Warehouses, WarehouseStock{w, l})
			}
		}
		stock = append(stock, ps)
	}
	return stock
}

// History is every movement of a product, from the first, and how it is sold.
func (s *Shop) History(sku SKU) (Unit, []Movement, error) {
	p, err := s.product(sku)
	if err != nil {
		return 0, nil, err
	}
	return p.unit, slices.Clone(p.history), nil
}
