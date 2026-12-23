package shop

import (
	"fmt"
	"maps"
	"slices"
)

type product struct {
	sku    SKU
	unit   Unit
	name   string
	price  Money
	tax    Percent
	bulk   map[Qty]Money // the price from each quantity on
	levels map[WarehouseName]Level
}

// Level is what there is of a product, in a warehouse or in all of them.
type Level struct {
	OnHand   Qty
	Reserved Qty // part of OnHand
}

func (l Level) free() Qty { return l.OnHand - l.Reserved }

// adjust adds to what there is in a warehouse, and to what is reserved there.
func (p *product) adjust(w WarehouseName, onHand, reserved Qty) {
	l := p.levels[w]
	p.levels[w] = Level{OnHand: l.OnHand + onHand, Reserved: l.Reserved + reserved}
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

// priceFor is the price of each in a line with that quantity.
func (p *product) priceFor(qty Qty) Money {
	price, reached := p.price, Qty(0)
	for from, bulkPrice := range p.bulk {
		if from <= qty && from > reached {
			price, reached = bulkPrice, from
		}
	}
	return price
}

func (p *product) soldBy() error {
	return fmt.Errorf("%s is sold by the %s", p.sku, p.unit)
}

// checkQty is an error if the product is not sold in such a quantity.
func (p *product) checkQty(qty Qty) error {
	if p.unit == Piece && qty%One != 0 {
		return p.soldBy()
	}
	return nil
}

// SetProduct makes a product, or changes the one there is.
func (s *Shop) SetProduct(sku SKU, name string, price Money, tax Percent, unit Unit) error {
	p, ok := s.products[sku]
	if !ok {
		p = &product{sku: sku, unit: unit, bulk: map[Qty]Money{}, levels: map[WarehouseName]Level{}}
		s.products[sku] = p
	}
	if p.unit != unit {
		return p.soldBy()
	}
	p.name, p.price, p.tax = name, price, tax
	return nil
}

// SetBulk sets the price of each for lines with that quantity or more.
func (s *Shop) SetBulk(sku SKU, from Qty, price Money) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.checkQty(from); err != nil {
		return err
	}
	p.bulk[from] = price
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
	p.adjust(w, qty, 0)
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
	p.adjust(from, -qty, 0)
	p.adjust(to, qty, 0)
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
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		ps := ProductStock{SKU: sku, Unit: p.unit, Total: p.total()}
		for _, w := range s.warehouses {
			if l := p.levels[w]; l.OnHand > 0 {
				ps.Warehouses = append(ps.Warehouses, WarehouseStock{w, l})
			}
		}
		stock = append(stock, ps)
	}
	return stock
}
