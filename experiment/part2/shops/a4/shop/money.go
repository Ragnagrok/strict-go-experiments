package shop

import (
	"fmt"
	"math/bits"
)

// money is a number of cents.
type money int64

func (m money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// times is what that quantity costs at this price, with half a cent rounded up. The whole ones are counted apart, as a large price by a
// large number of thousandths would not fit.
func (m money) times(q quantity) money {
	return m*money(q/one) + (2*m*money(q%one)+money(one))/(2*money(one))
}

// share is what a part of the whole costs when all of it costs m, which is not negative, with half a cent rounded up. The part is not
// more than the whole. It multiplies in 128 bits, as a large amount by a large quantity would not fit in 64.
func (m money) share(part, whole quantity) money {
	hi, lo := bits.Mul64(uint64(m), uint64(part))
	share, rest := bits.Div64(hi, lo, uint64(whole))
	if 2*rest >= uint64(whole) {
		share++
	}
	return money(share)
}

// percent is from 0 to 100.
type percent int

func (p percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of an amount that is not negative, with half a cent rounded up.
func (p percent) of(m money) money { return m/100*money(p) + (m%100*money(p)+50)/100 }
