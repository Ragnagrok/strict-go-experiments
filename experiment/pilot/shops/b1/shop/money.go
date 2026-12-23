package shop

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

// Money is in cents.
type Money int

func (m Money) String() string { return fmt.Sprintf("%d.%02d", int(m)/100, int(m)%100) }

// Percent is a whole number of them, from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is this percent of an amount that is not negative, rounded to the cent, with the half up.
func (p Percent) of(m Money) Money {
	// The hundreds apart: their percent is exact, and nothing gets much larger than m.
	return m/100*Money(p) + (m%100*Money(p)+50)/100
}

// times is what this quantity costs at this price, rounded to the cent, with the half up.
func (m Money) times(q Quantity) Money {
	return m*Money(q/one) + (m*Money(q%one)+Money(one)/2)/Money(one)
}

// share is what some of a line costs, when all of it costs m: m * some / all, rounded to the cent, with the half up.
// Nothing is negative, and some is not more than all.
func (m Money) share(some, all Quantity) Money {
	// m * some may not fit in an int.
	high, low := bits.Mul64(uint64(m), uint64(some))
	share, rest := bits.Div64(high, low, uint64(all))
	if 2*rest >= uint64(all) {
		share++
	}
	return Money(share)
}

var moneyForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)

func readMoney(s string) (Money, bool) {
	cents, err := strconv.Atoi(strings.Replace(s, ".", "", 1))
	return Money(cents), err == nil && moneyForm.MatchString(s)
}

var percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)

func readPercent(s string) (Percent, bool) {
	n, err := strconv.Atoi(strings.TrimSuffix(s, "%"))
	return Percent(n), err == nil && percentForm.MatchString(s)
}
