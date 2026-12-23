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
	limit  *Money // nil if there is none
}

// owes is negative if it is the shop that owes.
func (s *Shop) owes(c *customer) Money {
	sum := -c.paid
	for _, o := range c.orders {
		if !o.state.owed() {
			continue
		}
		sum += s.bill(o).total
		for _, l := range o.lines {
			sum -= l.refunded
		}
	}
	return sum
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// checkLimit is an error if the customer cannot owe that much more.
func (s *Shop) checkLimit(c *customer, more Money) error {
	if c.limit == nil {
		return nil
	}
	if would := s.owes(c) + more; would > *c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, would, *c.limit)
	}
	return nil
}

func (s *Shop) pay(name string, amount Money) (string, error) {
	c, err := s.customer(name)
	if err != nil {
		return "", err
	}
	c.paid += amount
	return "", nil
}

func (s *Shop) setLimit(name string, limit *Money) (string, error) {
	c, err := s.customer(name)
	if err != nil {
		return "", err
	}
	c.limit = limit
	return "", nil
}

func (s *Shop) showBalance(name string) (string, error) {
	c, err := s.customer(name)
	if err != nil {
		return "", err
	}
	switch owes := s.owes(c); {
	case owes > 0:
		return fmt.Sprintf("%s owes %v\n", name, owes), nil
	case owes < 0:
		return fmt.Sprintf("%s is owed %v\n", name, -owes), nil
	default:
		return fmt.Sprintf("%s owes nothing\n", name), nil
	}
}

func (s *Shop) showCustomers() string {
	var out strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		if line, err := s.showBalance(name); err == nil {
			out.WriteString(line)
		}
	}
	return out.String()
}
