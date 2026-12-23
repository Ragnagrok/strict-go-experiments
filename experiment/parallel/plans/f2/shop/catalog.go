package shop

// product is the one of that SKU. Error: "no product APPLE".
func (s Shop) product(sku string) (Product, error) { panic("part 2") }

// checkWarehouse gives the error "no warehouse SOUTH" if there is not that one.
func (s Shop) checkWarehouse(name string) error { panic("part 2") }

// checkUnit gives the error "PEN is sold by the unit" if kilo is false and q is not whole.
func checkUnit(sku string, kilo bool, q Qty) error { panic("part 2") }

// do makes the product or changes its name, price and tax; its Bulk stays. It writes nothing.
// Error, if there is one that is sold the other way, saying how it is: "APPLE is sold by the kilo" or "PEN is sold by the unit".
func (c SetProduct) do(s Shop) (Shop, string, error) { panic("part 2") }

// do sets the price from that quantity, in place of the one of the same From. It writes nothing.
// Errors: that of product, that of checkUnit.
func (c SetBulk) do(s Shop) (Shop, string, error) { panic("part 2") }

// do sets the code, in place of the one of the same name. It writes nothing.
// Error: that of product, for the first of its SKUs that there is not.
func (c SetCode) do(s Shop) (Shop, string, error) { panic("part 2") }

// do adds the warehouse, the last. It writes nothing. Error: "warehouse SOUTH exists".
func (c NewWarehouse) do(s Shop) (Shop, string, error) { panic("part 2") }
