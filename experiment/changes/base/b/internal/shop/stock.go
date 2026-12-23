package shop

import (
	"slices"

	"shop/internal/amount"
)

func (s *Shop) warehouse(w Warehouse) error {
	if !s.inventory.has(w) {
		return errNoWarehouse(w)
	}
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
	s.inventory.change(place{sku: sku, warehouse: w}, q, Received{})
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
	if s.inventory.at(place{sku: sku, warehouse: from}).free() < q {
		return errNotEnoughIn(sku, from)
	}
	s.inventory.change(place{sku: sku, warehouse: from}, -q, Moved{})
	s.inventory.change(place{sku: sku, warehouse: to}, q, Moved{})
	return nil
}

// SetMinimum gives the least that the shop wants to have of a product.
func (s *Shop) SetMinimum(sku SKU, q amount.Quantity) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.accepts(q); err != nil {
		return err
	}
	p.minimum = q
	return nil
}

// RemoveMinimum leaves a product without a minimum.
func (s *Shop) RemoveMinimum(sku SKU) error {
	return s.SetMinimum(sku, 0)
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
	for _, p := range s.sortedProducts() {
		levels = append(levels, StockLevel{
			SKU: p.SKU, Measure: p.Measure, All: s.inventory.total(p.SKU), Places: s.placesOf(p.SKU),
		})
	}
	return levels
}

func (s *Shop) placesOf(sku SKU) []PlaceLevel {
	if len(s.inventory.warehouses) == 1 {
		return nil
	}
	var places []PlaceLevel
	for _, w := range s.inventory.warehouses {
		if h := s.inventory.at(place{sku: sku, warehouse: w}); h.Count > 0 {
			places = append(places, PlaceLevel{Warehouse: w, Holding: h})
		}
	}
	return places
}

// History is that of a product.
func (s *Shop) History(sku SKU) (History, error) {
	p, err := s.product(sku)
	if err != nil {
		return History{}, err
	}
	return History{Measure: p.Measure, Movements: slices.Clone(s.inventory.movements[sku])}, nil
}
