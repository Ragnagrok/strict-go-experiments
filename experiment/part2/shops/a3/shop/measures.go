package shop

import (
	"fmt"
	"strings"
)

// measure is how much there is of something, in thousandths of a unit or of a kilo.
type measure int64

// one is a whole unit, or a kilo.
const one measure = 1000

// String has no decimals that say nothing.
func (m measure) String() string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%d.%03d", m/one, m%one), "0"), ".")
}

// unit is how a product is sold, which never changes.
type unit string

const (
	byUnit unit = "unit" // only whole ones
	byKilo unit = "kilo"
)

// write gives a measure of a product that is sold so.
func (u unit) write(m measure) string {
	if u == byKilo {
		return m.String() + " kg"
	}
	return m.String()
}

// check gives an error if that much of the product cannot be sold so.
func (u unit) check(sku string, qty measure) error {
	if u == byUnit && qty%one != 0 {
		return u.errSold(sku)
	}
	return nil
}

func (u unit) errSold(sku string) error { return fmt.Errorf("%s is sold by the %s", sku, u) }
