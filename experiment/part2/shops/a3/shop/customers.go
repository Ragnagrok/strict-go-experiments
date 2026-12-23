package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// customer is who has an order, whatever its state.
type customer struct {
	name   string
	orders []*order // by number
	paid   money
	limit  *money // the most that they may owe, or nil if there is no limit
}

// owes is negative when it is the shop that owes them.
func (c *customer) owes() money {
	sum := -c.paid
	for _, o := range c.orders {
		sum += o.owed()
	}
	return sum
}

// checkLimit gives an error if they may not owe that much more.
func (c *customer) checkLimit(more money) error {
	if would := c.owes() + more; c.limit != nil && would > *c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, would, *c.limit)
	}
	return nil
}

func (c *customer) balance() string {
	switch owes := c.owes(); {
	case owes > 0:
		return fmt.Sprintf("%s owes %v\n", c.name, owes)
	case owes < 0:
		return fmt.Sprintf("%s is owed %v\n", c.name, -owes)
	default:
		return fmt.Sprintf("%s owes nothing\n", c.name)
	}
}

func (s *Shop) findCustomer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// customerNamed is the one there is, or else a new one.
func (s *Shop) customerNamed(name string) *customer {
	c, ok := s.customers[name]
	if !ok {
		c = &customer{name: name, orders: nil, paid: 0, limit: nil}
		s.customers[name] = c
	}
	return c
}

func (c pay) do(s *Shop) (string, error) {
	who, err := s.findCustomer(c.customer)
	if err != nil {
		return "", err
	}
	who.paid += c.amount
	return "", nil
}

func (c setLimit) do(s *Shop) (string, error) {
	who, err := s.findCustomer(c.customer)
	if err != nil {
		return "", err
	}
	who.limit = c.limit
	return "", nil
}

func (c showBalance) do(s *Shop) (string, error) {
	who, err := s.findCustomer(c.customer)
	if err != nil {
		return "", err
	}
	return who.balance(), nil
}

func (listCustomers) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(s.customers[name].balance())
	}
	return b.String(), nil
}
