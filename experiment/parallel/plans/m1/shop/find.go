package shop

// findProduct has the error `no product APPLE`.
func (s *Shop) findProduct(sku string) (*Product, error) { panic("part 4") }

// findWarehouse has the error `no warehouse SOUTH`.
func (s *Shop) findWarehouse(name string) (*Warehouse, error) { panic("part 4") }

// findOrder has the error `no order 7`.
func (s *Shop) findOrder(number int) (*Order, error) { panic("part 4") }

// findCustomer has the error `no customer Ana`.
func (s *Shop) findCustomer(name string) (*Customer, error) { panic("part 4") }

// line is that of the SKU, or nil if the order has none.
func (o *Order) line(sku string) *Line { panic("part 4") }
