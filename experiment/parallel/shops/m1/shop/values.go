package shop

import (
	"fmt"
	"math/bits"
	"strings"
)

// String is the money as it is written: `0.05`, `1200.00`, and `-1.70` if it is negative.
func (c Cents) String() string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, int64(c/100), int64(c%100))
}

// text is the quantity as it is written: `3`, or with kilo, `2.5 kg`, `3 kg`, `0 kg`.
func (q Qty) text(kilo bool) string {
	s := fmt.Sprint(int64(q / 1000))
	if part := q % 1000; part != 0 {
		s += "." + strings.TrimRight(fmt.Sprintf("%03d", int64(part)), "0")
	}
	if kilo {
		s += " kg"
	}
	return s
}

// share is amount * part / whole, rounded to the cent, a half up. None is negative, and whole is not 0. The product of the
// first two may not fit in an int64, and it is right too.
func share(amount Cents, part, whole int64) Cents {
	hi, lo := bits.Mul64(uint64(amount), uint64(part))
	lo, carry := bits.Add64(lo, uint64(whole)/2, 0)
	quotient, _ := bits.Div64(hi+carry, lo, uint64(whole))
	return Cents(quotient)
}

// checkQty gives the error `PEN is sold by the unit` if the product is, and q is not whole (3.0 is whole).
func (p *Product) checkQty(q Qty) error {
	if !p.Kilo && q%1000 != 0 {
		return p.soldAsError()
	}
	return nil
}

// soldAsError says how the product is sold, to who wanted it the other way.
func (p *Product) soldAsError() error {
	if p.Kilo {
		return fmt.Errorf("%s is sold by the kilo", p.SKU)
	}
	return fmt.Errorf("%s is sold by the unit", p.SKU)
}
