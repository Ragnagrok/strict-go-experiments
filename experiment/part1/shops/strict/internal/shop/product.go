package shop

import (
	"fmt"

	"shop/internal/amount"
)

// SKU is the code of a product.
type SKU string

// Measure is how a product is sold.
type Measure int

// The measures there are.
const (
	ByUnit Measure = iota
	ByKilo
)

// String is the measure as the errors say it.
func (m Measure) String() string {
	switch m {
	case ByUnit:
		return "unit"
	case ByKilo:
		return "kilo"
	default:
		panic(fmt.Sprintf("measure %d", int(m)))
	}
}

// Product is what the shop sells, as `product` gives it. The price is without the tax.
type Product struct {
	SKU     SKU
	Name    string
	Price   amount.Money
	Tax     amount.Percent
	Measure Measure
}

// product is one of the catalog, with its prices for many, each by the quantity from which it counts.
type product struct {
	Product
	bulk map[amount.Quantity]amount.Money
}

// accepts gives an error if the product is not sold in quantities like this one.
func (p *product) accepts(q amount.Quantity) error {
	if p.Measure == ByUnit && !q.Whole() {
		return errSoldBy(p.SKU, p.Measure)
	}
	return nil
}

// priceFor is what each costs in a line of this many.
func (p *product) priceFor(q amount.Quantity) amount.Money {
	price, reached := p.Price, amount.Quantity(0)
	for from, bulkPrice := range p.bulk {
		if reached < from && from <= q {
			price, reached = bulkPrice, from
		}
	}
	return price
}

// item is a line of this many, at the prices of today.
func (p *product) item(q amount.Quantity) Item {
	return Item{
		SKU:      p.SKU,
		Name:     p.Name,
		Measure:  p.Measure,
		Price:    p.priceFor(q),
		Tax:      p.Tax,
		Quantity: q,
	}
}
