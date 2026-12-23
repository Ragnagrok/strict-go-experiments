package shop

// addWarehouse writes nothing. Error: `warehouse SOUTH exists`.
func (s *Shop) addWarehouse(c AddWarehouse) (string, error) { panic("part 2") }

// receive writes what placeWaiting gives. Errors: `no product APPLE`, `no warehouse SOUTH`, `PEN is sold by the unit`.
func (s *Shop) receive(c Receive) (string, error) { panic("part 2") }

// move writes nothing. Errors: `no product APPLE`, `no warehouse SOUTH` (From, then To), `PEN is sold by the unit`,
// `not enough APPLE in SOUTH`, if From has not that many free. From and To may be the same.
func (s *Shop) move(c Move) (string, error) { panic("part 2") }

// listStock writes the answer of `stock`. It has no errors.
func (s *Shop) listStock() (string, error) { panic("part 2") }

// findWarehouse has the error `no warehouse SOUTH`.
func (s *Shop) findWarehouse(name string) (*warehouse, error) { panic("part 2") }

// free is how much of a product is not reserved, in all the warehouses together.
func (s *Shop) free(sku string) Qty { panic("part 2") }

// reserve reserves q of a product for a line of an order: all in the first warehouse that has it free, or else what each
// has free, in their order, until it is enough. It gives how much in each warehouse, by its name, only those with some.
// There has to be enough: free(sku) >= q.
func (s *Shop) reserve(sku string, q Qty) map[string]Qty { panic("part 2") }

// change adds to what the warehouse has of a product, and to what it has reserved; both may be negative. What arrives is
// (q, 0), what is no longer reserved (0, -q), and what was reserved and leaves (-q, -q). The warehouse has to be there.
func (s *Shop) change(sku, warehouse string, has, reserved Qty) { panic("part 2") }
