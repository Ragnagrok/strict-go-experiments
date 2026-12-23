package shop

import (
	"maps"
	"slices"
)

// discount is what a code gives: a percent of each line that it is for or, if that is 0, an amount for all of them together.
type discount struct {
	percent percent
	amount  money
	skus    []string // the products that it is for; with none, it is for all
}

func (d discount) isFor(sku string) bool { return len(d.skus) == 0 || slices.Contains(d.skus, sku) }

// bill is what an order comes to, with each amount that show writes.
type bill struct {
	lines []billLine
	off   money // what the code takes from all the lines
	net   money
	taxes []tax // from the lowest rate, without that of 0%
	total money
}

type billLine struct {
	sku  string
	qty  quantity
	item item // with the price that is used for this quantity
	cost money
	net  money // what the code leaves of the cost
	tax  money // of the net
}

// refund is what is given back, in all, when that much of the line has come back: their part of what was paid for it.
func (l billLine) refund(returned quantity) money { return (l.net + l.tax).share(returned, l.qty) }

type tax struct {
	rate   percent
	amount money
}

// bill is of today while the order is a draft, and then of when it stopped being one: itemOf and discountOf see to that.
func (s *Shop) bill(o *order) bill {
	b := bill{lines: nil, off: 0, net: 0, taxes: nil, total: 0}
	d := s.discountOf(o)
	left := d.amount
	taxes := map[percent]money{} // by rate
	for _, l := range o.lines {
		it := s.itemOf(o, l)
		cost := it.price.times(l.qty)
		var off money
		if d.isFor(l.sku) {
			if d.percent > 0 {
				off = d.percent.of(cost)
			} else {
				off = min(left, cost)
				left -= off
			}
		}
		net := cost - off
		bl := billLine{sku: l.sku, qty: l.qty, item: it, cost: cost, net: net, tax: it.tax.of(net)}
		b.lines = append(b.lines, bl)
		b.off += off
		b.net += net
		taxes[it.tax] += bl.tax
	}
	b.total = b.net
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		if rate > 0 {
			t := tax{rate: rate, amount: taxes[rate]}
			b.taxes = append(b.taxes, t)
			b.total += t.amount
		}
	}
	return b
}
