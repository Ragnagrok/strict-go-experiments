package shop

// newShop gives a shop with the warehouse Main and nothing else. None of its maps is nil.
func newShop() Shop { panic("part 2") }

// findOrder gives the order n. Error: noOrder.
func findOrder(s Shop, n int) (Order, error) { panic("part 2") }

// withOrder gives the shop with o in the place of its order n, which exists.
func withOrder(s Shop, n int, o Order) Shop { panic("part 2") }

// checkWarehouse gives the error noWarehouse if there is no such warehouse, and nil if there is.
func checkWarehouse(s Shop, warehouse string) error { panic("part 2") }

// checkQuantity gives the error soldByUnit if q is not whole and the product, by what kilo says, is sold by the unit, and nil if not.
func checkQuantity(sku string, kilo bool, q Quantity) error { panic("part 2") }
