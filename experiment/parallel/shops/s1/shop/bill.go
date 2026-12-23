package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// item is what a line of an order sells, and on what terms.
type item struct {
	sku     string
	qty     Quantity
	name    string
	price   Money
	tax     Percent
	measure Measure
}

// code does not change once made: the same one given again is another.
type code struct {
	name     string
	discount discount
	skus     []string // for all, if there are none
}

// discount is a percent, or an amount if that is 0.
type discount struct {
	percent Percent
	amount  Money
}

func (c *code) isFor(sku string) bool { return len(c.skus) == 0 || slices.Contains(c.skus, sku) }

// bill is what some items cost, with their discount and their taxes.
type bill struct {
	lines []billLine
	code  *code // nil if it has none
	taken Money // by the code
	net   Money
	taxes map[Percent]Money // of each rate that a line has, but for 0%
	total Money
}

type billLine struct {
	item
	cost  Money // before the discount and the tax
	total Money // after both
}

func newBill(items []item, c *code) bill {
	b := bill{code: c, taxes: map[Percent]Money{}}
	var left Money // of a code with an amount
	if c != nil {
		left = c.discount.amount
	}
	for _, it := range items {
		cost := costOf(it.qty, it.price)
		var taken Money
		if c != nil && c.isFor(it.sku) {
			if c.discount.percent > 0 {
				taken = c.discount.percent.of(cost)
			} else {
				taken = min(left, cost)
				left -= taken
			}
		}
		net := cost - taken
		tax := it.tax.of(net)
		if it.tax > 0 {
			b.taxes[it.tax] += tax
		}
		b.taken += taken
		b.net += net
		b.total += net + tax
		b.lines = append(b.lines, billLine{item: it, cost: cost, total: net + tax})
	}
	return b
}

func (b bill) String() string {
	var out strings.Builder
	for _, l := range b.lines {
		fmt.Fprintf(&out, "  %s x %s %s %v = %v\n", l.measure.write(l.qty), l.sku, l.name, l.price, l.cost)
	}
	if b.code != nil {
		fmt.Fprintf(&out, "code %s -%v\n", b.code.name, b.taken)
	}
	if b.code != nil || len(b.taxes) > 0 {
		fmt.Fprintf(&out, "net %v\n", b.net)
	}
	for _, rate := range slices.Sorted(maps.Keys(b.taxes)) {
		fmt.Fprintf(&out, "tax %d%% %v\n", rate, b.taxes[rate])
	}
	fmt.Fprintf(&out, "total %v\n", b.total)
	return out.String()
}

func (s *Shop) setCode(c *code) (string, error) {
	for _, sku := range c.skus {
		if _, err := s.product(sku); err != nil {
			return "", err
		}
	}
	s.codes[c.name] = c
	return "", nil
}
