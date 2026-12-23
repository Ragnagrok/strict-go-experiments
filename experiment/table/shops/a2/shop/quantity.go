package shop

import (
	"fmt"
	"strings"
)

// quantity is how much of a product, in thousandths of its unit: the grams of what is sold by the kilo.
type quantity int

// one is a whole unit, or a kilo.
const one quantity = 1000

// unit is what the price of a product is for. A product never changes it.
type unit string

const (
	piece unit = "unit"
	kilo  unit = "kilo"
)

// allows says if this much can be sold: only a kilo can be divided.
func (u unit) allows(q quantity) bool { return u == kilo || q%one == 0 }

// format writes a quantity that is not negative, with no decimals that say nothing.
func (u unit) format(q quantity) string {
	s := fmt.Sprint(int(q / one))
	if rest := q % one; rest != 0 {
		s += "." + strings.TrimRight(fmt.Sprintf("%03d", int(rest)), "0")
	}
	if u == kilo {
		s += " kg"
	}
	return s
}
