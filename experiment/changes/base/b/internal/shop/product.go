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

// Text writes how many there are of what is sold so: `3`, `2.5 kg`.
func (m Measure) Text(q amount.Quantity) string {
	switch m {
	case ByUnit:
		return q.String()
	case ByKilo:
		return q.String() + " kg"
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

// Cost is what the shop pays for each of a product, if it is known.
type Cost struct {
	Known bool
	Each  amount.Money
}

// product is one of the catalog, with what the shop knows of it.
type product struct {
	Product
	bulk    map[amount.Quantity]amount.Money // the prices for many, each by the quantity from which it counts
	cost    Cost
	minimum amount.Quantity // the least that the shop wants to have, 0 if it does not say
}

func newProduct(p Product) *product {
	return &product{
		Product: p,
		bulk:    map[amount.Quantity]amount.Money{},
		cost:    Cost{Known: false, Each: 0},
		minimum: 0,
	}
}

// accepts gives an error if the product is not sold in quantities like this one.
func (p *product) accepts(q amount.Quantity) error {
	if p.Measure == ByUnit && !q.Whole() {
		return errSoldBy(p.SKU, p.Measure)
	}
	return nil
}

// bulkPrice is what each costs in a line of this many, if they reach a price for many.
func (p *product) bulkPrice(q amount.Quantity) (amount.Money, bool) {
	price, reached := amount.Money(0), amount.Quantity(0)
	for from, bulkPrice := range p.bulk {
		if reached < from && from <= q {
			price, reached = bulkPrice, from
		}
	}
	return price, reached > 0
}
