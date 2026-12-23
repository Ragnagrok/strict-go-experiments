// Package shop has the rules of the shop: its products, its warehouses, the orders of its customers and what they owe.
// It knows nothing of how the commands are written, nor of how their answers are.
//
// A method that gives an error has changed nothing.
package shop

// Shop is all that a shop has.
type Shop struct {
	products  map[SKU]*product
	inventory *inventory
	codes     map[CodeName]Code
	customers map[string]*customer
	orders    []*order // the one of number n is at n-1
	waiting   []*order // from the one that began to wait first
}

// New is a shop with nothing but its main warehouse.
func New() *Shop {
	return &Shop{
		products:  map[SKU]*product{},
		inventory: newInventory(),
		codes:     map[CodeName]Code{},
		customers: map[string]*customer{},
		orders:    nil,
		waiting:   nil,
	}
}

func (s *Shop) product(sku SKU) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, errNoProduct(sku)
	}
	return p, nil
}

func (s *Shop) warehouse(w Warehouse) error {
	if !s.inventory.has(w) {
		return errNoWarehouse(w)
	}
	return nil
}

func (s *Shop) order(n OrderNumber) (*order, error) {
	if n < 1 || int(n) > len(s.orders) {
		return nil, errNoOrder(n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, errNoCustomer(name)
	}
	return c, nil
}
