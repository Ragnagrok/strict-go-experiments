package shop

import (
	"fmt"
	"slices"
)

// sent is how much of a line has left the shop: what it has not reserved for sending.
func (l *line) sent() Qty { return l.qty - l.reserved() }

// given is what was given back for the returns of an order.
func (o *order) given() Money {
	var n Money
	for _, l := range o.lines {
		n += l.refunded
	}
	return n
}

// hasReturns says whether anything of the order came back.
func (o *order) hasReturns() bool {
	for _, l := range o.lines {
		if l.returned > 0 {
			return true
		}
	}
	return false
}

// returnLine takes back qty of a line of a sending or shipped order, into warehouse w. What is given back for all that
// came back of the line is its cost with its tax and discount, pro rata by quantity, so the refund is that less what
// was given back before. It writes the refund.
func (s *Shop) returnLine(n int, sku string, qty Qty, w string) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	if err := s.findWarehouse(w); err != nil {
		return "", err
	}
	if o.state != Sending && o.state != Shipped {
		return "", stateError(n, o.state)
	}
	i := slices.IndexFunc(o.lines, func(l *line) bool { return l.sku == sku })
	if i < 0 {
		return "", fmt.Errorf("order %d has no %s", n, sku)
	}
	p := s.products[sku]
	if err := p.checkQty(sku, qty); err != nil {
		return "", err
	}
	l := o.lines[i]
	if qty > l.sent()-l.returned {
		return "", fmt.Errorf("not enough %s was sent", sku)
	}
	back := l.returned + qty
	refunded := roundDivide(s.billOf(o).lineTotal[i], int(back), int(l.qty))
	refund := refunded - l.refunded
	p.stock[w] += qty
	l.returned, l.refunded = back, refunded
	return fmt.Sprintf("refund %s\n", refund), nil
}
