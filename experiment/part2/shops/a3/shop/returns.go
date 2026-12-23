package shop

import (
	"fmt"
	"strings"
)

// returned is all that came back of a line of an order, and all that was given back for it.
type returned struct {
	qty    measure
	refund money
}

// refunded is all that was given back for the order.
func (o *order) refunded() money {
	var sum money
	for _, r := range o.returns {
		sum += r.refund
	}
	return sum
}

// writeReturns writes a line for each product with returns.
func (o *order) writeReturns() string {
	var b strings.Builder
	for _, l := range o.lines {
		if r, ok := o.returns[l.sku]; ok {
			fmt.Fprintf(&b, "returned %v %v\n", line{sku: l.sku, unit: l.unit, qty: r.qty}, r.refund)
		}
	}
	return b.String()
}

func (c bringBack) do(s *Shop) (string, error) {
	if _, err := s.findOrder(c.order); err != nil {
		return "", err
	}
	// The warehouse goes before the state of the order.
	w, err := s.findWarehouse(c.to)
	if err != nil {
		return "", err
	}
	o, err := s.findOrderIn(c.order, sending, shipped)
	if err != nil {
		return "", err
	}
	i := o.lineOf(c.sku)
	if i < 0 {
		return "", o.errNo(c.sku)
	}
	if err := o.lines[i].unit.check(c.sku, c.qty); err != nil {
		return "", err
	}
	before := o.returns[c.sku]
	qty := before.qty + c.qty
	if qty > o.qtySent()[c.sku] {
		return "", fmt.Errorf("not enough %s was sent", c.sku)
	}
	// What is given back is counted on all that has come back, so that the cents of the roundings do not add up.
	// The lines of the bill are those of the order.
	now := returned{qty: qty, refund: o.fixed.lines[i].totalOf(qty)}
	o.returns[c.sku] = now
	w.change(c.sku, quantity{have: c.qty, reserved: 0})
	return fmt.Sprintf("refund %v\n", now.refund-before.refund) + s.placeWaiting(), nil
}
