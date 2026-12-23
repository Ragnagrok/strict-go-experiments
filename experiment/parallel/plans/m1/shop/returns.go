package shop

// returnGoods writes `refund 3.21`, and does not look at the orders that wait. Errors: `no order 7`, `no warehouse SOUTH`,
// `order 7 is placed` (if it is neither Sending nor Shipped), `order 7 has no APPLE`, that of checkQty,
// `not enough APPLE was sent`.
func (s *Shop) returnGoods(c Return) (string, error) { panic("part 4") }
