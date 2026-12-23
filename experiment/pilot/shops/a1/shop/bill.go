package shop

import (
	"cmp"
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

// Money is in cents.
type Money int

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// Percent is a whole number from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of an amount, with half a cent rounded up.
func (p Percent) of(m Money) Money { return m.share(int(p), 100) }

// share is m * x / n, with half a cent rounded up, and none of them negative. All the rounding of the shop is here. The
// product has 128 bits, as that of a large amount and a large quantity does not fit in 64.
func (m Money) share(x, n int) Money {
	high, low := bits.Mul64(uint64(m), uint64(x))
	quotient, rest := bits.Div64(high, low, uint64(n))
	if rest >= uint64(n)-rest {
		quotient++
	}
	return Money(quotient)
}

// Discount is a PercentOff or an AmountOff.
type Discount interface {
	// off gives what it takes from each of these costs, never more than the cost.
	off(costs []Money) []Money
}

type (
	PercentOff struct{ Percent Percent }
	AmountOff  struct{ Amount Money }
)

func (d PercentOff) off(costs []Money) []Money {
	taken := make([]Money, len(costs))
	for i, cost := range costs {
		taken[i] = d.Percent.of(cost)
	}
	return taken
}

func (d AmountOff) off(costs []Money) []Money {
	taken, left := make([]Money, len(costs)), d.Amount
	for i, cost := range costs {
		taken[i] = min(cost, left)
		left -= taken[i]
	}
	return taken
}

// code is a discount, and the products that it is for.
type code struct {
	name     string
	discount Discount
	products []*product // none if it is for all
}

func (c *code) isFor(p *product) bool {
	return len(c.products) == 0 || slices.Contains(c.products, p)
}

// bill is all that an order says of its products and its money at some moment. It does not change with the shop.
type bill struct {
	lines    []billLine
	code     string   // empty if there is none
	discount Discount // that of the code, or nil
	taken    Money    // all that the code takes
	net      Money
	taxes    []tax // from the lowest rate, and without that of 0%
}

type billLine struct {
	sku, name string
	unit      Unit
	qty       Qty
	price     Money   // of a unit or a kilo
	rate      Percent // of its tax
	hasCode   bool    // whether the code is for it
	net       Money   // what it costs without what the code takes, which count sets
}

func (l billLine) cost() Money { return l.price.share(int(l.qty), int(one)) }

func (l billLine) tax() Money { return l.rate.of(l.net) }

// total is what the customer pays for it, with its discount and its tax.
func (l billLine) total() Money { return l.net + l.tax() }

type tax struct {
	rate   Percent
	amount Money
}

// newBill counts these lines, with a code or nil, as the products and the code are now.
func newBill(lines []line, c *code) bill {
	var priced []billLine
	for _, l := range lines {
		p := l.product
		priced = append(priced, billLine{sku: p.sku, name: p.name, unit: p.unit, qty: l.qty, price: p.priceFor(l.qty), rate: p.tax,
			hasCode: c != nil && c.isFor(p)})
	}
	if c == nil {
		return count(priced, "", nil)
	}
	return count(priced, c.name, c.discount)
}

// withQuantities is the bill for other quantities, one for each line, at the prices, the code and the taxes that it has.
// A line of which there are none goes away.
func (b bill) withQuantities(quantities []Qty) bill {
	var lines []billLine
	for i, l := range b.lines {
		if l.qty = quantities[i]; l.qty > 0 {
			lines = append(lines, l)
		}
	}
	return count(lines, b.code, b.discount)
}

// count makes the bill of these lines, with a code, or an empty one and nil. It sets the net of each.
func count(lines []billLine, code string, discount Discount) bill {
	b := bill{lines: lines, code: code, discount: discount}
	for i := range lines {
		lines[i].net = lines[i].cost()
	}
	if discount != nil {
		b.taken = takeDiscount(lines, discount)
	}
	taxes := map[Percent]Money{}
	for _, l := range lines {
		b.net += l.net
		if l.rate != 0 {
			taxes[l.rate] += l.tax()
		}
	}
	for rate, amount := range taxes {
		b.taxes = append(b.taxes, tax{rate: rate, amount: amount})
	}
	slices.SortFunc(b.taxes, func(x, y tax) int { return cmp.Compare(x.rate, y.rate) })
	return b
}

// takeDiscount takes from the net of each line what the discount takes from it, and gives the sum.
func takeDiscount(lines []billLine, discount Discount) Money {
	var which []int
	var costs []Money
	for i, l := range lines {
		if l.hasCode {
			which, costs = append(which, i), append(costs, l.net)
		}
	}
	var sum Money
	for i, taken := range discount.off(costs) {
		lines[which[i]].net -= taken
		sum += taken
	}
	return sum
}

func (b bill) total() Money {
	total := b.net
	for _, t := range b.taxes {
		total += t.amount
	}
	return total
}

func (b bill) String() string {
	var s strings.Builder
	for _, l := range b.lines {
		fmt.Fprintf(&s, "  %s x %s %s %v = %v\n", l.qty.in(l.unit), l.sku, l.name, l.price, l.cost())
	}
	if b.code != "" {
		fmt.Fprintf(&s, "code %s -%v\n", b.code, b.taken)
	}
	if b.code != "" || len(b.taxes) > 0 {
		fmt.Fprintf(&s, "net %v\n", b.net)
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&s, "tax %v %v\n", t.rate, t.amount)
	}
	fmt.Fprintf(&s, "total %v\n", b.total())
	return s.String()
}
