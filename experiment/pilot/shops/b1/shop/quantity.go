package shop

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Quantity is how many there are of something, in thousandths of its unit.
type Quantity int

// one is a whole unit, or a kilo.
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

// readQuantity says false for 0 too.
func readQuantity(s string) (Quantity, bool) {
	whole, decimals, _ := strings.Cut(s, ".")
	n, err := strconv.Atoi(whole + (decimals + "000")[:3])
	return Quantity(n), err == nil && n > 0 && quantityForm.MatchString(s)
}

// Unit is what a product is sold by, as the errors say it.
type Unit string

const (
	ByUnit Unit = "unit"
	ByKilo Unit = "kilo"
)

// write is a quantity of what is sold by this unit.
func (u Unit) write(q Quantity) string {
	switch u {
	case ByUnit:
		return q.String()
	case ByKilo:
		return q.String() + " kg"
	default:
		panic("no such unit: " + string(u))
	}
}

// allows says if there may be this quantity of what is sold by this unit.
func (u Unit) allows(q Quantity) bool { return u == ByKilo || q.isWhole() }

// errSoldBy is for what cannot be done with a product as it is sold by this unit.
func errSoldBy(sku string, u Unit) error { return fmt.Errorf("%s is sold by the %s", sku, u) }
