package shop

// place writes nothing if the order is placed, and `order 7 waits for APPLE` if it has to wait. Errors: `no order 7`,
// `order 7 is shipped` (if it is not a draft), `order 7 is empty`, `Ana would owe 30.00, over 20.00` (also when it would wait).
func (s *Shop) place(c Place) (string, error) { panic("part 4") }

// placeWaiting places the orders that wait and now can be, from the one that began first, and gives a line for each:
// `order 7 placed`. It is for after what may leave more of a product free.
func (s *Shop) placeWaiting() string { panic("part 4") }

// cancel writes what placeWaiting gives. Errors: `no order 7`, `order 7 is shipped` (if it is shipped or cancelled),
// `order 7 has returns`.
func (s *Shop) cancel(c Cancel) (string, error) { panic("part 4") }
