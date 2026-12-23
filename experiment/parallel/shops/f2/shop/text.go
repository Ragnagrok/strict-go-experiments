package shop

import (
	"fmt"
	"strings"
)

// String is as an AMOUNT: 1200.00, 0.05. m is not negative: who calls writes the sign.
func (m Money) String() string { return fmt.Sprintf("%d.%02d", int64(m/100), int64(m%100)) }

// text is with no decimals that say nothing, and " kg" after it if it is by the kilo: "2.5 kg", "3 kg", "0 kg"; "3", "0".
func (q Qty) text(kilo bool) string {
	number := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d.%03d", int64(q/one), int64(q%one)), "0"), ".")
	if kilo {
		return number + " kg"
	}
	return number
}
