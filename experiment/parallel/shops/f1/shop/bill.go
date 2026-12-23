package shop

import (
	"cmp"
	"math/bits"
	"slices"
)

// priced gives a Draft with the Name, the Price (that of bulk if the line reaches one) and the Tax of its lines, and its whole Code, as they
// are today in the shop. It stays a Draft. An order in any other state is given as it is.
func priced(s Shop, o Order) Order {
	if o.State != Draft {
		return o
	}
	o.Code = s.Codes[o.Code.Name] // Code{} for none: no code has the name ""
	o.Lines = slices.Clone(o.Lines)
	for i, l := range o.Lines {
		p := s.Products[l.SKU]
		l.Name, l.Price, l.Tax = p.Name, billPrice(p, l.Quantity), p.Tax
		o.Lines[i] = l
	}
	return o
}

// billPrice gives what each costs when there are q of them.
func billPrice(p Product, q Quantity) Money {
	price := p.Price
	for _, b := range p.Bulk {
		if b.From <= q {
			price = b.Price
		}
	}
	return price
}

// bill counts an order that is already priced, in any state, by the Quantity of its lines.
func bill(o Order) Bill {
	var b Bill
	left := o.Code.Amount
	rates := map[int]Money{}
	for _, l := range o.Lines {
		cost := Money(billPart(int64(l.Price), int64(l.Quantity), 1000))
		var discount Money
		switch {
		case !billHasDiscount(o.Code, l.SKU):
		case o.Code.Percent > 0:
			discount = billPercent(cost, o.Code.Percent)
		default:
			discount = min(left, cost)
			left -= discount
		}
		net := cost - discount
		tax := billPercent(net, l.Tax)
		b.Lines = append(b.Lines, LineBill{Cost: cost, Net: net, Tax: tax})
		b.Discount += discount
		b.Net += net
		b.Total += net + tax
		if l.Tax != 0 {
			rates[l.Tax] += tax
		}
	}
	for rate, amount := range rates {
		b.Taxes = append(b.Taxes, Tax{Rate: rate, Amount: amount})
	}
	slices.SortFunc(b.Taxes, func(x, y Tax) int { return cmp.Compare(x.Rate, y.Rate) })
	return b
}

func billHasDiscount(c Code, sku string) bool {
	return c.Name != "" && (len(c.SKUs) == 0 || slices.Contains(c.SKUs, sku))
}

func billPercent(m Money, percent int) Money { return Money(billPart(int64(m), int64(percent), 100)) }

// billPart gives a * b / c, rounded, a half up. None is negative and c is above 0; a * b may not fit in 64 bits.
func billPart(a, b, c int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	quotient, rest := bits.Div64(hi, lo, uint64(c))
	if rest >= uint64(c)-rest {
		quotient++
	}
	return int64(quotient)
}

// refundOf gives all that is given back for the line o.Lines[i] when `returned` of it, in all, has come back: that part of its net and
// its tax, rounded to the cent, a half up. It does not take away what was given back before.
func refundOf(o Order, i int, returned Quantity) Money {
	l := bill(o).Lines[i]
	return Money(billPart(int64(l.Net+l.Tax), int64(returned), int64(o.Lines[i].Quantity)))
}
