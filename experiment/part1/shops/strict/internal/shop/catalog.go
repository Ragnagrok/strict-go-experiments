package shop

import (
	"cmp"
	"slices"

	"shop/internal/amount"
)

// SetProduct makes a product, or changes the one there is, which has to be sold as it was.
func (s *Shop) SetProduct(p Product) error {
	old, ok := s.products[p.SKU]
	if !ok {
		s.products[p.SKU] = &product{Product: p, bulk: map[amount.Quantity]amount.Money{}}
		return nil
	}
	if old.Measure != p.Measure {
		return errSoldBy(old.SKU, old.Measure)
	}
	old.Product = p
	return nil
}

// SetBulk gives the price that each has in a line of this many or more.
func (s *Shop) SetBulk(sku SKU, from amount.Quantity, price amount.Money) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.accepts(from); err != nil {
		return err
	}
	p.bulk[from] = price
	return nil
}

// SetCode makes a code, or changes the one there is.
func (s *Shop) SetCode(code Code) error {
	for _, sku := range code.SKUs {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	s.codes[code.Name] = code
	return nil
}

// AddWarehouse makes a warehouse.
func (s *Shop) AddWarehouse(w Warehouse) error {
	if s.inventory.has(w) {
		return errWarehouseExists(w)
	}
	s.inventory.warehouses = append(s.inventory.warehouses, w)
	return nil
}

// Receive puts more of a product in a warehouse. It gives the orders that waited for it and are now placed.
func (s *Shop) Receive(sku SKU, q amount.Quantity, w Warehouse) ([]OrderNumber, error) {
	p, err := s.product(sku)
	if err != nil {
		return nil, err
	}
	if err := s.warehouse(w); err != nil {
		return nil, err
	}
	if err := p.accepts(q); err != nil {
		return nil, err
	}
	s.inventory.change(place{sku: sku, warehouse: w}, q, 0)
	return s.placeWaiting(), nil
}

// Move takes what is free in a warehouse to another.
func (s *Shop) Move(sku SKU, q amount.Quantity, from, to Warehouse) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := s.warehouse(from); err != nil {
		return err
	}
	if err := s.warehouse(to); err != nil {
		return err
	}
	if err := p.accepts(q); err != nil {
		return err
	}
	if s.inventory.free(place{sku: sku, warehouse: from}) < q {
		return errNotEnoughIn(sku, from)
	}
	s.inventory.change(place{sku: sku, warehouse: from}, -q, 0)
	s.inventory.change(place{sku: sku, warehouse: to}, q, 0)
	return nil
}

// StockLevel is what there is of a product.
type StockLevel struct {
	SKU     SKU
	Measure Measure
	All     Holding
	Places  []PlaceLevel // the warehouses that have any, if the shop has more than one
}

// PlaceLevel is what there is of a product in a warehouse.
type PlaceLevel struct {
	Warehouse Warehouse
	Holding   Holding
}

// Stock is what there is of each product, by SKU.
func (s *Shop) Stock() []StockLevel {
	levels := make([]StockLevel, 0, len(s.products))
	for _, p := range s.products {
		levels = append(levels, s.stockOf(p))
	}
	slices.SortFunc(levels, func(a, b StockLevel) int { return cmp.Compare(a.SKU, b.SKU) })
	return levels
}

func (s *Shop) stockOf(p *product) StockLevel {
	level := StockLevel{SKU: p.SKU, Measure: p.Measure, All: Holding{Count: 0, Reserved: 0}, Places: nil}
	for _, w := range s.inventory.warehouses {
		h := s.inventory.holdings[place{sku: p.SKU, warehouse: w}]
		level.All.Count += h.Count
		level.All.Reserved += h.Reserved
		if h.Count > 0 && len(s.inventory.warehouses) > 1 {
			level.Places = append(level.Places, PlaceLevel{Warehouse: w, Holding: h})
		}
	}
	return level
}
