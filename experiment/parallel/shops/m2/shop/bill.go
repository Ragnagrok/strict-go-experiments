package shop

import (
	"maps"
	"math/bits"
	"slices"
)

// bill is what the order costs now, and changes nothing. If it is a draft, with the products, the bulk prices and the code
// of today; if not, with the terms of its lines and the discount that freeze left in it, on the quantities that it has now.
func (s *Shop) bill(o *order) bill {
	d := o.discount
	if o.state == draft {
		d = s.codes[o.code] // the zero discount, which takes nothing, if it has no code
	}
	var b bill
	taxes := map[int]Money{}
	left := d.amount
	for _, l := range o.lines {
		t := l.terms
		if o.state == draft {
			t = s.billTerms(l)
		}
		cost := Money(mulDiv(int64(l.qty), int64(t.price), int64(one)))
		var taken Money
		if o.code != "" && d.billCovers(l.sku) {
			if d.percent > 0 {
				taken = billPercent(cost, d.percent)
			} else {
				taken = min(left, cost)
				left -= taken
			}
		}
		net := cost - taken
		tax := billPercent(net, t.tax)
		b.lines = append(b.lines, billLine{terms: t, cost: cost, net: net, tax: tax})
		b.taken += taken
		b.net += net
		b.total += net + tax
		if t.tax != 0 {
			taxes[t.tax] += tax
		}
	}
	for _, percent := range slices.Sorted(maps.Keys(taxes)) {
		b.taxes = append(b.taxes, rateTax{percent: percent, tax: taxes[percent]})
	}
	return b
}

// freeze leaves in a draft what it has today: the terms of each line and the discount of its code, if it has one. Whoever
// calls it changes the state after.
func (s *Shop) freeze(o *order) {
	for _, l := range o.lines {
		l.terms = s.billTerms(l)
	}
	o.discount = s.codes[o.code]
}

// billTerms is how a line is sold today.
func (s *Shop) billTerms(l *line) terms {
	p := s.products[l.sku]
	t := terms{name: p.name, price: p.price, tax: p.tax, kg: p.kg}
	var reached Qty
	for from, price := range p.bulk {
		if from <= l.qty && from > reached {
			reached, t.price = from, price
		}
	}
	return t
}

// billCovers says if the discount is for a product.
func (d discount) billCovers(sku string) bool {
	return len(d.skus) == 0 || slices.Contains(d.skus, sku)
}

func billPercent(m Money, percent int) Money {
	return Money(mulDiv(int64(m), int64(percent), 100))
}

// mulDiv is a * b / c, rounded, a half up. None is negative, and c is not 0. a * b may be over 64 bits, but not the result.
func mulDiv(a, b, c int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	q, r := bits.Div64(hi, lo, uint64(c))
	if r >= uint64(c)-r {
		q++
	}
	return int64(q)
}
