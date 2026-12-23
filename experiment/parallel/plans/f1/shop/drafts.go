package shop

// The commands on an order while it is a draft. Each gives the shop after it or, with an error, the same that it received. The errors
// are tried in the order in which they are listed.

// newOrder adds a draft with no lines and no code. Its event is OrderMade.
func newOrder(s Shop, c NewOrder) (Shop, []Event) { panic("part 2") }

// addLine adds the line, or adds to the one of that SKU. Errors: noOrder, noProduct, soldByUnit, orderIs if it is not a Draft.
func addLine(s Shop, c AddLine) (Shop, error) { panic("part 2") }

// removeLine takes the line away. Errors: noOrder, orderIs if it is not a Draft, orderHasNo.
func removeLine(s Shop, c RemoveLine) (Shop, error) { panic("part 2") }

// useCode sets the Code of the order to one with only its Name, or to Code{} for none. Errors: noOrder, noCode, orderIs if it is not a
// Draft.
func useCode(s Shop, c UseCode) (Shop, error) { panic("part 2") }
