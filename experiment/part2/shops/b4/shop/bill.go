package shop

import (
	"fmt"
	"maps"
	"slices"
)

// charge is what a line of an order costs.
type charge struct {
	sku      string
	name     string
	quantity Quantity
	measure  Measure
	price    Money // of a unit or a kilo
	discount Money // of all of it
	tax      Percent
}

func (c charge) cost() Money { return c.price.times(c.quantity) }
func (c charge) net() Money  { return c.cost() - c.discount }

// taxed is the tax on all of it.
func (c charge) taxed() Money { return c.tax.of(c.net()) }

// total is what is paid for all of it, with the discount and the tax.
func (c charge) total() Money { return c.net() + c.taxed() }

// bill is what an order costs at some moment. It keeps nothing that a later command could change.
type bill struct {
	charges []charge // one for each line of the order, in their order, with their discounts
	code    string   // empty if there is none
	offer   Offer    // that of the code
}

func newBill(charges []charge, code string, offer Offer) bill {
	return bill{charges: offer.apply(charges), code: code, offer: offer}
}

// only is the bill for no more than these quantities, by SKU: the prices and the offer stay, and the rest is counted again.
func (b bill) only(quantities map[string]Quantity) bill {
	var charges []charge
	for _, c := range b.charges {
		if n := quantities[c.sku]; n > 0 {
			c.quantity = n
			charges = append(charges, c)
		}
	}
	return newBill(charges, b.code, b.offer)
}

type tax struct {
	rate   Percent
	amount Money
}

func (b bill) discount() Money {
	sum := Money(0)
	for _, c := range b.charges {
		sum += c.discount
	}
	return sum
}

func (b bill) net() Money {
	sum := Money(0)
	for _, c := range b.charges {
		sum += c.net()
	}
	return sum
}

// taxes has one for each rate above 0%, from the lowest.
func (b bill) taxes() []tax {
	amounts := map[Percent]Money{}
	for _, c := range b.charges {
		if c.tax > 0 {
			amounts[c.tax] += c.taxed()
		}
	}
	var taxes []tax
	for _, rate := range slices.Sorted(maps.Keys(amounts)) {
		taxes = append(taxes, tax{rate: rate, amount: amounts[rate]})
	}
	return taxes
}

func (b bill) total() Money {
	sum := Money(0)
	for _, c := range b.charges {
		sum += c.total()
	}
	return sum
}

func (b bill) lines() []string {
	var lines []string
	for _, c := range b.charges {
		lines = append(lines, fmt.Sprintf("  %s x %s %s %v = %v", c.measure.write(c.quantity), c.sku, c.name, c.price, c.cost()))
	}
	taxes := b.taxes()
	if b.code != "" {
		lines = append(lines, fmt.Sprintf("code %s -%v", b.code, b.discount()))
	}
	if b.code != "" || len(taxes) > 0 {
		lines = append(lines, fmt.Sprintf("net %v", b.net()))
	}
	for _, t := range taxes {
		lines = append(lines, fmt.Sprintf("tax %v %v", t.rate, t.amount))
	}
	return append(lines, fmt.Sprintf("total %v", b.total()))
}
