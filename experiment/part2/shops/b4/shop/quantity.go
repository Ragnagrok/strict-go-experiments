package shop

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Quantity is how many there are of something, in thousandths of a unit or of a kilo.
type Quantity int

const one Quantity = 1000

func (q Quantity) isWhole() bool { return q%one == 0 }

// String has no decimals that say nothing.
func (q Quantity) String() string {
	if q.isWhole() {
		return strconv.Itoa(int(q / one))
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", int(q/one), int(q%one)), "0")
}

var quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)

// readQuantity says false for what is not a quantity above 0.
func readQuantity(s string) (Quantity, bool) {
	if !quantityForm.MatchString(s) {
		return 0, false
	}
	whole, decimals, _ := strings.Cut(s, ".")
	n, err := strconv.Atoi(whole + (decimals + "000")[:3])
	return Quantity(n), err == nil && n > 0
}

// Measure is what a product is sold by.
type Measure string

const (
	ByUnit Measure = "unit"
	ByKilo Measure = "kilo"
)

// write gives a quantity of what is sold like this.
func (m Measure) write(q Quantity) string {
	if m == ByKilo {
		return q.String() + " " + kilo
	}
	return q.String()
}
