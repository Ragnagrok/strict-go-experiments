package shop

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Money is an amount of money in cents: 1.50 is 150.
type Money int64

var amountForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)

// ParseAmount reads an AMOUNT of the page, such as 1200.00 or 0.05.
func ParseAmount(s string) (Money, bool) {
	if !amountForm.MatchString(s) {
		return 0, false
	}
	whole, cents, _ := strings.Cut(s, ".")
	w, _ := strconv.ParseInt(whole, 10, 64)
	c, _ := strconv.ParseInt(cents, 10, 64)
	return Money(w*100 + c), true
}

// String writes the amount as the page does: 1200.00, 0.05.
func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// roundDivide is c * n / d to the cent, a half cent up, for n from 0 up and d above 0. It is worked out with big
// numbers, so that it does not overflow.
func roundDivide(c Money, n, d int) Money {
	num := new(big.Int).Mul(big.NewInt(int64(c)), big.NewInt(int64(n)))
	num.Mul(num, big.NewInt(2))
	num.Add(num, big.NewInt(int64(d)))
	return Money(num.Quo(num, big.NewInt(2*int64(d))).Int64())
}
