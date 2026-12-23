package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Discount is a Percent or a Money: what a code takes.
type Discount interface {
	// from says how much it takes from each cost, never more than it.
	from(costs []Money) []Money
}

func (p Percent) from(costs []Money) []Money {
	taken := make([]Money, len(costs))
	for i, cost := range costs {
		taken[i] = p.of(cost)
	}
	return taken
}

func (m Money) from(costs []Money) []Money {
	taken := make([]Money, len(costs))
	for i, cost := range costs {
		taken[i] = min(m, cost)
		m -= taken[i]
	}
	return taken
}

// code is a discount, and the products that it is for.
type code struct {
	name     string
	discount Discount
	skus     []string // none if it is for all
}

func (c *code) isFor(sku string) bool { return len(c.skus) == 0 || slices.Contains(c.skus, sku) }

// sale is a line of an order with all that its product says for that quantity.
type sale struct {
	line
	name  string
	price Money // the one used, of the product or of bulk
	rate  Percent
}

func (s sale) cost() Money { return s.price.times(s.qty) }

// charge is a sale with what the code and the tax make of its cost.
type charge struct {
	sale
	taken Money // by the code
	tax   Money
}

func (c charge) net() Money { return c.cost() - c.taken }

// total is what is paid for the line.
func (c charge) total() Money { return c.net() + c.tax }

// tax is that of all the lines with the rate.
type tax struct {
	rate   Percent
	amount Money
}

// bill is what an order costs, and why.
type bill struct {
	charges []charge
	code    *code // nil if there is none
	taken   Money // by the code
	net     Money
	taxes   []tax // one for each rate above 0%, from the lowest
	total   Money
}

// newBill counts it all.
func newBill(sales []sale, c *code) bill {
	b := bill{charges: make([]charge, len(sales)), code: c, taken: 0, net: 0, taxes: nil, total: 0}
	taken := make([]Money, len(sales)) // from each sale
	if c != nil {
		taken = takenBy(c, sales)
	}
	taxes := map[Percent]Money{} // by their rate
	for i, s := range sales {
		c := charge{sale: s, taken: taken[i], tax: 0}
		c.tax = s.rate.of(c.net())
		b.charges[i] = c
		b.taken += c.taken
		b.net += c.net()
		b.total += c.total()
		taxes[s.rate] += c.tax
	}
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		if rate > 0 {
			b.taxes = append(b.taxes, tax{rate: rate, amount: taxes[rate]})
		}
	}
	return b
}

// find gives the charge of the SKU, if there is one.
func (b bill) find(sku string) (charge, bool) {
	for _, c := range b.charges {
		if c.sku == sku {
			return c, true
		}
	}
	return charge{}, false
}

// lines are those of the order, in the order they were added.
func (b bill) lines() []line {
	lines := make([]line, len(b.charges))
	for i, c := range b.charges {
		lines[i] = c.line
	}
	return lines
}

// withOnly is the bill counted again for that much of each SKU, at the same prices. A sale with none is no longer there.
func (b bill) withOnly(qty map[string]Qty) bill {
	var sales []sale
	for _, c := range b.charges {
		s := c.sale
		if s.qty = qty[s.sku]; s.qty > 0 {
			sales = append(sales, s)
		}
	}
	return newBill(sales, b.code)
}

// takenBy says how much the code takes from each sale.
func takenBy(c *code, sales []sale) []Money {
	costs := make([]Money, len(sales)) // 0 for those that the code is not for, so that it takes nothing from them
	for i, s := range sales {
		if c.isFor(s.sku) {
			costs[i] = s.cost()
		}
	}
	return c.discount.from(costs)
}

// String has the lines that show writes after the first.
func (b bill) String() string {
	var w strings.Builder
	for _, s := range b.charges {
		fmt.Fprintf(&w, "  %s x %s %s %v = %v\n", s.unit.text(s.qty), s.sku, s.name, s.price, s.cost())
	}
	if b.code != nil {
		fmt.Fprintf(&w, "code %s -%v\n", b.code.name, b.taken)
	}
	if b.code != nil || len(b.taxes) > 0 {
		fmt.Fprintf(&w, "net %v\n", b.net)
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&w, "tax %v %v\n", t.rate, t.amount)
	}
	fmt.Fprintf(&w, "total %v\n", b.total)
	return w.String()
}
