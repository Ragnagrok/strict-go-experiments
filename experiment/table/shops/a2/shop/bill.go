package shop

import (
	"maps"
	"math/bits"
	"slices"
)

// percent is a whole number, from 0 to 100.
type percent int

// of is this percent of an amount that is not negative, rounded to the cent, a half up.
func (p percent) of(c cents) cents { return c.share(int(p), 100) }

// share is c * part / whole, rounded to the cent, a half up, with nothing negative. The product has 128 bits, so that the largest
// amounts and quantities do not overflow.
func (c cents) share(part, whole int) cents {
	w := uint64(whole)
	hi, lo := bits.Mul64(uint64(c), uint64(part))
	share, rest := bits.Div64(hi, lo, w)
	if rest >= w-rest {
		share++
	}
	return cents(share)
}

// discount is what a code gives.
type discount struct {
	percent percent  // of each line; if it is 0, the discount is the amount
	amount  cents    // for all the lines together
	skus    []string // the products that it is for: with none, all
}

func (d discount) isFor(sku string) bool { return len(d.skus) == 0 || slices.Contains(d.skus, sku) }

// apply sets what the discount takes from each line. The discount of no code, with nothing in it, takes nothing.
func (d discount) apply(lines []billLine) {
	left := d.amount
	for i := range lines {
		l := &lines[i]
		l.off = 0
		switch {
		case !d.isFor(l.sku):
		case d.percent > 0:
			l.off = d.percent.of(l.cost())
		default:
			l.off = min(left, l.cost())
			left -= l.off
		}
	}
}

// bill is what an order costs, and why.
type bill struct {
	lines    []billLine
	code     string   // "" if the order has none
	discount discount // of the code
}

// withLines is the bill for these lines, all of SKUs that it has: each has the price that it had, and the discount is counted again.
func (b bill) withLines(lines []line) bill {
	labels := map[string]label{}
	for _, l := range b.lines {
		labels[l.sku] = l.label
	}
	b.lines = nil
	for _, l := range lines {
		b.lines = append(b.lines, billLine{line: l, label: labels[l.sku]})
	}
	b.discount.apply(b.lines)
	return b
}

type billLine struct {
	line
	label label // with the price that is used, of the product or of its bulk
	off   cents // what the code takes
}

// cost is rounded to the cent, a half up.
func (l billLine) cost() cents { return l.label.price.share(int(l.qty), int(one)) }

func (l billLine) net() cents { return l.cost() - l.off }
func (l billLine) tax() cents { return l.label.tax.of(l.net()) }

// paidFor is what was paid for this much of the line, with the tax and the discount.
func (l billLine) paidFor(qty quantity) cents {
	return (l.net() + l.tax()).share(int(qty), int(l.qty))
}

func (b bill) off() cents {
	var sum cents
	for _, l := range b.lines {
		sum += l.off
	}
	return sum
}

func (b bill) net() cents {
	var sum cents
	for _, l := range b.lines {
		sum += l.net()
	}
	return sum
}

// tax is what is paid for all the lines of a rate: the sum of the tax of each, already rounded.
type tax struct {
	rate   percent
	amount cents
}

// taxes has one for each rate of the lines that is not 0%, from the lowest.
func (b bill) taxes() []tax {
	amounts := map[percent]cents{}
	for _, l := range b.lines {
		if l.label.tax > 0 {
			amounts[l.label.tax] += l.tax()
		}
	}
	var taxes []tax
	for _, rate := range slices.Sorted(maps.Keys(amounts)) {
		taxes = append(taxes, tax{rate: rate, amount: amounts[rate]})
	}
	return taxes
}

func (b bill) total() cents {
	sum := b.net()
	for _, t := range b.taxes() {
		sum += t.amount
	}
	return sum
}

// bill is that of today for a draft, and else the one that the order kept.
func (s *Shop) bill(o *order) bill {
	if o.state != draft {
		return o.kept
	}
	b := bill{code: o.code, discount: s.codes[o.code]} // a code never goes away
	for _, l := range o.lines {
		p := s.products[l.sku] // nor does a product
		label := p.label
		label.price = p.priceFor(l.qty)
		b.lines = append(b.lines, billLine{line: l, label: label})
	}
	b.discount.apply(b.lines)
	return b
}

// leaveDraft keeps in the order its bill of today.
func (s *Shop) leaveDraft(o *order, to state) {
	o.kept = s.bill(o)
	o.state = to
}
