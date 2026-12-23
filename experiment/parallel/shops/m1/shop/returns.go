package shop

import "fmt"

// returnGoods writes `refund 3.21`, and does not look at the orders that wait. Errors: `no order 7`, `no warehouse SOUTH`,
// `order 7 is placed` (if it is neither Sending nor Shipped), `order 7 has no APPLE`, that of checkQty,
// `not enough APPLE was sent`.
func (s *Shop) returnGoods(c Return) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	w, err := s.findWarehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if o.State != Sending && o.State != Shipped {
		return "", fmt.Errorf("order %d is %s", o.Number, o.State)
	}
	l := o.line(c.SKU)
	if l == nil {
		return "", fmt.Errorf("order %d has no %s", o.Number, c.SKU)
	}
	if err := s.Products[c.SKU].checkQty(c.Qty); err != nil {
		return "", err
	}
	if l.Returned+c.Qty > l.Sent {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}

	var paid Cents
	for i, counted := range s.bill(o).Lines {
		if o.Lines[i] == l {
			paid = counted.Net + counted.Tax
		}
	}
	l.Returned += c.Qty
	refund := share(paid, int64(l.Returned), int64(l.Qty)) - l.Refunded
	l.Refunded += refund
	shelf := w.Shelves[c.SKU]
	shelf.There += c.Qty
	w.Shelves[c.SKU] = shelf
	return fmt.Sprintf("refund %s\n", refund), nil
}
