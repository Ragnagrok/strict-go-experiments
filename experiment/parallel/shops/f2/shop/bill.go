package shop

import (
	"cmp"
	"math/bits"
	"slices"
)

// today is a draft with the terms that products, bulk prices and codes have now. An order that is not a draft is given as it is.
// To fix the terms of a draft is to keep what this gives, with another State.
func (s Shop) today(o Order) Order {
	if o.State != Draft {
		return o
	}
	lines := make([]Line, len(o.Lines))
	for i, l := range o.Lines {
		p := s.Products[l.SKU]
		l.Name, l.Price, l.Tax, l.Kilo = p.Name, billPrice(p, l.Qty), p.Tax, p.Kilo
		lines[i] = l
	}
	o.Lines = lines
	if o.Code.Name != "" {
		o.Code = s.Codes[o.Code.Name]
	}
	return o
}

// billPrice is that of the largest From of Bulk that q reaches or, if it reaches none, that of the product.
func billPrice(p Product, q Qty) Money {
	price := p.Price
	for _, b := range p.Bulk {
		if b.From <= q {
			price = b.Price
		}
	}
	return price
}

// bill counts what the order costs from its terms, for the quantities its lines have now. A draft has to come from Shop.today.
// Returns do not change it.
func (o Order) bill() Bill {
	b := Bill{Lines: make([]LineBill, len(o.Lines))}
	left := o.Code.Amount // of a code with an amount
	rates := map[int]Money{}
	for i, l := range o.Lines {
		cost := Money(billShare(int64(l.Qty), int64(l.Price), int64(one)))
		var discount Money
		if billCodeIsFor(o.Code, l.SKU) {
			if o.Code.Percent > 0 {
				discount = billPercent(cost, o.Code.Percent)
			} else {
				discount = min(left, cost)
				left -= discount
			}
		}
		net := cost - discount
		tax := billPercent(net, l.Tax)
		b.Lines[i] = LineBill{Cost: cost, Discount: discount, Net: net, Tax: tax}
		b.Discount += discount
		b.Net += net
		b.Total += net + tax
		if l.Tax != 0 {
			rates[l.Tax] += tax
		}
	}
	for rate, tax := range rates {
		b.Taxes = append(b.Taxes, RateTax{Rate: rate, Tax: tax})
	}
	slices.SortFunc(b.Taxes, func(x, y RateTax) int { return cmp.Compare(x.Rate, y.Rate) })
	return b
}

func billCodeIsFor(c Code, sku string) bool {
	return c.Name != "" && (len(c.SKUs) == 0 || slices.Contains(c.SKUs, sku))
}

func billPercent(m Money, percent int) Money {
	return Money(billShare(int64(m), int64(percent), 100))
}

// billShare is a * b / d, a half up, also when a * b does not fit in 64 bits. None is negative, and d is not 0.
func billShare(a, b, d int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	q, r := bits.Div64(hi, lo, uint64(d))
	if r >= uint64(d)-r {
		q++
	}
	return int64(q)
}

// refund is all that has to have been given back for the line at that index when returned of it, in all, has come back: what was paid
// for the line * returned / its Qty, rounded to the cent, a half up. It does not look at Returned nor Refunded.
// The product before the division may not fit in 64 bits.
func (o Order) refund(line int, returned Qty) Money {
	paid := o.bill().Lines[line]
	return Money(billShare(int64(paid.Net+paid.Tax), int64(returned), int64(o.Lines[line].Qty)))
}
