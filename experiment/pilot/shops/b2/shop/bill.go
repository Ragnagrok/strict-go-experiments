package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// bill is what an order costs, line by line, with nothing left to look up: a change of a product or of a code does not
// change the bills already made.
type bill struct {
	lines   []billLine
	code    string // if hasCode
	hasCode bool
	taken   Money // by the code
	net     Money
	taxes   []tax // from the lowest rate, without that of 0%
	total   Money
}

type billLine struct {
	item
	name  string
	qty   Quantity
	price Money
	cost  Money // rounded to the cent, without the discount and the tax
	taken Money // by the code
	tax   Percent
}

// newBillLine is a line from which no code takes anything: newBill sees to that.
func newBillLine(i item, l label, qty Quantity, price Money) billLine {
	return billLine{item: i, name: l.name, qty: qty, price: price, cost: share(price, int64(qty), int64(one)), taken: 0, tax: l.tax}
}

// withQty is the line for another quantity, at the same price.
func (l billLine) withQty(qty Quantity) billLine {
	return newBillLine(l.item, label{name: l.name, price: l.price, tax: l.tax}, qty, l.price)
}

func (l billLine) net() Money { return l.cost - l.taken }

func (l billLine) taxAmount() Money { return l.tax.of(l.net()) }

// partFor is what that many of the line cost, with the discount and the tax, with a half cent rounded up.
func (l billLine) partFor(qty Quantity) Money {
	return share(l.net()+l.taxAmount(), int64(qty), int64(l.qty))
}

type tax struct {
	rate   Percent
	amount Money
}

// newBill takes from the lines what the code says, whatever was taken from them before.
func newBill(lines []billLine, used usedCode) bill {
	b := bill{lines: slices.Clone(lines), code: "", hasCode: false, taken: 0, net: 0, taxes: nil, total: 0}
	taken := make([]Money, len(lines))
	switch c := used.(type) {
	case noCode:
	case *code:
		b.code, b.hasCode = c.name, true
		taken = c.takenFrom(lines)
	default:
		panic(fmt.Sprintf("no such code: %T", c))
	}
	amounts := map[Percent]Money{} // by the rate of the tax
	for i := range b.lines {
		b.lines[i].taken = taken[i]
		l := b.lines[i]
		b.taken += l.taken
		b.net += l.net()
		amounts[l.tax] += l.taxAmount()
	}
	b.total = b.net
	for _, rate := range slices.Sorted(maps.Keys(amounts)) {
		if rate == 0 {
			continue
		}
		b.taxes = append(b.taxes, tax{rate: rate, amount: amounts[rate]})
		b.total += amounts[rate]
	}
	return b
}

// lineOf says false when the bill has no line of that SKU.
func (b bill) lineOf(sku string) (billLine, bool) {
	for _, l := range b.lines {
		if l.sku == sku {
			return l, true
		}
	}
	return newBillLine(item{sku: sku, soldBy: ByUnit}, label{name: "", price: 0, tax: 0}, 0, 0), false
}

func (b bill) String() string {
	var s strings.Builder
	for _, l := range b.lines {
		fmt.Fprintf(&s, "  %s x %s %s %s = %s\n", l.write(l.qty), l.sku, l.name, l.price, l.cost)
	}
	if b.hasCode {
		fmt.Fprintf(&s, "code %s -%s\n", b.code, b.taken)
	}
	if b.hasCode || len(b.taxes) > 0 {
		fmt.Fprintf(&s, "net %s\n", b.net)
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&s, "tax %s %s\n", t.rate, t.amount)
	}
	fmt.Fprintf(&s, "total %s\n", b.total)
	return s.String()
}
