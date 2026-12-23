package shop

import (
	"maps"
	"slices"
)

// bill is what the lines of an order add up to.
type bill struct {
	discount Money
	net      Money
	taxes    []tax // one for each rate that is not 0%, from the lowest
}

type tax struct {
	rate   Percent
	amount Money
}

func billOf(lines []line) bill {
	var b bill
	taxes := map[Percent]Money{}
	for _, l := range lines {
		b.discount += l.discount
		b.net += l.net()
		if l.tax > 0 {
			taxes[l.tax] += l.taxAmount()
		}
	}
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		b.taxes = append(b.taxes, tax{rate, taxes[rate]})
	}
	return b
}

func (b bill) total() Money {
	sum := b.net
	for _, t := range b.taxes {
		sum += t.amount
	}
	return sum
}
