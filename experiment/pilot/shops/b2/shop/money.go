package shop

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

// Money is a number of cents.
type Money int64

func (m Money) String() string { return fmt.Sprintf("%d.%02d", int64(m)/100, int64(m)%100) }

var amountForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)

// readMoney reads an AMOUNT, which may be 0.00.
func readMoney(s string) (Money, bool) {
	if !amountForm.MatchString(s) {
		return 0, false
	}
	cents, err := strconv.ParseInt(strings.Replace(s, ".", "", 1), 10, 64)
	return Money(cents), err == nil
}

// share is m * part / all, with a half cent rounded up. Nothing is negative, and the product does not overflow.
func share(m Money, part, all int64) Money {
	high, low := bits.Mul64(uint64(m), uint64(part))
	low, carry := bits.Add64(low, uint64(all/2), 0)
	cents, _ := bits.Div64(high+carry, low, uint64(all))
	return Money(cents)
}

// Percent is a whole one, from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of an amount that is not negative, with a half cent rounded up.
func (p Percent) of(m Money) Money { return share(m, int64(p), 100) }

var percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)

// readPercent reads one from 0% to 100%.
func readPercent(s string) (Percent, bool) {
	if !percentForm.MatchString(s) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSuffix(s, "%"))
	return Percent(n), err == nil
}
