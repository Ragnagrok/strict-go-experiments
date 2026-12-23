package shop

import (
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
