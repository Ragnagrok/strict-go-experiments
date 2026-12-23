package shop

import (
	"fmt"
	"maps"
	"slices"
)

type product struct {
	sku     SKU
	unit    Unit
	name    string
	price   Money
	tax     Percent
	bulk    map[Qty]Money // the price from each quantity on
	minimum Qty           // the least that the shop wants to have; 0 if it does not say
	cost    *Money        // of each, in the purchase that last arrived; nil if none has
	levels  map[WarehouseName]Level
	history []Movement
}

// priceList has the prices of some products, for the customers who buy by it.
type priceList map[SKU]Money

// priceFor is the price of each in a line with that quantity, for who buys by a
// list, which may be nil.
func (p *product) priceFor(qty Qty, list priceList) Money {
	listed, isListed := list[p.sku]
	bulk, isBulk := p.bulkPrice(qty)
	switch {
	case isListed && isBulk:
		return min(listed, bulk)
	case isListed:
		return listed
	case isBulk:
		return bulk
	}
	return p.price
}

// bulkPrice is that of the largest quantity which this one reaches, if any.
func (p *product) bulkPrice(qty Qty) (price Money, ok bool) {
	var reached Qty
	for from, bulkPrice := range p.bulk {
		if from <= qty && from > reached {
			price, reached = bulkPrice, from
		}
	}
	return price, reached > 0
}

func (p *product) goods(qty Qty) Goods { return Goods{SKU: p.sku, Unit: p.unit, Qty: qty} }

// costOf is what the shop paid for a quantity, or nil if that is not known.
func (p *product) costOf(qty Qty) *Money {
	if p.cost == nil {
		return nil
	}
	return new(qty.cost(*p.cost))
}

func (p *product) soldBy() error {
	return fmt.Errorf("%s is sold by the %s", p.sku, p.unit)
}

// checkQty is an error if the product is not sold in such a quantity.
func (p *product) checkQty(qty Qty) error {
	if p.unit == Piece && qty%One != 0 {
		return p.soldBy()
	}
	return nil
}

// productsBySKU are all the products, in that order.
func (s *Shop) productsBySKU() []*product {
	var all []*product
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		all = append(all, s.products[sku])
	}
	return all
}

// SetProduct makes a product, or changes the one there is.
func (s *Shop) SetProduct(sku SKU, name string, price Money, tax Percent, unit Unit) error {
	p, ok := s.products[sku]
	if !ok {
		p = &product{sku: sku, unit: unit, bulk: map[Qty]Money{}, levels: map[WarehouseName]Level{}}
		s.products[sku] = p
	}
	if p.unit != unit {
		return p.soldBy()
	}
	p.name, p.price, p.tax = name, price, tax
	return nil
}

// SetBulk sets the price of each for lines with that quantity or more.
func (s *Shop) SetBulk(sku SKU, from Qty, price Money) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.checkQty(from); err != nil {
		return err
	}
	p.bulk[from] = price
	return nil
}

// SetListPrice sets the price of a product in a list, which it makes if there
// is none with that name.
func (s *Shop) SetListPrice(name ListName, sku SKU, price Money) error {
	if _, err := s.product(sku); err != nil {
		return err
	}
	if s.lists[name] == nil {
		s.lists[name] = priceList{}
	}
	s.lists[name][sku] = price
	return nil
}

// AssignList makes a customer buy by a list from now on.
func (s *Shop) AssignList(customerName string, name ListName) error {
	c, err := s.customer(customerName)
	if err != nil {
		return err
	}
	list, err := find(s.lists, "list", name)
	if err != nil {
		return err
	}
	c.list = list
	return nil
}

// AssignNoList makes a customer buy by no list.
func (s *Shop) AssignNoList(customerName string) error {
	c, err := s.customer(customerName)
	if err != nil {
		return err
	}
	c.list = nil
	return nil
}
