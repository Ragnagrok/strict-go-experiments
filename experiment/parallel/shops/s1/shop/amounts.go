package shop

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

// Money is in cents.
type Money int64

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// Quantity is in thousandths, of a unit or of a kilo.
type Quantity int64

const one Quantity = 1000

func (q Quantity) whole() bool { return q%one == 0 }

// Percent is a whole number, from 0 to 100.
type Percent int64

func (p Percent) of(m Money) Money { return Money(proportion(int64(m), int64(p), 100)) }

// costOf is what a quantity costs, at the price of one.
func costOf(q Quantity, price Money) Money {
	return Money(proportion(int64(q), int64(price), int64(one)))
}

// proportion is a*b/c, a half rounded up, of numbers that are not negative.
// The product may not fit in 64 bits.
func proportion(a, b, c int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	quotient, rest := bits.Div64(hi, lo, uint64(c))
	if rest >= uint64(c)-rest {
		quotient++
	}
	return int64(quotient)
}

// Measure is how a product is sold.
type Measure int

const (
	byUnit Measure = iota
	byKilo
)

func (m Measure) String() string {
	if m == byKilo {
		return "kilo"
	}
	return "unit"
}

// write is a quantity of what is sold so.
func (m Measure) write(q Quantity) string {
	s := strconv.FormatInt(int64(q/one), 10)
	if !q.whole() {
		s += "." + strings.TrimRight(fmt.Sprintf("%03d", q%one), "0")
	}
	if m == byKilo {
		s += " kg"
	}
	return s
}

var (
	moneyForm    = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.([0-9]{2})$`)
	quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(?:\.([0-9]{1,3}))?$`)
	percentForm  = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

func parseMoney(s string) (Money, bool) {
	n, ok := parseDecimal(moneyForm, s, 2)
	return Money(n), ok
}

func parsePositiveMoney(s string) (Money, bool) {
	m, ok := parseMoney(s)
	return m, ok && m > 0
}

func parseQuantity(s string) (Quantity, bool) {
	n, ok := parseDecimal(quantityForm, s, 3)
	return Quantity(n), ok && n > 0
}

func parsePercent(s string) (Percent, bool) {
	n, ok := parseDecimal(percentForm, s, 0)
	return Percent(n), ok
}

// parseDecimal reads the whole part and the decimals that the form captures,
// as a number of the smallest unit.
func parseDecimal(form *regexp.Regexp, s string, decimals int) (int64, bool) {
	parts := form.FindStringSubmatch(s)
	if parts == nil {
		return 0, false
	}
	digits := strings.Join(parts[1:], "")
	digits += strings.Repeat("0", decimals-(len(digits)-len(parts[1])))
	n, err := strconv.ParseInt(digits, 10, 64)
	return n, err == nil
}
