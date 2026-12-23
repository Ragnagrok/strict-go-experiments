package shop

import "fmt"

// New is a shop with nothing but the warehouse MAIN, and none of its maps nil.
func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		warehouses: []*warehouse{{name: mainWarehouse, stock: map[string]stock{}}},
		codes:      map[string]discount{},
		customers:  map[string]*customer{},
	}
}

// setProduct writes nothing. A product that there is keeps its bulk. Errors: `APPLE is sold by the kilo` or
// `PEN is sold by the unit`, if it was sold in the other way.
func (s *Shop) setProduct(c SetProduct) (string, error) {
	p, ok := s.products[c.SKU]
	if !ok {
		p = &product{sku: c.SKU, kg: c.Kg, bulk: map[Qty]Money{}}
		s.products[c.SKU] = p
	}
	if p.kg != c.Kg {
		return "", p.soldByError()
	}
	p.name, p.price, p.tax = c.Name, c.Price, c.Tax
	return "", nil
}

// setBulk writes nothing. Errors: `no product APPLE`, `PEN is sold by the unit`.
func (s *Shop) setBulk(c SetBulk) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	p.bulk[c.Qty] = c.Price
	return "", nil
}

// setCode writes nothing. Error: `no product APPLE`, for the first that there is not.
func (s *Shop) setCode(c SetCode) (string, error) {
	for _, sku := range c.Discount.skus {
		if _, err := s.findProduct(sku); err != nil {
			return "", err
		}
	}
	s.codes[c.Code] = c.Discount
	return "", nil
}

// findProduct has the error `no product APPLE`.
func (s *Shop) findProduct(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

// checkQty has the error `PEN is sold by the unit`, if it is and q is not whole.
func (p *product) checkQty(q Qty) error {
	if !p.kg && q%one != 0 {
		return p.soldByError()
	}
	return nil
}

// soldByError is always an error, which says how the product is sold.
func (p *product) soldByError() error {
	if p.kg {
		return fmt.Errorf("%s is sold by the kilo", p.sku)
	}
	return fmt.Errorf("%s is sold by the unit", p.sku)
}
