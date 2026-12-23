package shop

// New is a shop with nothing but the warehouse MAIN, and none of its maps nil.
func New() *Shop { panic("part 2") }

// setProduct writes nothing. A product that there is keeps its bulk. Errors: `APPLE is sold by the kilo` or
// `PEN is sold by the unit`, if it was sold in the other way.
func (s *Shop) setProduct(c SetProduct) (string, error) { panic("part 2") }

// setBulk writes nothing. Errors: `no product APPLE`, `PEN is sold by the unit`.
func (s *Shop) setBulk(c SetBulk) (string, error) { panic("part 2") }

// setCode writes nothing. Error: `no product APPLE`, for the first that there is not.
func (s *Shop) setCode(c SetCode) (string, error) { panic("part 2") }

// findProduct has the error `no product APPLE`.
func (s *Shop) findProduct(sku string) (*product, error) { panic("part 2") }

// checkQty has the error `PEN is sold by the unit`, if it is and q is not whole.
func (p *product) checkQty(q Qty) error { panic("part 2") }
