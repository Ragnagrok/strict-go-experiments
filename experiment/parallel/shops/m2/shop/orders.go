package shop

import (
	"fmt"
	"slices"
)

// addOrder writes `order 1`, and makes the customer if they are new. It has no errors.
func (s *Shop) addOrder(c AddOrder) (string, error) {
	o := &order{number: len(s.orders) + 1, customer: c.Customer, state: draft}
	s.orders = append(s.orders, o)
	owner, ok := s.customers[c.Customer]
	if !ok {
		owner = &customer{}
		s.customers[c.Customer] = owner
	}
	owner.orders = append(owner.orders, o)
	return fmt.Sprintf("order %d\n", o.number), nil
}

// addLine writes nothing. Errors: `no order 7`, `no product APPLE`, `PEN is sold by the unit`, `order 7 is placed` (if it is
// not a draft).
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
	if o.state != draft {
		return "", o.stateError()
	}
	if l, err := o.findLine(c.SKU); err == nil {
		l.qty += c.Qty
	} else {
		o.lines = append(o.lines, &line{sku: c.SKU, qty: c.Qty})
	}
	return "", nil
}

// removeLine writes nothing. Errors: `no order 7`, `order 7 is placed` (if it is not a draft), `order 7 has no APPLE`.
func (s *Shop) removeLine(c RemoveLine) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if o.state != draft {
		return "", o.stateError()
	}
	if _, err := o.findLine(c.SKU); err != nil {
		return "", err
	}
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.sku == c.SKU })
	return "", nil
}

// useCode writes nothing. Errors: `no order 7`, `no code SPRING`, `order 7 is placed` (if it is not a draft).
func (s *Shop) useCode(c UseCode) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if c.Code != "" {
		if _, ok := s.codes[c.Code]; !ok {
			return "", fmt.Errorf("no code %s", c.Code)
		}
	}
	if o.state != draft {
		return "", o.stateError()
	}
	o.code = c.Code
	return "", nil
}

// findOrder has the error `no order 7`.
func (s *Shop) findOrder(number int) (*order, error) {
	if number < 1 || number > len(s.orders) {
		return nil, fmt.Errorf("no order %d", number)
	}
	return s.orders[number-1], nil
}

// stateError is always an error: `order 7 is placed`, with the state that it is in.
func (o *order) stateError() error {
	return fmt.Errorf("order %d is %s", o.number, o.state)
}

// findLine is the line of a product. Its error is `order 7 has no APPLE`.
func (o *order) findLine(sku string) (*line, error) {
	for _, l := range o.lines {
		if l.sku == sku {
			return l, nil
		}
	}
	return nil, fmt.Errorf("order %d has no %s", o.number, sku)
}
