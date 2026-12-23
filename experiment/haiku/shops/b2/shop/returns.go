package shop

import (
	"fmt"
	"slices"
)

// returned is what has come back of one SKU in an order: how many units, and what was given back for
// them in all, in cents.
type returned struct {
	sku   string
	qty   quantity
	given int
}

// returnOf is what has come back of a SKU in the order: nothing when none has.
func (o *order) returnOf(sku string) returned {
	for _, r := range o.returns {
		if r.sku == sku {
			return r
		}
	}
	return returned{sku: sku, qty: 0, given: 0}
}

// setReturn records what has come back of a SKU.
func (o *order) setReturn(r returned) {
	j := slices.IndexFunc(o.returns, func(x returned) bool { return x.sku == r.sku })
	if j < 0 {
		o.returns = append(o.returns, r)
		return
	}
	o.returns[j] = r
}

// givenBack is what has been given back for all the returns of the order.
func (o *order) givenBack() int {
	n := 0
	for _, r := range o.returns {
		n += r.given
	}
	return n
}

// hasReturns says whether anything of the order has come back.
func (o *order) hasReturns() bool {
	return len(o.returns) > 0
}

// share is c * x / n, rounded to the cent, a half up. Here c and x are nothing or more, and n is above 0.
func share(c int, x, n quantity) int {
	return mulDiv(c, int(x), int(n))
}

// returnLine takes back some of a SKU that was sent, into a warehouse, and says what is given back for
// it: the share of the line's cost that all that has come back of it comes to, less what was given back
// before. It is only for an order that is sending or shipped.
func (s *Shop) returnLine(c Return) (string, error) {
	i, err := s.index(c.Order)
	if err != nil {
		return "", err
	}
	if !s.hasWarehouse(c.Warehouse) {
		return "", fmt.Errorf("no warehouse %s", c.Warehouse)
	}
	o := &s.orders[i]
	if o.state != sending && o.state != shipped {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	j := slices.IndexFunc(o.lines, func(l line) bool { return l.sku == c.SKU })
	if j < 0 {
		return "", fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return "", err
	}
	back := o.returnOf(c.SKU)
	sent := o.lines[j].qty - o.heldFor(c.SKU)
	if back.qty+c.Qty > sent {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	cost := s.billOf(*o).lines[j]
	total := share(cost.net+cost.tax(), back.qty+c.Qty, o.lines[j].qty)
	o.setReturn(returned{sku: c.SKU, qty: back.qty + c.Qty, given: total})
	s.adjust(c.SKU, c.Warehouse, c.Qty, 0)
	return fmt.Sprintf("refund %s\n", money(total-back.given)), nil
}
