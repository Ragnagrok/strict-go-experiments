package shop

import (
	"fmt"
	"slices"
)

// Return takes back to a warehouse some of what an order sent. It returns what
// is given back for it, and the orders that were waiting and are now placed.
func (s *Shop) Return(n OrderNumber, sku SKU, qty Qty, w WarehouseName) (Money, []OrderNumber, error) {
	o, err := s.order(n)
	if err != nil {
		return 0, nil, err
	}
	if err := s.checkWarehouse(w); err != nil {
		return 0, nil, err
	}
	if !o.state.hasSent() {
		return 0, nil, o.is()
	}
	i := o.index(sku)
	if i < 0 {
		return 0, nil, o.hasNo(sku)
	}
	l := o.lines[i]
	if err := l.product.checkQty(qty); err != nil {
		return 0, nil, err
	}
	if l.returned+qty > l.sent {
		return 0, nil, fmt.Errorf("not enough %s was sent", sku)
	}

	paid := o.fixed.bill(o.lines).Lines[i].paid()
	l.returned += qty
	refund := paid.share(l.returned, l.qty) - l.refunded
	l.refunded += refund
	l.product.change(w, qty, Cause{"return", int(n)})
	return refund, s.placeWaiting(), nil
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 })
}
