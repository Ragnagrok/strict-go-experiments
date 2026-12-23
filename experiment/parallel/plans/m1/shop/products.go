package shop

// setProduct writes nothing. A product that there is keeps its Bulk. Errors, if it was sold the other way:
// `APPLE is sold by the kilo`, `PEN is sold by the unit`.
func (s *Shop) setProduct(c SetProduct) (string, error) { panic("part 2") }

// setBulk writes nothing. Errors: `no product APPLE`, that of checkQty.
func (s *Shop) setBulk(c SetBulk) (string, error) { panic("part 2") }

// setCode writes nothing. Error: `no product APPLE`, the first that there is not.
func (s *Shop) setCode(c SetCode) (string, error) { panic("part 2") }
