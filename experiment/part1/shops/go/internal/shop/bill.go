package shop

import (
	"maps"
	"slices"
)

// Discount is what a code takes from the lines that it is for: a [Percent] of
// each, or an amount of [Money] from all of them.
type Discount interface {
	// from is what it takes from a line with that cost, when it has already
	// taken something from those before.
	from(cost, taken Money) Money
}

func (p Percent) from(cost, _ Money) Money   { return p.of(cost) }
func (m Money) from(cost, taken Money) Money { return min(cost, m-taken) }

// code never changes: giving a code again makes another one.
type code struct {
	name     CodeName
	discount Discount
	only     []SKU // the products it is for; with none, it is for all
}

func (c *code) isFor(sku SKU) bool {
	return len(c.only) == 0 || slices.Contains(c.only, sku)
}

// SetCode makes a code for a discount on some products or, with none, on all.
// It takes the place of the one with the same name.
func (s *Shop) SetCode(name CodeName, d Discount, only []SKU) error {
	for _, sku := range only {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	s.codes[name] = &code{name: name, discount: d, only: slices.Clone(only)}
	return nil
}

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
		t.offers[p.sku] = offer{name: p.name, price: p.priceFor(l.qty), tax: p.tax}
	}
	return t
}

// Bill is what an order costs, and why.
type Bill struct {
	Lines    []BillLine
	Code     CodeName // empty if there is none
	Discount Money    // all that the code takes
	Net      Money
	Taxes    []Tax // from the lowest rate, without that of 0%
	Total    Money
}

// BillLine is what a line of an order costs.
type BillLine struct {
	SKU   SKU
	Unit  Unit
	Name  string
	Qty   Qty
	Price Money // of each
	Cost  Money // before the discount and the tax
	Net   Money // after the discount
	Tax   Money
}

// paid is what the customer pays for the line.
func (l BillLine) paid() Money { return l.Net + l.Tax }

// Tax is what an order pays of a rate.
type Tax struct {
	Rate   Percent
	Amount Money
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
	taxes := map[Percent]Money{}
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
			SKU: sku, Unit: l.product.unit, Name: offer.name, Qty: l.qty,
			Price: offer.price, Cost: cost, Net: net, Tax: tax,
		})
		b.Discount += discount
		b.Net += net
		b.Total += net + tax
		if offer.tax > 0 {
			taxes[offer.tax] += tax
		}
	}
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		b.Taxes = append(b.Taxes, Tax{rate, taxes[rate]})
	}
	return b
}
