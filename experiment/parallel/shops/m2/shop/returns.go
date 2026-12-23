package shop

import (
	"fmt"
	"slices"
)

// returnLine writes `refund 3.21`, and then what placeWaiting gives. Errors: `no order 7`, `no warehouse SOUTH`,
// `order 7 is placed` (if it is neither sending nor shipped), `order 7 has no APPLE`, `PEN is sold by the unit`,
// `not enough APPLE was sent`.
func (s *Shop) returnLine(c Return) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if _, err := s.findWarehouse(c.Warehouse); err != nil {
		return "", err
	}
	if o.state != sending && o.state != shipped {
		return "", o.stateError()
	}
	l, err := o.findLine(c.SKU)
	if err != nil {
		return "", err
	}
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	if l.returned+c.Qty > l.sent {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	paid := s.bill(o).lines[slices.Index(o.lines, l)]
	l.returned += c.Qty
	all := Money(mulDiv(int64(paid.net+paid.tax), int64(l.returned), int64(l.qty)))
	refund := all - l.refunded
	l.refunded = all
	s.change(c.SKU, c.Warehouse, c.Qty, 0)
	return fmt.Sprintf("refund %s\n", refund) + s.placeWaiting(), nil
}
