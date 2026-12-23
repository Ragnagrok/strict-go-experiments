package shop

import (
	"fmt"
	"slices"
)

// Discount is what a code takes from the lines that it is for.
type Discount interface{ isDiscount() }

type (
	// PercentOff takes it from each line.
	PercentOff struct{ Percent Percent }
	// AmountOff takes it once, from the first lines that have something to take from.
	AmountOff struct{ Amount Money }
)

func (PercentOff) isDiscount() {}
func (AmountOff) isDiscount()  {}

// usedCode is what an order has of codes: a *code, or noCode.
type usedCode interface {
	// ofNow is the same, but does not change when the code is given again.
	ofNow() usedCode
}

type noCode struct{}

// code changes when it is given again, and so do the drafts that use it.
type code struct {
	name     string
	discount Discount
	skus     []string // if there are none, it is for all the products
}

func (noCode) ofNow() usedCode { return noCode{} }

func (c *code) ofNow() usedCode {
	return &code{name: c.name, discount: c.discount, skus: slices.Clone(c.skus)}
}

func (c *code) isFor(sku string) bool { return len(c.skus) == 0 || slices.Contains(c.skus, sku) }

// takenFrom is what the code takes from each of the lines.
func (c *code) takenFrom(lines []billLine) []Money {
	taken := make([]Money, len(lines))
	switch d := c.discount.(type) {
	case PercentOff:
		for i, l := range lines {
			if c.isFor(l.sku) {
				taken[i] = d.Percent.of(l.cost)
			}
		}
	case AmountOff:
		left := d.Amount
		for i, l := range lines {
			if c.isFor(l.sku) {
				taken[i] = min(left, l.cost)
				left -= taken[i]
			}
		}
	default:
		panic(fmt.Sprintf("no such discount: %T", d))
	}
	return taken
}
