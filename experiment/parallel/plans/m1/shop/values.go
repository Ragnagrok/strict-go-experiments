package shop

// String is the money as it is written: `0.05`, `1200.00`, and `-1.70` if it is negative.
func (c Cents) String() string { panic("part 2") }

// text is the quantity as it is written: `3`, or with kilo, `2.5 kg`, `3 kg`, `0 kg`.
func (q Qty) text(kilo bool) string { panic("part 2") }

// share is amount * part / whole, rounded to the cent, a half up. None is negative, and whole is not 0. The product of the
// first two may not fit in an int64, and it is right too.
func share(amount Cents, part, whole int64) Cents { panic("part 2") }

// checkQty gives the error `PEN is sold by the unit` if the product is, and q is not whole (3.0 is whole).
func (p *Product) checkQty(q Qty) error { panic("part 2") }
