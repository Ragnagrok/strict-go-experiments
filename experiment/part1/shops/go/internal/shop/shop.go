// Package shop keeps a shop: its products, what there is of each in every
// warehouse, the orders, and what the customers owe.
//
// Every method of [Shop] either does all that it says or returns an error and
// changes nothing. The text of the errors is what the user of the shop reads.
package shop

import (
	"fmt"
	"slices"
)

type (
	SKU           string
	WarehouseName string
	CodeName      string
	OrderNumber   int
)

// Main is the warehouse that there is from the start.
const Main WarehouseName = "MAIN"

// Shop is a whole shop. It is not safe for concurrent use.
type Shop struct {
	products   map[SKU]*product
	warehouses []WarehouseName // in the order they were made
	codes      map[CodeName]*code
	orders     []*order // order n is at n-1
	waiting    []*order // those in state Waiting, by when they began to wait
	customers  map[string]*customer
}

// New is an empty shop.
func New() *Shop {
	return &Shop{
		products:   map[SKU]*product{},
		warehouses: []WarehouseName{Main},
		codes:      map[CodeName]*code{},
		customers:  map[string]*customer{},
	}
}

func (s *Shop) product(sku SKU) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (s *Shop) checkWarehouse(w WarehouseName) error {
	if !slices.Contains(s.warehouses, w) {
		return fmt.Errorf("no warehouse %s", w)
	}
	return nil
}

func (s *Shop) order(n OrderNumber) (*order, error) {
	if n < 1 || int(n) > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}
