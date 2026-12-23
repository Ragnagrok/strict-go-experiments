package shop

import "fmt"

// customer is who has an order, whatever its state.
type customer struct {
	name    string
	orders  []*order
	paid    Money
	limited bool
	limit   Money // the most that they may owe, if it is limited
}

// owes is negative if it is the shop that owes them.
func (c *customer) owes() Money {
	sum := -c.paid
	for _, o := range c.orders {
		sum += o.owed()
	}
	return sum
}

// checkLimit is for an order more, of that total.
func (c *customer) checkLimit(total Money) error {
	if owed := c.owes() + total; c.limited && owed > c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, owed, c.limit)
	}
	return nil
}

// owed is what the order adds to what its customer owes.
func (o *order) owed() Money {
	switch o.state {
	case Waiting, Placed, Sending, Shipped:
		return o.agreed.total() - o.refunded()
	case Draft, Cancelled:
		return 0
	default:
		panic(fmt.Sprintf("no such state: %s", o.state))
	}
}

func (s *Shop) findCustomer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// customerFor is the one of that name, a new one if there is none.
func (s *Shop) customerFor(name string) *customer {
	if c, ok := s.customers[name]; ok {
		return c
	}
	c := &customer{name: name, orders: nil, paid: 0, limited: false, limit: 0}
	s.customers[name] = c
	return c
}

func (s *Shop) pay(c Pay) error {
	who, err := s.findCustomer(c.Customer)
	if err != nil {
		return err
	}
	who.paid += c.Amount
	return nil
}

func (s *Shop) setLimit(c SetLimit) error {
	who, err := s.findCustomer(c.Customer)
	if err != nil {
		return err
	}
	who.limited, who.limit = true, c.Most
	return nil
}

func (s *Shop) setNoLimit(c SetNoLimit) error {
	who, err := s.findCustomer(c.Customer)
	if err != nil {
		return err
	}
	who.limited, who.limit = false, 0
	return nil
}

func (s *Shop) balance(c ShowBalance) (string, error) {
	who, err := s.findCustomer(c.Customer)
	if err != nil {
		return "", err
	}
	return who.balance(), nil
}
