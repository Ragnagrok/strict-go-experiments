package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// bill is what an order costs, and all that is written of it.
type bill struct {
	lines []billLine
	code  string // noCode if it has none
	terms code   // those of the code when this was counted, to count it again
	taken money  // by the code
	net   money
	taxes []tax // one for each rate that a line has and is not 0%, from the lowest
}

type billLine struct {
	sku   string
	qty   measure
	label       // its price is the one used
	taken money // by the code
}

func (l billLine) cost() money { return l.price.times(l.qty, one) }

func (l billLine) net() money { return l.cost() - l.taken }

func (l billLine) taxAmount() money { return l.tax.of(l.net()) }

// totalOf is what that much of the line costs, with the tax and the discount.
func (l billLine) totalOf(qty measure) money { return (l.net() + l.taxAmount()).times(qty, l.qty) }

type tax struct {
	rate   percent
	amount money
}

// billOf is that of today only while the order is a draft.
func (s *Shop) billOf(o *order) bill {
	if o.state == draft {
		return s.billToday(o)
	}
	return o.fixed
}

func (s *Shop) billToday(o *order) bill {
	var lines []billLine
	for _, l := range o.lines {
		p := s.products[l.sku]
		used := p.label
		used.price = p.priceFor(l.qty)
		lines = append(lines, billLine{sku: l.sku, qty: l.qty, label: used, taken: 0})
	}
	return newBill(lines, o.code, s.codes[o.code])
}

// withOnly counts the bill again for those lines, which are some of its own, or fewer of them, each at the price it had.
func (b bill) withOnly(lines []line) bill {
	var kept []billLine
	for _, l := range lines {
		i := slices.IndexFunc(b.lines, func(had billLine) bool { return had.sku == l.sku })
		kept = append(kept, billLine{sku: l.sku, qty: l.qty, label: b.lines[i].label, taken: 0})
	}
	return newBill(kept, b.code, b.terms)
}

// newBill counts what those lines cost, and writes in them what the code takes. The terms are of no use if the name is
// noCode.
func newBill(lines []billLine, codeName string, terms code) bill {
	b := bill{lines: lines, code: codeName, terms: terms, taken: 0, net: 0, taxes: nil}
	if codeName != noCode {
		for i, taken := range terms.takeFrom(lines) {
			lines[i].taken = taken
		}
	}
	amounts := map[percent]money{} // by rate
	for _, l := range lines {
		b.taken += l.taken
		b.net += l.net()
		amounts[l.tax] += l.taxAmount()
	}
	for _, rate := range slices.Sorted(maps.Keys(amounts)) {
		if rate > 0 {
			b.taxes = append(b.taxes, tax{rate: rate, amount: amounts[rate]})
		}
	}
	return b
}

func (b bill) total() money {
	sum := b.net
	for _, t := range b.taxes {
		sum += t.amount
	}
	return sum
}

func (b bill) String() string {
	var w strings.Builder
	for _, l := range b.lines {
		fmt.Fprintf(&w, "  %s x %s %s %v = %v\n", l.unit.write(l.qty), l.sku, l.name, l.price, l.cost())
	}
	if b.code != noCode {
		fmt.Fprintf(&w, "code %s -%v\n", b.code, b.taken)
	}
	if b.code != noCode || len(b.taxes) > 0 {
		fmt.Fprintf(&w, "net %v\n", b.net)
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&w, "tax %v %v\n", t.rate, t.amount)
	}
	fmt.Fprintf(&w, "total %v\n", b.total())
	return w.String()
}
