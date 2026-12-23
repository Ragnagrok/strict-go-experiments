package shop

import (
	"fmt"
	"math/big"
)

// Money is a number of cents.
type Money int64

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// Percent is a whole number from 0 to 100.
type Percent int64

func (p Percent) String() string { return fmt.Sprintf("%d%%", int64(p)) }

// of is that percent of what is not negative, with half a cent rounded up.
func (p Percent) of(m Money) Money {
	// The whole units apart, so that no product is larger than m.
	return m/100*Money(p) + (m%100*Money(p)+50)/100
}

// times is what that much costs if m is the price of one, with half a cent rounded up. Nothing is negative.
func (m Money) times(q Qty) Money {
	// The whole ones apart, so that no product is much larger than what it costs.
	return m*Money(q/one) + (m*Money(q%one)+Money(one)/2)/Money(one)
}

// part is what x of the n that cost m cost, with half a cent rounded up. Nothing is negative, and n is not 0.
func (m Money) part(x, n Qty) Money {
	// (2mx + n) / 2n, of which 2mx may be too large for an int64.
	all := big.NewInt(int64(n))
	sum := new(big.Int).Mul(big.NewInt(2*int64(m)), big.NewInt(int64(x)))
	sum.Add(sum, all)
	return Money(sum.Quo(sum, all.Lsh(all, 1)).Int64())
}
