package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Percent is a whole number of them: a tax, or a discount.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of m, which is not negative, with a half cent rounded up.
func (p Percent) of(m Money) Money { return m.times(int(p), 100) }

func percent(s string) (Percent, bool) {
	n, ok := number(strings.TrimSuffix(s, "%"))
	return Percent(n), ok
}

// discount is a percent of each line, or an amount for all of them if the percent is 0.
type discount struct {
	percent Percent
	amount  Money
}

func parseDiscount(s string) (d discount, ok bool) {
	if strings.HasSuffix(s, "%") {
		d.percent, ok = percent(s)
	} else {
		d.amount, ok = price(s)
	}
	return d, ok
}

// from is what it takes from a line of this cost, when it has already taken something from those before.
func (d discount) from(cost, taken Money) Money {
	if d.percent > 0 {
		return d.percent.of(cost)
	}
	return min(cost, d.amount-taken)
}

// discountCode is shared by the drafts that use it, which change with it. Another order has a copy of its own.
type discountCode struct {
	name SKU
	discount
	skus []SKU // none if it is for all
}

func (c *discountCode) covers(sku SKU) bool { return len(c.skus) == 0 || slices.Contains(c.skus, sku) }

// bill is what an order costs, and why.
type bill struct {
	charged map[*line]Money // for each line, with its discount and its tax
	taken   Money           // by the code
	net     Money
	taxes   []tax // of each rate that a line has and is not 0%, from the lowest
	total   Money // the net and the taxes, which is all that is charged
}

type tax struct {
	rate   Percent
	amount Money
}

func (o *order) bill() bill {
	b := bill{charged: map[*line]Money{}}
	taxes := map[Percent]Money{} // each is the sum of those of its lines, already rounded
	for _, l := range o.lines {
		net := l.cost()
		if o.code != nil && o.code.covers(l.product.sku) {
			off := o.code.from(net, b.taken)
			b.taken += off
			net -= off
		}
		b.net += net
		charged := net
		if rate := l.terms().tax; rate > 0 {
			amount := rate.of(net)
			taxes[rate] += amount
			charged += amount
		}
		b.charged[l] = charged
		b.total += charged
	}
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		b.taxes = append(b.taxes, tax{rate, taxes[rate]})
	}
	return b
}
