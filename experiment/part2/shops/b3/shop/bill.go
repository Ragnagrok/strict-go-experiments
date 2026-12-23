package shop

import (
	"fmt"
	"maps"
	"math/bits"
	"slices"
)

// Money is in cents.
type Money int

func (m Money) String() string { return fmt.Sprintf("%d.%02d", int(m)/100, int(m)%100) }

// Percent is from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of an amount, with a half cent rounded up. It goes by
// whole units and cents so that a large amount does not overflow.
func (p Percent) of(m Money) Money {
	return m/100*Money(p) + (m%100*Money(p)+50)/100
}

// times is what a quantity costs at that price, with a half cent rounded up. It
// goes by parts, as Percent.of does.
func (m Money) times(q Quantity) Money {
	return m*Money(q/one) + (m*Money(q%one)+Money(one)/2)/Money(one)
}

// part is what some of them are of an amount that is for all, with a half cent
// rounded up. some is not more than all, which is above 0. The product of what
// is left over and some may need more than 64 bits.
func (m Money) part(some, all Quantity) Money {
	each, rest := m/Money(all), m%Money(all)
	high, low := bits.Mul64(uint64(rest), uint64(some))
	low, carry := bits.Add64(low, uint64(all)/2, 0)
	rounded, _ := bits.Div64(high+carry, low, uint64(all))
	return each*Money(some) + Money(rounded)
}

// Discount is what a code takes: a Percent of each line, or an amount of Money
// from all of them.
type Discount interface{ isDiscount() }

func (Percent) isDiscount() {}
func (Money) isDiscount()   {}

type code struct {
	name     string
	discount Discount
	skus     []string // none if it is for all the products
}

func (c code) isFor(sku string) bool {
	return len(c.skus) == 0 || slices.Contains(c.skus, sku)
}

// orderCode is the *code that an order has, or noCode.
type orderCode interface{ isOrderCode() }

type noCode struct{}

func (noCode) isOrderCode() {}
func (*code) isOrderCode()  {}

// bill is what an order costs and why. It shares nothing with the products nor
// with the codes: one that is kept does not change when they do.
type bill struct {
	lines []billLine
	coded bool
	code  code  // if it is coded, as it was then
	taxes []tax // one for each rate that is not 0%, from the lowest
}

type billLine struct {
	sku   string
	sold  Measure
	qty   Quantity
	name  string
	price Money // the one used, of the product or of bulk
	tax   Percent
	taken Money // by the code
}

type tax struct {
	rate   Percent
	amount Money
}

func (l billLine) cost() Money { return l.price.times(l.qty) }
func (l billLine) net() Money  { return l.cost() - l.taken }

// total is with the tax, which is rounded in each line.
func (l billLine) total() Money { return l.net() + l.taxed() }
func (l billLine) taxed() Money { return l.tax.of(l.net()) }

func emptyBill() bill {
	return bill{lines: nil, coded: false, code: code{name: "", discount: Money(0), skus: nil}, taxes: nil}
}

// billOf has the names, prices, taxes and code of today.
func billOf(lines []*line, used orderCode) bill {
	b := emptyBill()
	for _, l := range lines {
		offer := l.product.offer
		b.lines = append(b.lines, billLine{sku: l.product.sku, sold: l.product.sold, qty: l.qty, name: offer.Name,
			price: l.product.priceFor(l.qty), tax: offer.Tax, taken: 0})
	}
	switch c := used.(type) {
	case noCode:
	case *code:
		b.coded, b.code = true, *c
	}
	b.count()
	return b
}

// cutTo is the bill for other quantities, by SKU, at the same prices: the code
// and the taxes are counted again. A line of which there are none goes away.
func (b bill) cutTo(quantities map[string]Quantity) bill {
	cut := bill{lines: nil, coded: b.coded, code: b.code, taxes: nil}
	for _, l := range b.lines {
		l.qty, l.taken = quantities[l.sku], 0
		if l.qty > 0 {
			cut.lines = append(cut.lines, l)
		}
	}
	cut.count()
	return cut
}

// count sets what the code takes, and the taxes.
func (b *bill) count() {
	if b.coded {
		b.applyCode()
	}
	b.taxes = taxesOf(b.lines)
}

// applyCode sets what the code takes from each line.
func (b *bill) applyCode() {
	c := b.code
	switch d := c.discount.(type) {
	case Percent:
		for i, l := range b.lines {
			if c.isFor(l.sku) {
				b.lines[i].taken = d.of(l.cost())
			}
		}
	case Money:
		left := d
		for i, l := range b.lines {
			if c.isFor(l.sku) {
				b.lines[i].taken = min(left, l.cost())
				left -= b.lines[i].taken
			}
		}
	}
}

func taxesOf(lines []billLine) []tax {
	amounts := map[Percent]Money{}
	for _, l := range lines {
		if l.tax > 0 {
			amounts[l.tax] += l.taxed()
		}
	}
	var taxes []tax
	for _, rate := range slices.Sorted(maps.Keys(amounts)) {
		taxes = append(taxes, tax{rate: rate, amount: amounts[rate]})
	}
	return taxes
}

func (b bill) taken() Money {
	sum := Money(0)
	for _, l := range b.lines {
		sum += l.taken
	}
	return sum
}

func (b bill) net() Money {
	sum := Money(0)
	for _, l := range b.lines {
		sum += l.net()
	}
	return sum
}

func (b bill) total() Money {
	sum := b.net()
	for _, t := range b.taxes {
		sum += t.amount
	}
	return sum
}
