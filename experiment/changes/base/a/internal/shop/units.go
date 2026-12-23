package shop

import (
	"fmt"
	"math/bits"
	"strings"
)

// Money is an amount in cents.
type Money int64

func (m Money) String() string {
	if m < 0 {
		return "-" + (-m).String()
	}
	return fmt.Sprintf("%d.%02d", m/100, m%100)
}

// Percent is a whole percent, from 0 to 100.
type Percent int

func (p Percent) String() string { return fmt.Sprintf("%d%%", int(p)) }

// of is this percent of an amount, rounded to the cent.
func (p Percent) of(m Money) Money {
	return Money(mulDiv(int64(m), int64(p), 100))
}

// Qty is a quantity in thousandths, of a unit or of a kilo.
type Qty int64

// One is a whole unit, or a kilo.
const One Qty = 1000

// String writes the quantity with no decimals that say nothing.
func (q Qty) String() string {
	if q < 0 {
		return "-" + (-q).String()
	}
	whole, rest := q/One, q%One
	if rest == 0 {
		return fmt.Sprint(int64(whole))
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", int64(whole), int64(rest)), "0")
}

// cost is what this quantity costs at a price, rounded to the cent.
func (q Qty) cost(price Money) Money {
	return Money(mulDiv(int64(q), int64(price), int64(One)))
}

// share is what corresponds to a part of the whole that cost m, rounded to the
// cent.
func (m Money) share(part, whole Qty) Money {
	return Money(mulDiv(int64(m), int64(part), int64(whole)))
}

// mulDiv is a*b/c with a half rounded up. None of them may be negative. The
// product may not fit in 64 bits, as long as the result does.
func mulDiv(a, b, c int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(c)/2, 0)
	quo, _ := bits.Div64(hi+carry, lo, uint64(c))
	return int64(quo)
}

// Unit is how a product is sold.
type Unit int

const (
	Piece Unit = iota // by the unit
	Kilo              // by the kilo
)

func (u Unit) String() string {
	if u == Kilo {
		return "kilo"
	}
	return "unit"
}

// Format writes a quantity of what is sold by this unit.
func (u Unit) Format(q Qty) string {
	if u == Kilo {
		return q.String() + " kg"
	}
	return q.String()
}

// Goods are some of a product.
type Goods struct {
	SKU  SKU
	Unit Unit
	Qty  Qty
}

// Amount writes how much there is, without what it is.
func (g Goods) Amount() string { return g.Unit.Format(g.Qty) }

func (g Goods) String() string { return fmt.Sprintf("%s %s", g.Amount(), g.SKU) }
