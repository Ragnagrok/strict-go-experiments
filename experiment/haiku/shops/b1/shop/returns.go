package shop

import "fmt"

// returnLine takes back some of what a sending or shipped order sent. The goods go into the warehouse, where they can
// be sold again. The customer is given back what that part of the line cost them: its cost, with its tax and its
// discount, times the share that has come back, rounded to the cent. What was given back before is taken off, so
// that when all of the line has come back, all of its cost has been given back.
func (s *Shop) returnLine(c Return) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	w := s.warehouseIndex(c.Warehouse)
	if w < 0 {
		return "", fmt.Errorf("no warehouse %s", c.Warehouse)
	}
	if o.state != sending && o.state != shipped {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	i := o.lineOf(c.SKU)
	if i < 0 {
		return "", fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	l := &o.lines[i]
	if err := l.product.checkQty(c.Qty); err != nil {
		return "", err
	}
	if c.Qty > l.sent()-l.returned {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	row := s.billOf(o).rows[i]
	cost := row.net() + row.tax()
	due := shareOf(cost, l.returned+c.Qty, row.qty)
	refund := due - l.given
	l.returned += c.Qty
	l.given = due
	l.product.stock[w].onHand += c.Qty
	return fmt.Sprintf("refund %s\n", formatAmount(refund)), nil
}
