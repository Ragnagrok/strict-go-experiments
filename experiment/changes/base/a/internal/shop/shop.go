// Package shop keeps a shop: its products, what there is of each in every
// warehouse, the orders, what the customers owe, and what the shop buys.
//
// Every method of [Shop] either does all that it says or returns an error and
// changes nothing. The text of the errors is what the user of the shop reads.
// Those after which there may be more of something free also place the orders
// that were waiting for it, and return them.
package shop

import "fmt"

type (
	SKU            string
	WarehouseName  string
	CodeName       string
	ListName       string
	OrderNumber    int
	PurchaseNumber int
)

// Shop is a whole shop. It is not safe for concurrent use.
type Shop struct {
	products   map[SKU]*product
	warehouses []WarehouseName // in the order they were made
	lists      map[ListName]priceList
	codes      map[CodeName]*code
	orders     []*order // order n is at n-1
	waiting    []*order // those in state Waiting, by when they began to wait
	customers  map[string]*customer
	suppliers  map[string]supplier
	purchases  []*purchase // purchase n is at n-1
}

// New is an empty shop.
func New() *Shop {
	return &Shop{
		products:   map[SKU]*product{},
		warehouses: []WarehouseName{Main},
		lists:      map[ListName]priceList{},
		codes:      map[CodeName]*code{},
		customers:  map[string]*customer{},
		suppliers:  map[string]supplier{},
	}
}

// find looks for something by its name. The kind is what the error calls it.
func find[K ~string, V any](all map[K]V, kind string, name K) (V, error) {
	v, ok := all[name]
	if !ok {
		return v, fmt.Errorf("no %s %s", kind, name)
	}
	return v, nil
}

// nth looks for something by its number, from 1.
func nth[N ~int, V any](all []*V, kind string, n N) (*V, error) {
	if n < 1 || int(n) > len(all) {
		return nil, fmt.Errorf("no %s %d", kind, n)
	}
	return all[n-1], nil
}

func (s *Shop) product(sku SKU) (*product, error) { return find(s.products, "product", sku) }

func (s *Shop) customer(name string) (*customer, error) { return find(s.customers, "customer", name) }

func (s *Shop) order(n OrderNumber) (*order, error) { return nth(s.orders, "order", n) }

func (s *Shop) purchase(n PurchaseNumber) (*purchase, error) { return nth(s.purchases, "purchase", n) }
