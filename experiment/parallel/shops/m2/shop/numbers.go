package shop

import (
	"fmt"
	"strings"
)

// String is as in 1200.05, with no sign: m is not negative.
func (m Money) String() string { return fmt.Sprintf("%d.%02d", int64(m)/100, int64(m)%100) }

// text is the quantity as it is written before a SKU or in the stock: `2`, or `2.5 kg` if it is by the kilo, with no
// decimals that say nothing.
func (q Qty) text(kg bool) string {
	s := fmt.Sprintf("%d.%03d", int64(q/one), int64(q%one))
	s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	if kg {
		s += " kg"
	}
	return s
}
