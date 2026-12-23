package shop

import (
	"slices"
	"strings"
)

// Code is the name of an offer, which customers give to have its discount.
type Code string

const noCode Code = ""

// choice reads a code, or `none`.
func choice(s string) (Code, bool) {
	if s == "none" {
		return noCode, true
	}
	return Code(s), true
}

// discount is a percent of each line, or an amount for all of them: the other is 0.
type discount struct {
	percent Percent
	amount  Money
}

// readDiscount reads what the table has found to be of the form 0% or 0.00.
func readDiscount(s string) (d discount, ok bool) {
	if strings.HasSuffix(s, "%") {
		d.percent, ok = percent(s)
	} else {
		d.amount, ok = price(s)
	}
	return d, ok
}

// offer is what a code gives.
type offer struct {
	discount
	skus []SKU // the products that it is for, or none if it is for all
}

func (f *offer) isFor(sku SKU) bool { return len(f.skus) == 0 || slices.Contains(f.skus, sku) }

// apply gives their discount to the lines that it is for, which have their price, in place of the one they had.
func (f *offer) apply(lines []line) {
	left := f.amount
	for i := range lines {
		l := &lines[i]
		if !f.isFor(l.sku) {
			continue
		}
		if f.percent > 0 {
			l.discount = f.percent.of(l.cost())
			continue
		}
		l.discount = min(left, l.cost())
		left -= l.discount
	}
}
