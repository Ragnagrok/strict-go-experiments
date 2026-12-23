package shop

import "fmt"

// findProduct has the error `no product APPLE`.
func (s *Shop) findProduct(sku string) (*Product, error) {
	p, ok := s.Products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

// findWarehouse has the error `no warehouse SOUTH`.
func (s *Shop) findWarehouse(name string) (*Warehouse, error) {
	for _, w := range s.Warehouses {
		if w.Name == name {
			return w, nil
		}
	}
	return nil, fmt.Errorf("no warehouse %s", name)
}

// findOrder has the error `no order 7`.
func (s *Shop) findOrder(number int) (*Order, error) {
	if number < 1 || number > len(s.Orders) {
		return nil, fmt.Errorf("no order %d", number)
	}
	return s.Orders[number-1], nil
}

// findCustomer has the error `no customer Ana`.
func (s *Shop) findCustomer(name string) (*Customer, error) {
	c, ok := s.Customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// line is that of the SKU, or nil if the order has none.
func (o *Order) line(sku string) *Line {
	for _, l := range o.Lines {
		if l.SKU == sku {
			return l
		}
	}
	return nil
}
