package shop

import "slices"

// roundPercent is pct percent of m, to the cent, and a half cent up.
func roundPercent(m Money, pct int) Money { return (2*m*Money(pct) + 100) / 200 }

// discount is a code's discount: a percent when pct is more than 0, else amount. It is for the products
// in skus, or for every product when skus is empty.
type discount struct {
	pct    int
	amount Money
	skus   []string
}

func (d *discount) appliesTo(sku string) bool {
	return len(d.skus) == 0 || slices.Contains(d.skus, sku)
}

// take says what the discount takes from each line, in the order of the lines. A percent takes it from each
// line it is for; an amount takes from those lines in order, all that each costs until it is used up.
func (d *discount) take(lines []shown) []Money {
	off := make([]Money, len(lines))
	left := d.amount
	for i, l := range lines {
		if !d.appliesTo(l.sku) {
			continue
		}
		cost := l.cost()
		if d.pct > 0 {
			off[i] = roundPercent(cost, d.pct)
		} else {
			off[i] = min(left, cost)
			left -= off[i]
		}
	}
	return off
}

// cost is what a line costs before any discount: its quantity by its unit price.
func (l shown) cost() Money { return lineCost(l.price, l.qty) }

// defineCode gives a code its discount. The same code again is the new one. Error: the first SKU there is not.
func (s *Shop) defineCode(name string, pct int, amount Money, skus []string) error {
	for _, sku := range skus {
		if _, err := s.findProduct(sku); err != nil {
			return err
		}
	}
	s.codes[name] = &discount{pct: pct, amount: amount, skus: skus}
	return nil
}

// codeOf is the discount of a code, or nil for none.
func (s *Shop) codeOf(name string) *discount {
	if name == "" {
		return nil
	}
	return s.codes[name]
}

// discountOf is the discount of an order: today's while it is a draft, and that of when it left the draft after that.
func (s *Shop) discountOf(o *order) *discount {
	if o.state == Draft {
		return s.codeOf(o.code)
	}
	return o.frozenCode
}

// tax is the tax of one rate on the lines of an order.
type tax struct {
	rate   int
	amount Money
}

// bill is what an order comes to: its lines, what its code takes from each of them, what each line comes to with
// its tax, the net of them, the taxes of their rates from the lowest, and the total.
type bill struct {
	lines     []shown
	code      string
	off       []Money
	lineTotal []Money
	discount  Money
	net       Money
	taxes     []tax
	total     Money
}

// billOf works out the bill of an order. The tax of each line is its rate's percent of its net, rounded to the
// cent on its own; the tax of a rate is the sum of those of its lines, and a rate that a line has gets a tax even
// when that is 0.
func (s *Shop) billOf(o *order) bill {
	lines := s.views(o)
	b := bill{lines: lines, code: o.code, off: make([]Money, len(lines)), lineTotal: make([]Money, len(lines))}
	if d := s.discountOf(o); d != nil {
		b.off = d.take(lines)
	}
	taxOf := map[int]Money{}
	for i, l := range lines {
		net := l.cost() - b.off[i]
		lineTax := roundPercent(net, l.tax)
		b.lineTotal[i] = net + lineTax
		b.discount += b.off[i]
		b.net += net
		taxOf[l.tax] += lineTax
	}
	var rates []int
	for _, l := range lines {
		if l.tax > 0 && !slices.Contains(rates, l.tax) {
			rates = append(rates, l.tax)
		}
	}
	slices.Sort(rates)
	b.total = b.net
	for _, r := range rates {
		t := tax{rate: r, amount: taxOf[r]}
		b.taxes = append(b.taxes, t)
		b.total += t.amount
	}
	return b
}
