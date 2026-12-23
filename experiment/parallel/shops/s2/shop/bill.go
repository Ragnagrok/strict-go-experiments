package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// code is a discount: a percent, or an amount if the percent is 0.
type code struct {
	name    string
	percent Percent
	amount  Money
	skus    []string // those it is for, or none if it is for all
}

func (c *code) isFor(sku string) bool { return len(c.skus) == 0 || slices.Contains(c.skus, sku) }

func (c setCode) do(s *Shop) (string, error) {
	for _, sku := range c.code.skus {
		if _, err := s.product(sku); err != nil {
			return "", err
		}
	}
	if old, ok := s.codes[c.code.name]; ok {
		*old = c.code // so that the drafts that use it have the new one
	} else {
		s.codes[c.code.name] = &c.code
	}
	return "", nil
}

// bill is what an order costs, always counted from its lines.
type bill struct {
	lines    []charge // one for each line of the order
	discount Money
	net      Money
	taxes    map[Percent]Money // of the rates that are not 0%
	total    Money
}

type charge struct {
	terms          terms
	cost, net, tax Money
}

func (c charge) paid() Money { return c.net + c.tax }

func (o *order) bill() bill {
	b := bill{lines: nil, discount: 0, net: 0, taxes: map[Percent]Money{}, total: 0}
	for _, l := range o.lines {
		t := o.termsOf(l)
		cost := Money(mulDiv(int64(l.qty), int64(t.price), int64(one)))
		var off Money
		switch {
		case o.code == nil || !o.code.isFor(l.product.sku):
		case o.code.percent > 0:
			off = o.code.percent.of(cost)
		default:
			off = min(cost, o.code.amount-b.discount)
		}
		c := charge{terms: t, cost: cost, net: cost - off, tax: t.tax.of(cost - off)}
		b.lines = append(b.lines, c)
		b.discount += off
		b.net += c.net
		b.total += c.paid()
		if t.tax > 0 {
			b.taxes[t.tax] += c.tax
		}
	}
	return b
}

func (o *order) writeBill() string {
	var out strings.Builder
	b := o.bill()
	for i, l := range o.lines {
		c := b.lines[i]
		fmt.Fprintf(&out, "  %s x %s %s %s = %s\n", l.product.write(l.qty), l.product.sku, c.terms.name, c.terms.price, c.cost)
	}
	if o.code != nil {
		fmt.Fprintf(&out, "code %s -%s\n", o.code.name, b.discount)
	}
	if o.code != nil || len(b.taxes) > 0 {
		fmt.Fprintf(&out, "net %s\n", b.net)
	}
	for _, rate := range slices.Sorted(maps.Keys(b.taxes)) {
		fmt.Fprintf(&out, "tax %s %s\n", rate, b.taxes[rate])
	}
	fmt.Fprintf(&out, "total %s\n", b.total)
	return out.String()
}
