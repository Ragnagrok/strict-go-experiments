package shop

import (
	"cmp"
	"slices"
)

// fixTerms sets the Terms of each line and the Discount of the order to those of today. It is for a draft that is about to
// stop being one, and does not change its state.
func (s *Shop) fixTerms(o *Order) {
	for _, l := range o.Lines {
		l.Terms = s.termsToday(l)
	}
	o.Discount = s.discountToday(o)
}

// termsToday are the terms of the line if it is counted now.
func (s *Shop) termsToday(l *Line) Terms {
	p := s.Products[l.SKU]
	t := Terms{Name: p.Name, Price: p.Price, Tax: p.Tax}
	for _, b := range p.Bulk { // from the smallest: the last that the line reaches counts
		if l.Qty >= b.From {
			t.Price = b.Price
		}
	}
	return t
}

// discountToday is that of the code of the order now, which takes nothing if it has none.
func (s *Shop) discountToday(o *Order) Discount {
	if o.Code == "" {
		return Discount{}
	}
	return s.Codes[o.Code]
}

func (d Discount) isFor(sku string) bool { return len(d.SKUs) == 0 || slices.Contains(d.SKUs, sku) }

// bill counts an order, and does not change it: a draft with the terms and the discount of today, and any other with those that
// it has. It counts the Qty of the lines, whatever was sent or returned. With no lines, all is 0.
func (s *Shop) bill(o *Order) Bill {
	discount := o.Discount
	if o.State == Draft {
		discount = s.discountToday(o)
	}
	left := discount.Amount // what is not used yet of an amount
	var b Bill
	for _, l := range o.Lines {
		terms := l.Terms
		if o.State == Draft {
			terms = s.termsToday(l)
		}
		cost := share(terms.Price, int64(l.Qty), 1000)
		var taken Cents
		if discount.isFor(l.SKU) {
			if discount.Percent != 0 {
				taken = share(cost, int64(discount.Percent), 100)
			} else {
				taken = min(left, cost)
				left -= taken
			}
		}
		net := cost - taken
		tax := share(net, int64(terms.Tax), 100)
		b.Lines = append(b.Lines, BillLine{Terms: terms, Cost: cost, Net: net, Tax: tax})
		b.Discount += taken
		b.Net += net
		b.Total += net + tax
		b.addTax(terms.Tax, tax)
	}
	return b
}

// addTax adds to the sum of the rate, and keeps the rates in order. A rate of 0 has no sum.
func (b *Bill) addTax(rate int, tax Cents) {
	if rate == 0 {
		return
	}
	i, found := slices.BinarySearchFunc(b.Taxes, rate, func(t TaxSum, rate int) int { return cmp.Compare(t.Rate, rate) })
	if !found {
		b.Taxes = slices.Insert(b.Taxes, i, TaxSum{Rate: rate})
	}
	b.Taxes[i].Sum += tax
}
