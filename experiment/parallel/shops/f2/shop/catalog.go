package shop

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// product is the one of that SKU. Error: "no product APPLE".
func (s Shop) product(sku string) (Product, error) {
	p, ok := s.Products[sku]
	if !ok {
		return Product{}, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

// checkWarehouse gives the error "no warehouse SOUTH" if there is not that one.
func (s Shop) checkWarehouse(name string) error {
	if !slices.Contains(s.Warehouses, name) {
		return fmt.Errorf("no warehouse %s", name)
	}
	return nil
}

// checkUnit gives the error "PEN is sold by the unit" if kilo is false and q is not whole.
func checkUnit(sku string, kilo bool, q Qty) error {
	if !kilo && q%one != 0 {
		return stockSoldBy(sku, kilo)
	}
	return nil
}

// do makes the product or changes its name, price and tax; its Bulk stays. It writes nothing.
// Error, if there is one that is sold the other way, saying how it is: "APPLE is sold by the kilo" or "PEN is sold by the unit".
func (c SetProduct) do(s Shop) (Shop, string, error) {
	old, ok := s.Products[c.SKU]
	if ok && old.Kilo != c.Kilo {
		return s, "", stockSoldBy(c.SKU, old.Kilo)
	}
	p := Product{Name: c.Name, Price: c.Price, Tax: c.Tax, Kilo: c.Kilo, Bulk: old.Bulk}
	return s.stockWithProduct(c.SKU, p), "", nil
}

// do sets the price from that quantity, in place of the one of the same From. It writes nothing.
// Errors: that of product, that of checkUnit.
func (c SetBulk) do(s Shop) (Shop, string, error) {
	p, err := s.product(c.SKU)
	if err != nil {
		return s, "", err
	}
	if err := checkUnit(c.SKU, p.Kilo, c.From); err != nil {
		return s, "", err
	}
	bulk := Bulk{From: c.From, Price: c.Price}
	i, found := slices.BinarySearchFunc(p.Bulk, c.From, func(b Bulk, from Qty) int { return cmp.Compare(b.From, from) })
	rest := p.Bulk[i:]
	if found {
		rest = p.Bulk[i+1:]
	}
	p.Bulk = slices.Concat(p.Bulk[:i], []Bulk{bulk}, rest)
	return s.stockWithProduct(c.SKU, p), "", nil
}

// do sets the code, in place of the one of the same name. It writes nothing.
// Error: that of product, for the first of its SKUs that there is not.
func (c SetCode) do(s Shop) (Shop, string, error) {
	for _, sku := range c.Code.SKUs {
		if _, err := s.product(sku); err != nil {
			return s, "", err
		}
	}
	s.Codes = maps.Clone(s.Codes)
	s.Codes[c.Code.Name] = c.Code
	return s, "", nil
}

// do adds the warehouse, the last. It writes nothing. Error: "warehouse SOUTH exists".
func (c NewWarehouse) do(s Shop) (Shop, string, error) {
	if slices.Contains(s.Warehouses, c.Name) {
		return s, "", fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.Warehouses = slices.Concat(s.Warehouses, []string{c.Name})
	return s, "", nil
}

// stockSoldBy is the error that says how it is sold.
func stockSoldBy(sku string, kilo bool) error {
	if kilo {
		return fmt.Errorf("%s is sold by the kilo", sku)
	}
	return fmt.Errorf("%s is sold by the unit", sku)
}

func (s Shop) stockWithProduct(sku string, p Product) Shop {
	s.Products = maps.Clone(s.Products)
	s.Products[sku] = p
	return s
}
