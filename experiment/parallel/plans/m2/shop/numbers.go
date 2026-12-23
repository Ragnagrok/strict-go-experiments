package shop

// String is as in 1200.05, with no sign: m is not negative.
func (m Money) String() string { panic("part 1") }

// text is the quantity as it is written before a SKU or in the stock: `2`, or `2.5 kg` if it is by the kilo, with no
// decimals that say nothing.
func (q Qty) text(kg bool) string { panic("part 1") }
