package shop

import (
	"fmt"
	"strings"
)

// Qty is how many or how much of a product, in thousandths of what it is sold by.
type Qty int64

// one is a whole unit, or a kilo.
const one Qty = 1000

// String has no decimals that say nothing.
func (q Qty) String() string {
	if q%one == 0 {
		return fmt.Sprint(int64(q / one))
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", q/one, q%one), "0")
}

// Unit is what a product is sold by, always the same for each.
type Unit string

const (
	ByUnit Unit = "unit"
	ByKilo Unit = "kilo"
)

// text is the quantity as it is written for a product that is sold so.
func (u Unit) text(q Qty) string {
	if u == ByKilo {
		return q.String() + " kg"
	}
	return q.String()
}

// allows is an error if the SKU, which is sold so, cannot be sold in that quantity.
func (u Unit) allows(sku string, q Qty) error {
	if u == ByUnit && q%one != 0 {
		return u.mismatch(sku)
	}
	return nil
}

// mismatch is the error of treating the SKU, which is sold so, as if it was not.
func (u Unit) mismatch(sku string) error { return fmt.Errorf("%s is sold by the %s", sku, u) }
