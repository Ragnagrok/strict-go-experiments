package shop

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

type (
	// Money is in cents.
	Money int64
	// Qty is in thousandths: of a unit, or of a kilo.
	Qty int64
	// Percent is whole, from 0 to 100.
	Percent int64
)

const one Qty = 1000

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

func (p Percent) String() string { return fmt.Sprintf("%d%%", int64(p)) }

func (p Percent) of(m Money) Money { return Money(mulDiv(int64(m), int64(p), 100)) }

func (q Qty) whole() bool { return q%one == 0 }

// String has no decimals that say nothing.
func (q Qty) String() string {
	if q.whole() {
		return strconv.FormatInt(int64(q/one), 10)
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", q/one, q%one), "0")
}

// mulDiv is a * b / c, a half rounded up, of numbers that are not negative. The product may be over 64 bits.
func mulDiv(a, b, c int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(c)/2, 0)
	quotient, _ := bits.Div64(hi+carry, lo, uint64(c))
	return int64(quotient)
}

// What follows reads a word of a command, and says false if it is not of the form.

var (
	symbolForm = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	qtyForm    = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	taxForm    = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// readSymbol reads a SKU, a code or a warehouse.
func readSymbol(s string) (string, bool) { return s, symbolForm.MatchString(s) }

func readNumber(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && numberForm.MatchString(s)
}

func readQty(s string) (Qty, bool) {
	if !qtyForm.MatchString(s) {
		return 0, false
	}
	whole, decimals, _ := strings.Cut(s, ".")
	n, err := strconv.ParseInt(whole+(decimals + "000")[:3], 10, 64)
	return Qty(n), err == nil && n > 0
}

func readAmount(s string) (Money, bool) {
	if !amountForm.MatchString(s) {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.Replace(s, ".", "", 1), 10, 64)
	return Money(n), err == nil
}

func readPositiveAmount(s string) (Money, bool) {
	m, ok := readAmount(s)
	return m, ok && m > 0
}

func readTax(s string) (Percent, bool) {
	if !taxForm.MatchString(s) {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimSuffix(s, "%"), 10, 64)
	return Percent(n), err == nil
}
