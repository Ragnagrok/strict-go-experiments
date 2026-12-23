package shop

// order is the one of that number. Error: "no order 7".
func (s Shop) order(n int) (Order, error) { panic("part 3") }

// withOrder is the shop with o in place of the order of its number, which there is. Nothing else changes: not Waiting, nor Stock.
func (s Shop) withOrder(o Order) Shop { panic("part 3") }

// checkState gives the error "order 7 is placed", with the state it is in, if it is in none of those.
func (o Order) checkState(allowed ...State) error { panic("part 3") }

// line is the index in o.Lines of the line of that SKU, or -1.
func (o Order) line(sku string) int { panic("part 3") }

// do adds an empty draft and, if the customer has no account, an empty one. It writes "order 1". No errors.
func (c NewOrder) do(s Shop) (Shop, string, error) { panic("part 3") }

// do adds a line, or adds to the one of that SKU. It writes nothing.
// Errors: that of order, that of product, that of checkUnit, that of checkState (Draft).
func (c Add) do(s Shop) (Shop, string, error) { panic("part 3") }

// do takes the line away. It writes nothing.
// Errors: that of order, that of checkState (Draft), "order 7 has no APPLE".
func (c Remove) do(s Shop) (Shop, string, error) { panic("part 3") }

// do gives the order that code, or none. It writes nothing.
// Errors: that of order, "no code SPRING" (not for none), that of checkState (Draft).
func (c Use) do(s Shop) (Shop, string, error) { panic("part 3") }

// do writes the order: its lines, "code", "net", each "tax", "total", its parcels (each as Order.parcelText) and a "returned" for
// each line with returns. A draft is written with the terms of today. Error: that of order.
func (c Show) do(s Shop) (Shop, string, error) { panic("part 3") }

// do writes "1 Ana Paz placed 5.00" for each order, or each in that state, by number. No errors.
func (c ListOrders) do(s Shop) (Shop, string, error) { panic("part 3") }
