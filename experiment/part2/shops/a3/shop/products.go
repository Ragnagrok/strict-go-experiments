package shop

import "fmt"

// label is what an order says of a product.
type label struct {
	name  string
	price money // of a unit or of a kilo, without the tax
	tax   percent
	unit  unit
}

type product struct {
	label
	bulk map[measure]money // the price of each, from that quantity in an order
}

// priceFor is what each unit or kilo costs in a line of that much.
func (p *product) priceFor(qty measure) money {
	price, from := p.price, measure(0)
	for q, bulkPrice := range p.bulk {
		if from < q && q <= qty {
			price, from = bulkPrice, q
		}
	}
	return price
}

func (s *Shop) findProduct(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (c setProduct) do(s *Shop) (string, error) {
	if p, ok := s.products[c.sku]; ok {
		if p.unit != c.unit {
			return "", p.unit.errSold(c.sku)
		}
		p.label = c.label
	} else {
		s.products[c.sku] = &product{label: c.label, bulk: map[measure]money{}}
	}
	return "", nil
}

func (c setBulk) do(s *Shop) (string, error) {
	p, err := s.findProduct(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.unit.check(c.sku, c.qty); err != nil {
		return "", err
	}
	p.bulk[c.qty] = c.price
	return "", nil
}
