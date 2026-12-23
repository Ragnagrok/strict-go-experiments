package shop

// today is a draft with the terms that products, bulk prices and codes have now. An order that is not a draft is given as it is.
// To fix the terms of a draft is to keep what this gives, with another State.
func (s Shop) today(o Order) Order { panic("part 3") }

// bill counts what the order costs from its terms, for the quantities its lines have now. A draft has to come from Shop.today.
// Returns do not change it.
func (o Order) bill() Bill { panic("part 3") }

// refund is all that has to have been given back for the line at that index when returned of it, in all, has come back: what was paid
// for the line * returned / its Qty, rounded to the cent, a half up. It does not look at Returned nor Refunded.
// The product before the division may not fit in 64 bits.
func (o Order) refund(line int, returned Qty) Money { panic("part 3") }
