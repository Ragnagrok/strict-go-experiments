package shop

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

// Money is an amount in cents.
type Money int

func (m Money) String() string { return fmt.Sprintf("%d.%02d", int(m)/100, int(m)%100) }

var moneyForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)

func readMoney(s string) (Money, bool) {
	cents, err := strconv.Atoi(strings.Replace(s, ".", "", 1))
	return Money(cents), err == nil && moneyForm.MatchString(s)
}

// Percent is a whole one, from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is that percent of an amount that is not negative, with half a cent rounded up.
func (p Percent) of(m Money) Money {
	units, cents := m/100, m%100 // apart, so that a large amount does not overflow
	return units*Money(p) + (cents*Money(p)+50)/100
}

// times is what this quantity costs, when a unit or a kilo costs this, with half a cent rounded up.
func (m Money) times(q Quantity) Money {
	whole, rest := q/one, q%one // apart, so that a large amount does not overflow
	return m*Money(whole) + (m*Money(rest)+Money(one)/2)/Money(one)
}

// share is what some of it costs, when all of it, that is no less, costs this, with half a cent rounded up.
func (m Money) share(some, all Quantity) Money {
	high, low := bits.Mul64(2*uint64(m), uint64(some)) // of 128 bits, so that a large amount does not overflow
	low, carry := bits.Add64(low, uint64(all), 0)
	share, _ := bits.Div64(high+carry, low, 2*uint64(all))
	return Money(share)
}

var percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)

func readPercent(s string) (Percent, bool) {
	n, err := strconv.Atoi(strings.TrimSuffix(s, "%"))
	return Percent(n), err == nil && percentForm.MatchString(s)
}
