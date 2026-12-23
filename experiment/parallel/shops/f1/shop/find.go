package shop

import (
	"fmt"
	"slices"
)

// newShop gives a shop with the warehouse Main and nothing else. None of its maps is nil.
func newShop() Shop {
	return Shop{
		Products:   map[string]Product{},
		Codes:      map[string]Code{},
		Warehouses: []string{Main},
		Stock:      map[Location]Held{},
		Orders:     nil,
		Waiting:    nil,
		Accounts:   map[string]Account{},
	}
}

// findOrder gives the order n. Error: noOrder.
func findOrder(s Shop, n int) (Order, error) {
	if n < 1 || n > len(s.Orders) {
		return Order{}, fmt.Errorf(noOrder, n)
	}
	return s.Orders[n-1], nil
}

// withOrder gives the shop with o in the place of its order n, which exists.
func withOrder(s Shop, n int, o Order) Shop {
	s.Orders = slices.Clone(s.Orders)
	s.Orders[n-1] = o
	return s
}

// checkWarehouse gives the error noWarehouse if there is no such warehouse, and nil if there is.
func checkWarehouse(s Shop, warehouse string) error {
	if !slices.Contains(s.Warehouses, warehouse) {
		return fmt.Errorf(noWarehouse, warehouse)
	}
	return nil
}

// checkQuantity gives the error soldByUnit if q is not whole and the product, by what kilo says, is sold by the unit, and nil if not.
func checkQuantity(sku string, kilo bool, q Quantity) error {
	if !kilo && q%findWhole != 0 {
		return fmt.Errorf(soldByUnit, sku)
	}
	return nil
}

// findWhole is the Quantity of one unit.
const findWhole Quantity = 1000

// findProduct gives the product. Error: noProduct.
func findProduct(s Shop, sku string) (Product, error) {
	p, ok := s.Products[sku]
	if !ok {
		return Product{}, fmt.Errorf(noProduct, sku)
	}
	return p, nil
}
