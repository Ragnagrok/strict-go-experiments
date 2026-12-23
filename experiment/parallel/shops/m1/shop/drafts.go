package shop

import (
	"fmt"
	"slices"
)

// newOrder writes `order 1`. The customer is added to Customers if they are not there.
func (s *Shop) newOrder(c NewOrder) (string, error) {
	if _, ok := s.Customers[c.Customer]; !ok {
		s.Customers[c.Customer] = &Customer{Name: c.Customer}
	}
	o := &Order{Number: len(s.Orders) + 1, Customer: c.Customer, State: Draft}
	s.Orders = append(s.Orders, o)
	return fmt.Sprintf("order %d\n", o.Number), nil
}

// addLine writes nothing. Errors: `no order 7`, `no product APPLE`, that of checkQty, `order 7 is placed`.
func (s *Shop) addLine(c AddLine) (string, error) {
	o, err := s.findOrder(c.Order)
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
	if err := o.checkDraft(); err != nil {
		return "", err
	}
	if l := o.line(c.SKU); l != nil {
		l.Qty += c.Qty
	} else {
		o.Lines = append(o.Lines, &Line{SKU: c.SKU, Qty: c.Qty})
	}
	return "", nil
}

// removeLine writes nothing. Errors: `no order 7`, `order 7 is placed`, `order 7 has no APPLE`.
func (s *Shop) removeLine(c RemoveLine) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if err := o.checkDraft(); err != nil {
		return "", err
	}
	i := slices.IndexFunc(o.Lines, func(l *Line) bool { return l.SKU == c.SKU })
	if i < 0 {
		return "", fmt.Errorf("order %d has no %s", o.Number, c.SKU)
	}
	o.Lines = slices.Delete(o.Lines, i, i+1)
	return "", nil
}

// useCode writes nothing. Errors: `no order 7`, `no code SPRING`, `order 7 is placed`.
func (s *Shop) useCode(c UseCode) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if _, ok := s.Codes[c.Code]; !ok && c.Code != "" {
		return "", fmt.Errorf("no code %s", c.Code)
	}
	if err := o.checkDraft(); err != nil {
		return "", err
	}
	o.Code = c.Code
	return "", nil
}

// checkDraft gives the error `order 7 is placed` if the order is no longer a draft.
func (o *Order) checkDraft() error {
	if o.State != Draft {
		return fmt.Errorf("order %d is %s", o.Number, o.State)
	}
	return nil
}
