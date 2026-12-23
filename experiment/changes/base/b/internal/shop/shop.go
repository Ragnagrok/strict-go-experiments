// Package shop has the rules of the shop: its products, its warehouses, the orders of its customers, what they owe, and
// what it buys. It knows nothing of how the commands are written, nor of how their answers are.
//
// A method that gives an error has changed nothing.
package shop

import "shop/internal/amount"

// Shop is all that a shop has.
type Shop struct {
	products  map[SKU]*product
	lists     map[ListName]map[SKU]amount.Money
	codes     map[CodeName]Code
	inventory *inventory
	customers map[string]*customer
	orders    []*order // the one of number n is at n-1
	waiting   []*order // from the one that began to wait first
	suppliers map[string]bool
	purchases []*purchase // the one of number n is at n-1
}

// New is a shop with nothing but its main warehouse.
func New() *Shop {
	return &Shop{
		products:  map[SKU]*product{},
		lists:     map[ListName]map[SKU]amount.Money{},
		codes:     map[CodeName]Code{},
		inventory: newInventory(),
		customers: map[string]*customer{},
		orders:    nil,
		waiting:   nil,
		suppliers: map[string]bool{},
		purchases: nil,
	}
}
