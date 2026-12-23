package shop

import "slices"

// Discount is a Percent of each line, or an amount of Money for all of them.
type Discount interface {
	// on gives what it takes from a line of this cost, when it has taken that much from the lines before.
	on(cost, taken Money) Money
}

func (p Percent) on(cost, _ Money) Money   { return p.of(cost) }
func (m Money) on(cost, taken Money) Money { return min(cost, m-taken) }

// Offer is what a code gives, at some moment.
type Offer struct {
	Discount Discount
	SKUs     []string // those that it is for; with none, it is for all
}

// noOffer takes nothing.
func noOffer() Offer { return Offer{Discount: Money(0), SKUs: nil} }

func (o Offer) isFor(sku string) bool { return len(o.SKUs) == 0 || slices.Contains(o.SKUs, sku) }

// apply gives the charges with their discounts.
func (o Offer) apply(charges []charge) []charge {
	discounted, taken := slices.Clone(charges), Money(0)
	for i, c := range discounted {
		if o.isFor(c.sku) {
			discounted[i].discount = o.Discount.on(c.cost(), taken)
			taken += discounted[i].discount
		}
	}
	return discounted
}

// usedCode is the code of an order: a *code, or noCode.
type usedCode interface{ isUsedCode() }

type noCode struct{}

type code struct {
	name  string
	offer Offer // that of today
}

func (noCode) isUsedCode() {}
func (*code) isUsedCode()  {}
