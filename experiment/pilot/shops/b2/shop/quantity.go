package shop

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Quantity is a number of thousandths, of a unit or of a kilo.
type Quantity int64

const one Quantity = 1000

// String has no decimals that say nothing.
func (q Quantity) String() string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d.%03d", int64(q/one), int64(q%one)), "0"), ".")
}

var quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)

// readQuantity reads a QTY, which is above 0.
func readQuantity(s string) (Quantity, bool) {
	if !quantityForm.MatchString(s) {
		return 0, false
	}
	whole, decimals, _ := strings.Cut(s, ".")
	n, err := strconv.ParseInt(whole+(decimals + "000")[:3], 10, 64)
	return Quantity(n), err == nil && n > 0
}

// Measure is what a product is sold by, and is written as it is.
type Measure string

const (
	ByUnit Measure = "unit"
	ByKilo Measure = "kilo"
)

// item is what never changes of a product.
type item struct {
	sku    string
	soldBy Measure
}

// write is a quantity of it, as it is shown.
func (i item) write(qty Quantity) string {
	switch i.soldBy {
	case ByUnit:
		return qty.String()
	case ByKilo:
		return qty.String() + " kg"
	default:
		panic(fmt.Sprintf("no such measure: %s", i.soldBy))
	}
}

func (i item) wrongMeasure() error { return fmt.Errorf("%s is sold by the %s", i.sku, i.soldBy) }

// check is an error if there cannot be such a quantity of it.
func (i item) check(qty Quantity) error {
	if i.soldBy == ByUnit && qty%one != 0 {
		return i.wrongMeasure()
	}
	return nil
}
