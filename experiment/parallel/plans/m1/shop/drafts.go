package shop

// newOrder writes `order 1`. The customer is added to Customers if they are not there.
func (s *Shop) newOrder(c NewOrder) (string, error) { panic("part 2") }

// addLine writes nothing. Errors: `no order 7`, `no product APPLE`, that of checkQty, `order 7 is placed`.
func (s *Shop) addLine(c AddLine) (string, error) { panic("part 2") }

// removeLine writes nothing. Errors: `no order 7`, `order 7 is placed`, `order 7 has no APPLE`.
func (s *Shop) removeLine(c RemoveLine) (string, error) { panic("part 2") }

// useCode writes nothing. Errors: `no order 7`, `no code SPRING`, `order 7 is placed`.
func (s *Shop) useCode(c UseCode) (string, error) { panic("part 2") }
