package shop

import (
	"cmp"
	"slices"
)

// setProduct writes nothing. A product that there is keeps its Bulk. Errors, if it was sold the other way:
// `APPLE is sold by the kilo`, `PEN is sold by the unit`.
func (s *Shop) setProduct(c SetProduct) (string, error) {
	p, ok := s.Products[c.SKU]
	if !ok {
		p = &Product{SKU: c.SKU, Kilo: c.Kilo}
		s.Products[c.SKU] = p
	}
	if p.Kilo != c.Kilo {
		return "", p.soldAsError()
	}
	p.Name, p.Price, p.Tax = c.Name, c.Price, c.Tax
	return "", nil
}

// setBulk writes nothing. Errors: `no product APPLE`, that of checkQty.
func (s *Shop) setBulk(c SetBulk) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.From); err != nil {
		return "", err
	}
	p.putBulk(Bulk{From: c.From, Price: c.Price})
	return "", nil
}

// putBulk keeps Bulk in order, and takes the place of the one with the same From.
func (p *Product) putBulk(b Bulk) {
	i, found := slices.BinarySearchFunc(p.Bulk, b.From, func(b Bulk, from Qty) int { return cmp.Compare(b.From, from) })
	if found {
		p.Bulk[i] = b
		return
	}
	p.Bulk = slices.Insert(p.Bulk, i, b)
}

// setCode writes nothing. Error: `no product APPLE`, the first that there is not.
func (s *Shop) setCode(c SetCode) (string, error) {
	for _, sku := range c.Discount.SKUs {
		if _, err := s.findProduct(sku); err != nil {
			return "", err
		}
	}
	s.Codes[c.Code] = c.Discount
	return "", nil
}
