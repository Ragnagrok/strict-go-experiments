// Package amount has the numbers of the shop: money, percents and quantities. They are whole numbers inside, so that
// what is counted with them is exact but where it says that it rounds.
package amount

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

// Money is an amount in cents.
type Money int64

// Percent is a whole percent, from 0 to 100.
type Percent int64

// Quantity is how many there are of something, in thousandths.
type Quantity int64

// one is the quantity of one unit, or one kilo.
const one Quantity = 1000

var (
	moneyForm    = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.([0-9]{2})$`)
	percentForm  = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
	quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(?:\.([0-9]{1,3}))?$`)
)

// ParseMoney reads an amount as `1.50`, which may be 0.00.
func ParseMoney(text string) (Money, bool) {
	parts := moneyForm.FindStringSubmatch(text)
	if len(parts) != 3 {
		return 0, false
	}
	cents, ok := parseDigits(parts[1] + parts[2])
	return Money(cents), ok
}

// ParsePercent reads a percent as `21%`, from `0%` to `100%`.
func ParsePercent(text string) (Percent, bool) {
	parts := percentForm.FindStringSubmatch(text)
	if len(parts) != 2 {
		return 0, false
	}
	percent, ok := parseDigits(parts[1])
	return Percent(percent), ok
}

// ParseQuantity reads a quantity as `3` or `2.5`, which is above 0.
func ParseQuantity(text string) (Quantity, bool) {
	parts := quantityForm.FindStringSubmatch(text)
	if len(parts) != 3 {
		return 0, false
	}
	decimals := parts[2] + strings.Repeat("0", 3-len(parts[2]))
	thousandths, ok := parseDigits(parts[1] + decimals)
	return Quantity(thousandths), ok && thousandths > 0
}

func parseDigits(digits string) (int64, bool) {
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// String writes the amount as `1.50`.
func (m Money) String() string {
	if m < 0 {
		return "-" + (-m).String()
	}
	return fmt.Sprintf("%d.%02d", int64(m/100), int64(m%100))
}

// Times is what a quantity costs at this price, rounded to the cent.
func (m Money) Times(q Quantity) Money {
	return Money(mulDiv(int64(m), int64(q), int64(one)))
}

// Share is what corresponds to a part of the whole that costs this, rounded to the cent.
func (m Money) Share(part, whole Quantity) Money {
	return Money(mulDiv(int64(m), int64(part), int64(whole)))
}

// String writes the percent as `21%`.
func (p Percent) String() string {
	return fmt.Sprintf("%d%%", int64(p))
}

// Of is this percent of an amount, rounded to the cent.
func (p Percent) Of(m Money) Money {
	return Money(mulDiv(int64(m), int64(p), 100))
}

// Whole says if the quantity has no decimals.
func (q Quantity) Whole() bool {
	return q%one == 0
}

// String writes the quantity with no more decimals than it needs: `3`, `2.5`.
func (q Quantity) String() string {
	if q < 0 {
		return "-" + (-q).String()
	}
	whole := strconv.FormatInt(int64(q/one), 10)
	if q.Whole() {
		return whole
	}
	return whole + "." + strings.TrimRight(fmt.Sprintf("%03d", int64(q%one)), "0")
}

// mulDiv is a*b/c, a half rounded up, of numbers that are not negative, with c above 0. The product may be of more than
// 64 bits.
func mulDiv(a, b, c int64) int64 {
	divisor := uint64(c)
	high, low := bits.Mul64(uint64(a), uint64(b))
	low, carry := bits.Add64(low, divisor/2, 0)
	quotient, _ := bits.Div64(high+carry, low, divisor)
	return int64(quotient)
}
