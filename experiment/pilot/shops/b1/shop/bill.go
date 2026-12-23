package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// bill is all that an order costs, with the names, the prices, the taxes and the code of one moment. It does not change.
type bill struct {
	items  []item
	costs  []Money // what each of the items costs in the end, with its discount and its tax
	coupon coupon  // with the terms of that moment
	code   string  // its name, or "" if the order has none
	off    Money   // all that the code takes
	net    Money
	taxes  []tax // one for each rate that is not 0%, from the lowest
}

// item is a line of an order, at the prices of the bill.
type item struct {
	sku   string
	name  string
	unit  Unit
	qty   Quantity
	price Money // of each, or of a kilo
	tax   Percent
}

type tax struct {
	rate   Percent
	amount Money
}

func (it item) cost() Money { return it.price.times(it.qty) }

// newBill is what these items cost, with this coupon as it is now.
func newBill(items []item, c coupon) bill {
	var kept coupon = noCode{}
	name, taken := "", make([]Money, len(items))
	switch c := c.(type) {
	case noCode:
	case *code:
		kept = &code{name: c.name, terms: c.terms} // another code, as c changes when it is given again
		name, taken = c.name, c.terms.takenFrom(items)
	}
	var off, net Money
	costs := make([]Money, len(items))
	byRate := map[Percent]Money{} // the sum of the taxes of the lines
	for i, it := range items {
		off += taken[i]
		itemNet := it.cost() - taken[i]
		itemTax := it.tax.of(itemNet)
		net += itemNet
		byRate[it.tax] += itemTax
		costs[i] = itemNet + itemTax
	}
	var taxes []tax
	for _, rate := range slices.Sorted(maps.Keys(byRate)) {
		if rate > 0 {
			taxes = append(taxes, tax{rate: rate, amount: byRate[rate]})
		}
	}
	return bill{items: items, costs: costs, coupon: kept, code: name, off: off, net: net, taxes: taxes}
}

// only is the bill of a part of it, counted again: these many of each SKU, at the prices and with the code of this one.
func (b bill) only(qty map[string]Quantity) bill {
	var items []item
	for _, it := range b.items {
		if n := qty[it.sku]; n > 0 {
			it.qty = n
			items = append(items, it)
		}
	}
	return newBill(items, b.coupon)
}

// index is that of the item of a SKU, or -1.
func (b bill) index(sku string) int {
	return slices.IndexFunc(b.items, func(it item) bool { return it.sku == sku })
}

func (b bill) has(sku string) bool { return b.index(sku) >= 0 }

// refund is what these many of a SKU cost, with their part of the discount and of the tax.
func (b bill) refund(sku string, qty Quantity) Money {
	i := b.index(sku)
	if i < 0 {
		return 0
	}
	return b.costs[i].share(qty, b.items[i].qty)
}

func (b bill) total() Money {
	total := b.net
	for _, t := range b.taxes {
		total += t.amount
	}
	return total
}

// String is the lines, and what comes after them up to the total.
func (b bill) String() string {
	var s strings.Builder
	for _, it := range b.items {
		fmt.Fprintf(&s, "  %s x %s %s %v = %v\n", it.unit.write(it.qty), it.sku, it.name, it.price, it.cost())
	}
	if b.code != "" {
		fmt.Fprintf(&s, "code %s -%v\n", b.code, b.off)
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
