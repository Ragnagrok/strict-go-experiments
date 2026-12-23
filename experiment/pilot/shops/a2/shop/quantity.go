package shop

import (
	"fmt"
	"strings"
)

// Qty is how much there is of something, in thousandths: of a kilo, or of a unit, though those are always whole.
type Qty int64

// one is a kilo, or a unit.
const one Qty = 1000

func (q Qty) isWhole() bool { return q%one == 0 }

// String has no decimals that say nothing, and does not say of what it is: see Unit.written.
func (q Qty) String() string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d.%03d", q/one, q%one), "0"), ".")
}

// Unit is how a product is sold, as it is written. It never changes in a product.
type Unit string

const (
	ByUnit Unit = "unit"
	ByKilo Unit = "kilo"
)

// written is a quantity of what is sold so.
func (u Unit) written(q Qty) string {
	if u == ByKilo {
		return q.String() + " kg"
	}
	return q.String()
}

// allows is the error of a quantity that a product sold so cannot have.
func (u Unit) allows(sku SKU, q Qty) error {
	if u == ByUnit && !q.isWhole() {
		return u.isHow(sku)
	}
	return nil
}

// isHow is the error of taking a product for one that is sold in another way.
func (u Unit) isHow(sku SKU) error { return fmt.Errorf("%s is sold by the %s", sku, u) }
