package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// customer is who has an order.
type customer struct {
	name   string
	orders []*order
	paid   Money
	limit  *Money // nil for none
}

// owes is negative if it is the shop that owes.
func (c *customer) owes() Money {
	sum := -c.paid
	for _, o := range c.orders {
		if !o.state.owed() {
			continue
		}
		sum += o.bill().total
		for _, l := range o.lines {
			sum -= l.refunded
		}
	}
	return sum
}

// checkLimit is for an order that is not owed yet.
func (c *customer) checkLimit(o *order) error {
	if c.limit == nil {
		return nil
	}
	if would := c.owes() + o.bill().total; would > *c.limit {
		return fmt.Errorf("%s would owe %s, over %s", c.name, would, *c.limit)
	}
	return nil
}

func (c *customer) balance() string {
	switch owes := c.owes(); {
	case owes > 0:
		return fmt.Sprintf("%s owes %s\n", c.name, owes)
	case owes < 0:
		return fmt.Sprintf("%s is owed %s\n", c.name, -owes)
	default:
		return fmt.Sprintf("%s owes nothing\n", c.name)
	}
}

func (s *Shop) customer(name string) (*customer, error) {
	if c, ok := s.customers[name]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("no customer %s", name)
}

func (c pay) do(s *Shop) (string, error) {
	who, err := s.customer(c.customer)
	if err != nil {
		return "", err
	}
	who.paid += c.amount
	return "", nil
}

func (c setLimit) do(s *Shop) (string, error) {
	who, err := s.customer(c.customer)
	if err != nil {
		return "", err
	}
	who.limit = c.limit
	return "", nil
}

func (c balance) do(s *Shop) (string, error) {
	who, err := s.customer(c.customer)
	if err != nil {
		return "", err
	}
	return who.balance(), nil
}

func (listCustomers) do(s *Shop) (string, error) {
	var out strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		out.WriteString(s.customers[name].balance())
	}
	return out.String(), nil
}
