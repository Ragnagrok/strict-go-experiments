package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// label is what the product command says of a product.
type label struct {
	name  string
	price Money
	tax   Percent
}

// Discount is what a code takes from the lines that it is for.
type Discount interface {
	// take is what it takes from a line that costs this, when it has already taken that from the lines before.
	take(cost, taken Money) Money
}

// AmountOff takes all that each line costs, until it is used up.
type AmountOff Money

func (a AmountOff) take(cost, taken Money) Money { return min(cost, Money(a)-taken) }

// PercentOff takes that percent of each line.
type PercentOff Percent

func (p PercentOff) take(cost, _ Money) Money { return Percent(p).of(cost) }

// offer is what a code gives.
type offer struct {
	discount Discount
	skus     []SKU // the products that it is for; with none, it is for all
}

// noOffer is that of an order without a code.
var noOffer = offer{discount: nil, skus: nil}

func (o offer) isFor(sku SKU) bool { return len(o.skus) == 0 || slices.Contains(o.skus, sku) }

// bill is what an order costs, line by line, with the names, the prices and the discount of a moment.
type bill struct {
	lines []billLine // in the order of those of the order
	code  Code       // or noCode
	offer offer      // of the code, if there is one
}

// newBill counts what the code takes from the lines.
func newBill(lines []billLine, code Code, o offer) bill {
	b := bill{lines: lines, code: code, offer: o}
	if code == noCode {
		return b
	}
	var taken Money
	for i := range b.lines {
		if l := &b.lines[i]; o.isFor(l.sku) {
			l.taken = o.discount.take(l.cost(), taken)
			taken += l.taken
		}
	}
	return b
}

// with is the bill for these quantities, without the lines that have none. The prices and the offer are the same, and what
// the code takes is counted again.
func (b bill) with(qty map[SKU]Qty) bill {
	var lines []billLine
	for _, l := range b.lines {
		if n := qty[l.sku]; n > 0 {
			l.qty, l.taken = n, 0
			lines = append(lines, l)
		}
	}
	return newBill(lines, b.code, b.offer)
}

type billLine struct {
	line
	label       // its price is the one used, which may be that of a bulk
	taken Money // by the code
}

func (l billLine) cost() Money { return l.price.times(l.qty) }

func (l billLine) net() Money { return l.cost() - l.taken }

func (l billLine) taxed() Money { return l.tax.of(l.net()) }

// total is what is paid for the line, with its tax and its discount.
func (l billLine) total() Money { return l.net() + l.taxed() }

func (b bill) taken() Money { return b.sum(func(l billLine) Money { return l.taken }) }

func (b bill) net() Money { return b.sum(billLine.net) }

func (b bill) total() Money { return b.sum(billLine.total) }

func (b bill) sum(part func(billLine) Money) Money {
	var sum Money
	for _, l := range b.lines {
		sum += part(l)
	}
	return sum
}

type tax struct {
	rate   Percent
	amount Money
}

// taxes has one for each rate of the lines that is not 0%, from the lowest, with the sum of those of its lines.
func (b bill) taxes() []tax {
	amounts := map[Percent]Money{}
	for _, l := range b.lines {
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

// String is what show writes of what an order costs, from its lines to the total.
func (b bill) String() string {
	var s strings.Builder
	for _, l := range b.lines {
		fmt.Fprintf(&s, "  %s x %s %s %s = %s\n", l.howMany(), l.sku, l.name, l.price, l.cost())
	}
	taxes := b.taxes()
	if b.code != noCode {
		fmt.Fprintf(&s, "code %s -%s\n", b.code, b.taken())
	}
	if b.code != noCode || len(taxes) > 0 {
		fmt.Fprintf(&s, "net %s\n", b.net())
	}
	for _, t := range taxes {
		fmt.Fprintf(&s, "tax %s %s\n", t.rate, t.amount)
	}
	fmt.Fprintf(&s, "total %s\n", b.total())
	return s.String()
}
