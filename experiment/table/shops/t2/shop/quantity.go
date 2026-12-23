package shop

import (
	"fmt"
	"strings"
)

// Qty is in thousandths of a unit, or of a kilo.
type Qty int

const one Qty = 1000

// quantity reads one above 0, with three decimals at most.
func quantity(s string) (Qty, bool) {
	whole, decimals, _ := strings.Cut(s, ".")
	n, ok := number(whole + (decimals + "000")[:3])
	return Qty(n), ok && n > 0
}

// Unit is what a product is sold by, which never changes.
type Unit string

const (
	Each Unit = ""
	Kilo Unit = "kg"
)

func (u Unit) String() string {
	if u == Kilo {
		return "kilo"
	}
	return "unit"
}

// measures is whether there can be that quantity of what is sold by this.
func (u Unit) measures(q Qty) bool { return u == Kilo || q%one == 0 }

// write is how a quantity of what is sold by this is written, with no decimals that say nothing.
func (u Unit) write(q Qty) string {
	if u != Kilo {
		return fmt.Sprint(int(q / one))
	}
	decimals := strings.TrimRight(fmt.Sprintf(".%03d", int(q%one)), "0")
	return fmt.Sprintf("%d%s kg", int(q/one), strings.TrimSuffix(decimals, "."))
}
