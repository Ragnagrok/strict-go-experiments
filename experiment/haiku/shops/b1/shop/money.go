package shop

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// formatAmount writes an amount of cents as money: 150 is "1.50", 5 is "0.05".
func formatAmount(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// qtyText writes a quantity, in thousandths, as the commands do: a whole number, or with the decimals it has; and for
// what is sold by the kilo, its kg after it. 2500 is "2.5", and 2500 of a product by the kilo is "2.5 kg".
func qtyText(qty int, kg bool) string {
	text := strconv.Itoa(qty / 1000)
	if frac := qty % 1000; frac != 0 {
		text += "." + strings.TrimRight(fmt.Sprintf("%03d", frac), "0")
	}
	if kg {
		text += " kg"
	}
	return text
}

// mulDivRound is a * b / c, rounded to the whole, a half up. The numbers are not negative and c is not 0. The
// quotient fits in 64 bits for every amount and quantity here, and the product of a and b is never too big to divide.
func mulDivRound(a, b, c int) int {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	q, r := bits.Div64(hi, lo, uint64(c))
	if 2*r >= uint64(c) {
		q++
	}
	return int(q)
}

// shareOf is the part of an amount of cents that is part of whole: cents * part / whole, rounded to the cent, a half
// up. Amounts are never negative, part is at most whole, and whole is never 0.
func shareOf(cents, part, whole int) int { return mulDivRound(cents, part, whole) }

// percentOf is that percent of an amount of cents, rounded to the cent, a half cent up. Amounts are never negative.
func percentOf(cents, percent int) int { return mulDivRound(cents, percent, 100) }
