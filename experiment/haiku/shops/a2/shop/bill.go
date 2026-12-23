package shop

import (
	"maps"
	"math/big"
	"slices"
)

// discount is what a code takes: a percent of each line it is for, or else an amount taken from those lines in order.
type discount struct {
	percent int      // 0 when it is an amount
	amount  int      // cents
	skus    []string // the products it is for; all of them when there are none
}

func (d discount) covers(sku string) bool {
	return len(d.skus) == 0 || slices.Contains(d.skus, sku)
}

// lineBill is what a line of an order costs: its gross, what the code takes from it, what is left, and its tax.
type lineBill struct {
	sku, name            string
	qty, unit, rate      int // rate is the tax percent
	gross, discount, net int // cents
	tax                  int // cents, of the net
}

// cost is what the line costs the customer: its net and its tax.
func (lb lineBill) cost() int { return lb.net + lb.tax }

// taxLine is the tax of one rate, in cents: the sum of the taxes of the lines with that rate.
type taxLine struct {
	rate, amount int
}

// bill is what an order costs, all in cents.
type bill struct {
	lines    []lineBill
	code     string // "" for none
	discount int    // what the code takes
	net      int
	taxes    []taxLine // from the lowest rate; none for 0%
	total    int       // the net and the taxes
}

// hasNet says whether show writes the net: when there is a code or a tax.
func (b bill) hasNet() bool {
	return b.code != "" || len(b.taxes) > 0
}

// timesHalfUp is a times b divided by c, rounded to the nearest whole number, a half up. a, b and c are not negative;
// the product is worked out in full, so that it does not overflow.
func timesHalfUp(a, b, c int) int {
	n := new(big.Int).Mul(big.NewInt(int64(a)), big.NewInt(int64(b)))
	n.Mul(n, big.NewInt(2))
	n.Add(n, big.NewInt(int64(c)))
	return int(n.Quo(n, big.NewInt(int64(2*c))).Int64())
}

// billOf works out what an order costs. Percents are rounded to the cent, a half cent up, line by line.
func (s *Shop) billOf(o *order) bill {
	ps, d := s.pricing(o)
	b := bill{code: o.code, lines: make([]lineBill, len(o.lines))}
	remaining := 0
	if d != nil {
		remaining = d.amount
	}
	for i, l := range o.lines {
		lb := lineBill{sku: l.sku, name: ps[i].name, qty: l.qty, unit: ps[i].unit, rate: ps[i].rate}
		lb.gross = timesHalfUp(l.qty, ps[i].unit, 1000)
		if d != nil && d.covers(l.sku) {
			if d.percent > 0 {
				lb.discount = timesHalfUp(lb.gross, d.percent, 100)
			} else {
				lb.discount = min(remaining, lb.gross)
				remaining -= lb.discount
			}
		}
		lb.net = lb.gross - lb.discount
		lb.tax = timesHalfUp(lb.net, lb.rate, 100)
		b.discount += lb.discount
		b.net += lb.net
		b.lines[i] = lb
	}
	taxes := map[int]int{} // the tax of each rate: the sum of the taxes of its lines
	for _, lb := range b.lines {
		if lb.rate == 0 {
			continue
		}
		taxes[lb.rate] += lb.tax
	}
	tax := 0
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		b.taxes = append(b.taxes, taxLine{rate: rate, amount: taxes[rate]})
		tax += taxes[rate]
	}
	b.total = b.net + tax
	return b
}
