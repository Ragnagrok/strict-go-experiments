package shop

// bill is what the order costs now, and changes nothing. If it is a draft, with the products, the bulk prices and the code
// of today; if not, with the terms of its lines and the discount that freeze left in it, on the quantities that it has now.
func (s *Shop) bill(o *order) bill { panic("part 3") }

// freeze leaves in a draft what it has today: the terms of each line and the discount of its code, if it has one. Whoever
// calls it changes the state after.
func (s *Shop) freeze(o *order) { panic("part 3") }

// mulDiv is a * b / c, rounded, a half up. None is negative, and c is not 0. a * b may be over 64 bits, but not the result.
func mulDiv(a, b, c int64) int64 { panic("part 3") }
