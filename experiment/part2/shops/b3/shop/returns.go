package shop

import (
	"fmt"
	"slices"
)

// sent is how many have left, also those that came back. It is for the lines
// of an order that is sending or shipped.
func (l *line) sent() Quantity {
	sent := l.qty
	for _, left := range l.reserved {
		sent -= left
	}
	return sent
}

// refundedFor is what has been given back for the line at that index: the part
// of what it cost, with its tax and its discount, of those that came back.
func (o *order) refundedFor(i int) Money {
	l := o.lines[i]
	if l.returned == 0 {
		return 0
	}
	return o.agreed.lines[i].total().part(l.returned, l.qty)
}

func (o *order) refunded() Money {
	sum := Money(0)
	for i := range o.lines {
		sum += o.refundedFor(i)
	}
	return sum
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 })
}

func (s *Shop) returnSent(c Return) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.To); err != nil {
		return "", err
	}
	if o.state != Sending && o.state != Shipped {
		return "", o.wrongState()
	}
	i, err := o.findLine(c.SKU)
	if err != nil {
		return "", err
	}
	l := o.lines[i]
	if err := l.product.checkQuantity(c.Qty); err != nil {
		return "", err
	}
	if l.sent()-l.returned < c.Qty {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	before := o.refundedFor(i)
	l.returned += c.Qty
	l.product.arrive(c.To, c.Qty)
	return fmt.Sprintf("refund %v\n", o.refundedFor(i)-before) + s.placeWaiting(), nil
}
