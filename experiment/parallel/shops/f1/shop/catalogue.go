package shop

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// The commands on products, codes and warehouses. Each gives the shop after it or, with an error, the same that it received. The
// errors are tried in the order in which they are listed.

// addProduct makes the product, or gives another name, price and tax to the one there is, whose Bulk stays. Errors: soldByKilo or
// soldByUnit, what the one there is is, if the command says the other.
func addProduct(s Shop, c AddProduct) (Shop, error) {
	old, exists := s.Products[c.SKU]
	switch {
	case exists && old.Kilo && !c.Kilo:
		return s, fmt.Errorf(soldByKilo, c.SKU)
	case exists && !old.Kilo && c.Kilo:
		return s, fmt.Errorf(soldByUnit, c.SKU)
	}
	return catalogueWith(s, c.SKU, Product{Name: c.Name, Price: c.Price, Tax: c.Tax, Kilo: c.Kilo, Bulk: old.Bulk}), nil
}

// addBulk adds the price, or puts it in the place of the one of the same From. Errors: noProduct, soldByUnit.
func addBulk(s Shop, c AddBulk) (Shop, error) {
	p, err := findProduct(s, c.SKU)
	if err != nil {
		return s, err
	}
	if err := checkQuantity(c.SKU, p.Kilo, c.From); err != nil {
		return s, err
	}
	b := Bulk{From: c.From, Price: c.Price}
	i, found := slices.BinarySearchFunc(p.Bulk, c.From, func(b Bulk, from Quantity) int { return cmp.Compare(b.From, from) })
	p.Bulk = slices.Clone(p.Bulk)
	if found {
		p.Bulk[i] = b
	} else {
		p.Bulk = slices.Insert(p.Bulk, i, b)
	}
	return catalogueWith(s, c.SKU, p), nil
}

// addCode adds the code, or puts it in the place of the one of the same name. Error: noProduct, for the first that there is not.
func addCode(s Shop, c AddCode) (Shop, error) {
	for _, sku := range c.Code.SKUs {
		if _, err := findProduct(s, sku); err != nil {
			return s, err
		}
	}
	s.Codes = maps.Clone(s.Codes)
	s.Codes[c.Code.Name] = c.Code
	return s, nil
}

// addWarehouse adds it after the others. Error: warehouseExists.
func addWarehouse(s Shop, c AddWarehouse) (Shop, error) {
	if slices.Contains(s.Warehouses, c.Warehouse) {
		return s, fmt.Errorf(warehouseExists, c.Warehouse)
	}
	s.Warehouses = append(slices.Clone(s.Warehouses), c.Warehouse)
	return s, nil
}

// receive only adds what arrives: whoever calls it looks then at the orders that wait. Errors: noProduct, noWarehouse, soldByUnit.
func receive(s Shop, c Receive) (Shop, error) {
	p, err := findProduct(s, c.SKU)
	if err != nil {
		return s, err
	}
	if err := checkWarehouse(s, c.Warehouse); err != nil {
		return s, err
	}
	if err := checkQuantity(c.SKU, p.Kilo, c.Quantity); err != nil {
		return s, err
	}
	return arrive(s, c.SKU, c.Warehouse, c.Quantity), nil
}

// move takes from what is free in From. From and To may be the same, and then nothing changes. Errors: noProduct, noWarehouse for From,
// noWarehouse for To, soldByUnit, notEnoughIn.
func move(s Shop, c Move) (Shop, error) {
	p, err := findProduct(s, c.SKU)
	if err != nil {
		return s, err
	}
	if err := checkWarehouse(s, c.From); err != nil {
		return s, err
	}
	if err := checkWarehouse(s, c.To); err != nil {
		return s, err
	}
	if err := checkQuantity(c.SKU, p.Kilo, c.Quantity); err != nil {
		return s, err
	}
	if stockFree(s.Stock[Location{SKU: c.SKU, Warehouse: c.From}]) < c.Quantity {
		return s, fmt.Errorf(notEnoughIn, c.SKU, c.From)
	}
	return arrive(arrive(s, c.SKU, c.From, -c.Quantity), c.SKU, c.To, c.Quantity), nil
}

// catalogueWith gives the shop with p as the product of that SKU.
func catalogueWith(s Shop, sku string, p Product) Shop {
	s.Products = maps.Clone(s.Products)
	s.Products[sku] = p
	return s
}
