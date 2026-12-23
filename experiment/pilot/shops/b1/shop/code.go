package shop

import "slices"

// Discount is what a code takes: a PercentOff or an AmountOff.
type Discount interface{ isDiscount() }

type (
	PercentOff struct{ Percent Percent } // of each line
	AmountOff  struct{ Amount Money }    // of all the lines together
)

func (PercentOff) isDiscount() {}
func (AmountOff) isDiscount()  {}

// Terms are what a code gives, and for which products: with no SKU, for all.
type Terms struct {
	Discount Discount
	SKUs     []string
}

func (t Terms) isFor(sku string) bool { return len(t.SKUs) == 0 || slices.Contains(t.SKUs, sku) }

// takenFrom is what is taken from each of the items, in the same order: never more than it costs.
func (t Terms) takenFrom(items []item) []Money {
	taken := make([]Money, len(items))
	switch d := t.Discount.(type) {
	case PercentOff:
		for i, it := range items {
			if t.isFor(it.sku) {
				taken[i] = d.Percent.of(it.cost())
			}
		}
	case AmountOff:
		left := d.Amount
		for i, it := range items {
			if t.isFor(it.sku) {
				taken[i] = min(left, it.cost())
				left -= taken[i]
			}
		}
	}
	return taken
}

// coupon is what an order has for a discount: noCode or a *code.
type coupon interface{ isCoupon() }

type noCode struct{}

type code struct {
	name  string
	terms Terms // those of today
}

func (noCode) isCoupon() {}
func (*code) isCoupon()  {}
