package shop

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// Money is an amount in cents.
type Money int64

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// Percent is a whole number of them, from 0 to 100.
type Percent int64

func (p Percent) String() string { return fmt.Sprintf("%d%%", int64(p)) }

// of is that percent of an amount that is not negative, with a half cent rounded up. The whole units go apart so that
// a big amount does not overflow.
func (p Percent) of(m Money) Money {
	return m/100*Money(p) + (m%100*Money(p)+50)/100
}

// times is what this many cost at that price each, with a half cent rounded up. As in Percent.of, the whole ones go
// apart so that a big amount does not overflow.
func (m Money) times(q Qty) Money {
	return m*Money(q/one) + (m*Money(q%one)+Money(one)/2)/Money(one)
}

// share is what some cost of all those that cost m together, with a half cent rounded up. The product of an amount and a
// quantity may not fit in 64 bits, but the share does, as some are at most all.
func (m Money) share(some, all Qty) Money {
	high, low := bits.Mul64(uint64(m), 2*uint64(some))
	low, carry := bits.Add64(low, uint64(all), 0)
	share, _ := bits.Div64(high+carry, low, 2*uint64(all))
	return Money(share)
}

// percent reads one that the table has found to be of the form 0%.
func percent(s string) (Percent, bool) {
	n, err := strconv.ParseInt(strings.TrimSuffix(s, "%"), 10, 64)
	return Percent(n), err == nil
}

// amount reads one that the table has found to be of the form 0.00.
func amount(s string) (Money, bool) {
	cents, err := strconv.ParseInt(strings.Replace(s, ".", "", 1), 10, 64)
	return Money(cents), err == nil
}

// price reads an amount, and is false if it is not above zero.
func price(s string) (Money, bool) {
	m, ok := amount(s)
	return m, ok && m > 0
}
