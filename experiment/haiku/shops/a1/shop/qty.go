package shop

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Qty is a quantity in thousandths of a unit: 3 is 3000, and 2.5 kg is 2500. What is sold by the unit has whole
// quantities only; what is sold by the kilo may have up to three decimals.
type Qty int

// qtyUnit is one whole unit, as a Qty.
const qtyUnit Qty = 1000

var qtyForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)

// ParseQty reads a QTY of the page, such as 3, 2.5, 0.125 or 1.50. It says false when it is not one, or is not above 0.
func ParseQty(s string) (Qty, bool) {
	if !qtyForm.MatchString(s) {
		return 0, false
	}
	whole, frac, _ := strings.Cut(s, ".")
	w, _ := strconv.Atoi(whole)
	f := 0
	if frac != "" {
		f, _ = strconv.Atoi(frac + strings.Repeat("0", 3-len(frac)))
	}
	q := Qty(w)*qtyUnit + Qty(f)
	return q, q > 0
}

// text writes a quantity as the page does: 3, or for what is sold by the kilo 2.5 kg, with no decimals that say nothing.
func (q Qty) text(kilo bool) string {
	if !kilo {
		return strconv.Itoa(int(q / qtyUnit))
	}
	s := strings.TrimRight(fmt.Sprintf("%d.%03d", q/qtyUnit, q%qtyUnit), "0")
	return strings.TrimSuffix(s, ".") + " kg"
}

// lineCost is what a quantity q of something that costs price comes to: rounded to the cent, a half up.
func lineCost(price Money, q Qty) Money { return roundDivide(price, int(q), int(qtyUnit)) }
