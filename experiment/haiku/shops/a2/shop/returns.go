package shop

import (
	"fmt"
	"slices"
	"strings"
)

// giveBack takes Qty of a line of an order back into a warehouse, and says what is refunded for them: the cost of the
// line, in proportion to what has come back by now, less what was given back before.
func (s *Shop) giveBack(c Return) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if err := s.findWarehouse(c.Warehouse); err != nil {
		return "", err
	}
	if o.state != sending && o.state != shipped {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	i := o.lineOf(c.SKU)
	if i < 0 {
		return "", fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return "", err
	}
	l := o.lines[i]
	if l.returned+c.Qty > l.qty-l.reservedTotal() {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	returned := l.returned + c.Qty
	given := timesHalfUp(s.billOf(o).lines[i].cost(), returned, l.qty)
	refund := given - l.refunded
	l.returned, l.refunded = returned, given
	s.products[c.SKU].onHand[c.Warehouse] += c.Qty
	return fmt.Sprintf("refund %s\n", money(refund)), nil
}

// hasReturns says whether any of the order has come back.
func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 })
}

// returnedLines has a line for each product with returns: how many came back, and what was given back for them.
func (s *Shop) returnedLines(o *order) string {
	var b strings.Builder
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&b, "returned %s %s %s\n", s.qtyText(l.sku, l.returned), l.sku, money(l.refunded))
		}
	}
	return b.String()
}
