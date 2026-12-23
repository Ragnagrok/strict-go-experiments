package shop

import (
	"maps"
	"slices"

	"shop/internal/amount"
)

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

// RateTotal is the sum of the lines of a rate.
type RateTotal struct {
	Rate amount.Percent
	Net  amount.Money
	Tax  amount.Money
}

// Bill is what an order costs.
type Bill struct {
	Lines    []BillLine
	Code     CodeName // NoCode, if it has none
	Discount amount.Money
}

// Net is what is paid without the taxes.
func (b Bill) Net() amount.Money {
	var net amount.Money
	for _, l := range b.Lines {
		net += l.Net
	}
	return net
}

// Total is all that is paid for the order.
func (b Bill) Total() amount.Money {
	var total amount.Money
	for _, l := range b.Lines {
		total += l.Total()
	}
	return total
}

// Rates are the sums of each rate that a line has, that of 0% too.
func (b Bill) Rates() []RateTotal {
	return totalRates(b.Lines)
}

// totalRates sums lines by their rate, from the lowest.
func totalRates(lines []BillLine) []RateTotal {
	byRate := map[amount.Percent][]BillLine{}
	for _, l := range lines {
		byRate[l.Item.Tax] = append(byRate[l.Item.Tax], l)
	}
	totals := make([]RateTotal, 0, len(byRate))
	for _, rate := range slices.Sorted(maps.Keys(byRate)) {
		total := RateTotal{Rate: rate, Net: 0, Tax: 0}
		for _, l := range byRate[rate] {
			total.Net += l.Net
			total.Tax += l.Tax
		}
		totals = append(totals, total)
	}
	return totals
}

// charge counts what the items cost with the discount of a code.
func charge(items []Item, code Code) Bill {
	bill := Bill{Lines: make([]BillLine, 0, len(items)), Code: code.Name, Discount: 0}
	discount := code.Discount
	for _, item := range items {
		cost := item.Price.Times(item.Quantity)
		var taken amount.Money
		if code.isFor(item.SKU) {
			taken, discount = discount.take(cost)
		}
		net := cost - taken
		bill.Lines = append(bill.Lines, BillLine{Item: item, Cost: cost, Net: net, Tax: item.Tax.Of(net)})
		bill.Discount += taken
	}
	return bill
}
