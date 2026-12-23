package shop

import (
	"cmp"
	"maps"
	"slices"
)

// terms are the conditions under which an order is sold: with its lines, all
// that is needed for its bill.
type terms struct {
	offers map[SKU]offer // one for each line
	code   *code         // nil if it has none
}

// offer is how a product is sold in an order.
type offer struct {
	name  string
	price Money
	tax   Percent
}

// termsToday are the terms of a draft as the shop is now.
func (s *Shop) termsToday(o *order) terms {
	t := terms{offers: make(map[SKU]offer, len(o.lines)), code: s.codes[o.code]}
	for _, l := range o.lines {
		p := l.product
		t.offers[p.sku] = offer{name: p.name, price: p.priceFor(l.qty, o.customer.list), tax: p.tax}
	}
	return t
}

// Bill is what an order costs, and why.
type Bill struct {
	Lines    []BillLine
	Code     CodeName // empty if there is none
	Discount Money    // all that the code takes
	Net      Money
	Taxes    []Tax // one for each rate, from the lowest
	Total    Money
}

// BillLine is what a line of an order costs.
type BillLine struct {
	Goods
	Name  string
	Price Money // of each
	Cost  Money // before the discount and the tax
	Net   Money // after the discount
	Tax   Money
}

// paid is what the customer pays for the line.
func (l BillLine) paid() Money { return l.Net + l.Tax }

// Tax is what is sold at a rate, and the tax of it.
type Tax struct {
	Rate   Percent // may be 0%
	Net    Money
	Amount Money
}

// taxes are those of each rate.
type taxes map[Percent]Tax

func (t taxes) add(more Tax) {
	sum := t[more.Rate]
	t[more.Rate] = Tax{Rate: more.Rate, Net: sum.Net + more.Net, Amount: sum.Amount + more.Amount}
}

// byRate returns the taxes from the lowest rate.
func (t taxes) byRate() []Tax {
	return slices.SortedFunc(maps.Values(t), func(a, b Tax) int { return cmp.Compare(a.Rate, b.Rate) })
}

// bill is that of an order as it is sold: under its fixed terms or, if it is a
// draft, under those of today.
func (s *Shop) bill(o *order) Bill {
	if o.fixed == nil {
		return s.termsToday(o).bill(o.lines)
	}
	return o.fixed.bill(o.lines)
}

// bill counts what some lines cost, all of which have to be in the terms.
func (t terms) bill(lines []*line) Bill {
	var b Bill
	if t.code != nil {
		b.Code = t.code.name
	}
	rates := taxes{}
	for _, l := range lines {
		sku := l.product.sku
		offer := t.offers[sku]
		cost := l.qty.cost(offer.price)
		var discount Money
		if t.code != nil && t.code.isFor(sku) {
			discount = t.code.discount.from(cost, b.Discount)
		}
		net := cost - discount
		tax := offer.tax.of(net)

		b.Lines = append(b.Lines, BillLine{
			Goods: l.product.goods(l.qty), Name: offer.name,
			Price: offer.price, Cost: cost, Net: net, Tax: tax,
		})
		b.Discount += discount
		b.Net += net
		b.Total += net + tax
		rates.add(Tax{Rate: offer.tax, Net: net, Amount: tax})
	}
	b.Taxes = rates.byRate()
	return b
}
