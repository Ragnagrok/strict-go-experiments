package shop

// priced gives a Draft with the Name, the Price (that of bulk if the line reaches one) and the Tax of its lines, and its whole Code, as they
// are today in the shop. It stays a Draft. An order in any other state is given as it is.
func priced(s Shop, o Order) Order { panic("part 4") }

// bill counts an order that is already priced, in any state, by the Quantity of its lines.
func bill(o Order) Bill { panic("part 4") }

// refundOf gives all that is given back for the line o.Lines[i] when `returned` of it, in all, has come back: that part of its net and
// its tax, rounded to the cent, a half up. It does not take away what was given back before.
func refundOf(o Order, i int, returned Quantity) Money { panic("part 4") }
