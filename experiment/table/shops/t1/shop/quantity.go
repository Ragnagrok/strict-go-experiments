package shop

import (
	"fmt"
	"strconv"
	"strings"
)

// Qty is a quantity of a product in thousandths: of a unit, or of a kilo.
type Qty int64

const one Qty = 1000

func (q Qty) whole() bool { return q%one == 0 }

// String has no decimals that say nothing.
func (q Qty) String() string {
	if q.whole() {
		return strconv.FormatInt(int64(q/one), 10)
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", q/one, q%one), "0")
}

// quantity reads one that the table has found to be of the form 0 or 0.000, and is false if it is not above zero.
func quantity(s string) (Qty, bool) {
	whole, decimals, _ := strings.Cut(s, ".")
	n, err := strconv.ParseInt(whole+(decimals + "000")[:3], 10, 64)
	return Qty(n), err == nil && n > 0
}

// Unit is what a product is sold by.
type Unit string

const (
	piece Unit = ""
	kilo  Unit = "kg"
)

// name is how an error says it.
func (u Unit) name() string {
	if u == kilo {
		return "kilo"
	}
	return "unit"
}

// allows is whether there can be this many of what is sold by it.
func (u Unit) allows(q Qty) bool { return u == kilo || q.whole() }

// text is a quantity of what is sold by it.
func (u Unit) text(q Qty) string {
	if u == piece {
		return q.String()
	}
	return q.String() + " " + string(u)
}
