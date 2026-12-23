package shop

// String is as an AMOUNT: 1200.00, 0.05. m is not negative: who calls writes the sign.
func (m Money) String() string { panic("part 1") }

// text is with no decimals that say nothing, and " kg" after it if it is by the kilo: "2.5 kg", "3 kg", "0 kg"; "3", "0".
func (q Qty) text(kilo bool) string { panic("part 1") }
