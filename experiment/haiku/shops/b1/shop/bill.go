package shop

import "slices"

// row is a line of an order as it costs: its quantity (thousandths) and unit price, whether it is sold by the kilo, its
// tax rate, what it comes to (gross), what the code takes from it, and so what is left (net).
type row struct {
	sku      string
	name     string
	kg       bool
	qty      int // thousandths
	price    int // cents, a unit
	rate     int // percent
	gross    int // cents: the quantity by the price, rounded to the cent
	discount int // cents, taken by the code
}

func (r row) net() int { return r.gross - r.discount }

// tax is what the line pays in tax: the percent of its net, rounded to the cent, a half up.
func (r row) tax() int { return percentOf(r.net(), r.rate) }

// tax is the tax of one rate, in cents.
type tax struct {
	rate   int
	amount int
}

// bill is what an order costs: its rows, its code and what the code takes, the net, the tax of each rate that a row
// has but 0%, from the lowest, and the total, which is the net and the taxes.
type bill struct {
	rows     []row
	hasCode  bool
	codeName string
	discount int // cents, all the code takes
	net      int // cents
	taxes    []tax
	total    int // cents
}

// billOf works out what an order costs: now while it is a draft, else as it was when it left the draft.
func (s *Shop) billOf(o *order) bill {
	b := bill{rows: o.rows(), hasCode: o.hasCode, codeName: o.codeName, discount: 0, net: 0, taxes: nil, total: 0}
	if o.hasCode {
		for i, taken := range s.codeOf(o).takes(b.rows) {
			b.rows[i].discount = taken
			b.discount += taken
		}
	}
	var rates []int
	for _, r := range b.rows {
		b.net += r.net()
		if r.rate != 0 && !slices.Contains(rates, r.rate) {
			rates = append(rates, r.rate)
		}
	}
	slices.Sort(rates)
	b.total = b.net
	for _, rate := range rates {
		amount := 0
		for _, r := range b.rows {
			if r.rate == rate {
				amount += r.tax()
			}
		}
		t := tax{rate: rate, amount: amount}
		b.taxes = append(b.taxes, t)
		b.total += t.amount
	}
	return b
}

// rows are the lines of the order as they cost now, or as they cost when it left the draft. Discounts are not in them.
func (o *order) rows() []row {
	rs := make([]row, 0, len(o.lines))
	for _, l := range o.lines {
		name, price, rate := o.view(l)
		rs = append(rs, row{sku: l.product.sku, name: name, kg: l.product.kg, qty: l.qty, price: price, rate: rate, gross: mulDivRound(price, l.qty, 1000), discount: 0})
	}
	return rs
}
