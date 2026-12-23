package shop

import (
	"fmt"
	"strings"
)

// Qty is how much there is of a product, in thousandths: of a unit or of a kilo, as the product is sold.
type Qty int

const one Qty = 1000

func (q Qty) isWhole() bool { return q%one == 0 }

// in writes a quantity of what is sold by this unit, with no decimals that say nothing.
func (q Qty) in(u Unit) string {
	text := fmt.Sprint(int(q / one))
	if !q.isWhole() {
		text += "." + strings.TrimRight(fmt.Sprintf("%03d", int(q%one)), "0")
	}
	if u == Kilo {
		text += " kg"
	}
	return text
}

// Unit is what a product is sold by.
type Unit int

const (
	Each Unit = iota // only whole quantities
	Kilo
)

func (u Unit) String() string {
	switch u {
	case Each:
		return "unit"
	case Kilo:
		return "kilo"
	default:
		panic(fmt.Sprintf("no such unit: %d", int(u)))
	}
}
