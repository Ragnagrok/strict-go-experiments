package shop

import "shop/internal/amount"

// Movement is some of a product that came into a warehouse or, below 0, left it.
type Movement struct {
	Quantity  amount.Quantity
	Warehouse Warehouse
	Cause     Cause
}

// Cause is why some of a product came or left.
type Cause interface{ isCause() }

// The causes there are.
type (
	Received struct{}
	Moved    struct{}
	Sent     struct{ Order OrderNumber }
	Returned struct{ Order OrderNumber }
	Arrived  struct{ Purchase PurchaseNumber }
)

func (Received) isCause() {}
func (Moved) isCause()    {}
func (Sent) isCause()     {}
func (Returned) isCause() {}
func (Arrived) isCause()  {}

// History is all that came and left of a product, from the first.
type History struct {
	Measure   Measure
	Movements []Movement
}
