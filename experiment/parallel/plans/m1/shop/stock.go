package shop

// addWarehouse writes nothing. Error: `warehouse SOUTH exists`.
func (s *Shop) addWarehouse(c AddWarehouse) (string, error) { panic("part 3") }

// receive writes nothing, and does not look at the orders that wait. Errors: `no product APPLE`, `no warehouse SOUTH`, that of
// checkQty.
func (s *Shop) receive(c Receive) (string, error) { panic("part 3") }

// move writes nothing. Errors: `no product APPLE`, `no warehouse SOUTH` (From first), that of checkQty,
// `not enough APPLE in SOUTH`, if what is free in From is less.
func (s *Shop) move(c Move) (string, error) { panic("part 3") }

// listStock writes what `stock` does. It has no errors.
func (s *Shop) listStock(ListStock) (string, error) { panic("part 3") }
