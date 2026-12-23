package shop

// returnLine writes `refund 3.21`, and then what placeWaiting gives. Errors: `no order 7`, `no warehouse SOUTH`,
// `order 7 is placed` (if it is neither sending nor shipped), `order 7 has no APPLE`, `PEN is sold by the unit`,
// `not enough APPLE was sent`.
func (s *Shop) returnLine(c Return) (string, error) { panic("part 4") }
