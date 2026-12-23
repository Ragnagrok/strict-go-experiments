package shop

import (
	"maps"
	"slices"

	"shop/internal/amount"
)

// CodeName is what a customer says to have a discount.
type CodeName string

// NoCode is the name that an order without a code has in its place.
const NoCode CodeName = ""

// Code is a discount, and the products that it is for: all, if it names none.
type Code struct {
	Name     CodeName
	Discount Discount
	SKUs     []SKU
}

func noCode() Code {
	return Code{Name: NoCode, Discount: NoDiscount{}, SKUs: nil}
}

func (c Code) isFor(sku SKU) bool {
	return len(c.SKUs) == 0 || slices.Contains(c.SKUs, sku)
}

// Discount is what a code takes from the lines that it is for.
type Discount interface {
	// take gives what it takes from a line that costs this, and the discount that is left for those that follow.
	take(cost amount.Money) (amount.Money, Discount)
}

// NoDiscount takes nothing.
type NoDiscount struct{}

// PercentOff takes a percent of each line.
type PercentOff struct{ Percent amount.Percent }

// AmountOff takes all that the lines cost, until the amount is used up.
type AmountOff struct{ Amount amount.Money }

func (d NoDiscount) take(amount.Money) (amount.Money, Discount) {
	return 0, d
}

func (d PercentOff) take(cost amount.Money) (amount.Money, Discount) {
	return d.Percent.Of(cost), d
}

func (d AmountOff) take(cost amount.Money) (amount.Money, Discount) {
	taken := min(cost, d.Amount)
	return taken, AmountOff{Amount: d.Amount - taken}
}

// Item is a product in an order: how many, and the name, the price and the tax that it has there.
type Item struct {
	SKU      SKU
	Name     string
	Measure  Measure
	Price    amount.Money
	Tax      amount.Percent
	Quantity amount.Quantity
}

// BillLine is an item, and what it costs: before the discount, after it, and its tax.
type BillLine struct {
	Item Item
	Cost amount.Money
	Net  amount.Money
	Tax  amount.Money
}

// Total is all that is paid for the line.
func (l BillLine) Total() amount.Money {
	return l.Net + l.Tax
}

// TaxLine is the tax of all the lines of a rate.
type TaxLine struct {
	Rate amount.Percent
	Tax  amount.Money
}

// Bill is what an order costs.
type Bill struct {
	Lines    []BillLine
	Code     CodeName // NoCode, if it has none
	Discount amount.Money
	Net      amount.Money
	Taxes    []TaxLine // of the rates that are not 0%, from the lowest
}

// Total is all that is paid for the order.
func (b Bill) Total() amount.Money {
	total := b.Net
	for _, tax := range b.Taxes {
		total += tax.Tax
	}
	return total
}

// charge counts what the items cost with the discount of a code.
func charge(items []Item, code Code) Bill {
	bill := Bill{Lines: nil, Code: code.Name, Discount: 0, Net: 0, Taxes: nil}
	taxes := map[amount.Percent]amount.Money{}
	discount := code.Discount
	for _, item := range items {
		cost := item.Price.Times(item.Quantity)
		var taken amount.Money
		if code.isFor(item.SKU) {
			taken, discount = discount.take(cost)
		}
		net := cost - taken
		tax := item.Tax.Of(net)
		bill.Lines = append(bill.Lines, BillLine{Item: item, Cost: cost, Net: net, Tax: tax})
		bill.Discount += taken
		bill.Net += net
		if item.Tax != 0 {
			taxes[item.Tax] += tax
		}
	}
	for _, rate := range slices.Sorted(maps.Keys(taxes)) {
		bill.Taxes = append(bill.Taxes, TaxLine{Rate: rate, Tax: taxes[rate]})
	}
	return bill
}
