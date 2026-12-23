package shop

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// quantity is an amount of a product, in thousandths of a unit: 2.5 is 2500. A product sold by the unit
// has whole ones only; one sold by the kilo may have decimals.
type quantity int

// quantityForm is a QTY: one to six digits, not starting with 0 unless it is just 0, and then a point and
// one to three digits.
var quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)

// plainQty reads a QTY, above 0, as thousandths: "2.5" is 2500 and "0.125" is 125.
func plainQty(w word) (quantity, bool) {
	if w.quoted || !quantityForm.MatchString(w.text) {
		return 0, false
	}
	wholePart, decimals, _ := strings.Cut(w.text, ".")
	n, err := strconv.Atoi(wholePart)
	if err != nil {
		return 0, false
	}
	f, err := strconv.Atoi(decimals + strings.Repeat("0", 3-len(decimals)))
	if err != nil {
		return 0, false
	}
	q := quantity(n*1000 + f)
	return q, q > 0
}

// quantityText writes a quantity as the shop does: 2, 2.5 or 0.125, and with " kg" after it for a product
// that is sold by the kilo.
func quantityText(q quantity, kg bool) string {
	text := strconv.Itoa(int(q) / 1000)
	if f := int(q) % 1000; f > 0 {
		text += "." + strings.TrimRight(fmt.Sprintf("%03d", f), "0")
	}
	if kg {
		text += " kg"
	}
	return text
}
