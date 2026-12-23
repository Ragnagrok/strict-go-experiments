package shop

import (
	"fmt"
	"math/bits"
)

// Money is in cents. It is never negative, but for what a customer owes: see customer.owes.
type Money int64

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// times is what this quantity costs, when one costs m, rounded to the cent, a half up.
func (m Money) times(qty Qty) Money { return m.share(qty, one) }

// share is what part costs, which may be more than the whole, when the whole costs m, rounded to the cent, a half up. The product has 128 bits, as it
// may not fit in 64.
func (m Money) share(part, whole Qty) Money {
	hi, lo := bits.Mul64(uint64(m), uint64(part))
	cents, rest := bits.Div64(hi, lo, uint64(whole))
	if 2*rest >= uint64(whole) {
		cents++
	}
	return Money(cents)
}

// Percent is a whole number from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of m, rounded to the cent, a half up. The hundreds go apart so that no large amount overflows.
func (p Percent) of(m Money) Money { return m/100*Money(p) + (m%100*Money(p)+50)/100 }
