package shop

// addOrder writes `order 1`, and makes the customer if they are new. It has no errors.
func (s *Shop) addOrder(c AddOrder) (string, error) { panic("part 3") }

// addLine writes nothing. Errors: `no order 7`, `no product APPLE`, `PEN is sold by the unit`, `order 7 is placed` (if it is
// not a draft).
func (s *Shop) addLine(c AddLine) (string, error) { panic("part 3") }

// removeLine writes nothing. Errors: `no order 7`, `order 7 is placed` (if it is not a draft), `order 7 has no APPLE`.
func (s *Shop) removeLine(c RemoveLine) (string, error) { panic("part 3") }

// useCode writes nothing. Errors: `no order 7`, `no code SPRING`, `order 7 is placed` (if it is not a draft).
func (s *Shop) useCode(c UseCode) (string, error) { panic("part 3") }

// findOrder has the error `no order 7`.
func (s *Shop) findOrder(number int) (*order, error) { panic("part 3") }

// stateError is always an error: `order 7 is placed`, with the state that it is in.
func (o *order) stateError() error { panic("part 3") }

// findLine is the line of a product. Its error is `order 7 has no APPLE`.
func (o *order) findLine(sku string) (*line, error) { panic("part 3") }
