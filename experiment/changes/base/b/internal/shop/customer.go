package shop

import "shop/internal/amount"

// customer is who has an order.
type customer struct {
	name    string
	orders  []*order
	list    ListName // NoList, if they buy by none
	paid    amount.Money
	limited bool
	limit   amount.Money // the most that they may owe, if limited
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, errNoCustomer(name)
	}
	return c, nil
}

func (s *Shop) customerOrNew(name string) *customer {
	if c, ok := s.customers[name]; ok {
		return c
	}
	c := &customer{name: name, orders: nil, list: NoList, paid: 0, limited: false, limit: 0}
	s.customers[name] = c
	return c
}

// owes is what they owe, below 0 if it is the shop that owes them.
func (c *customer) owes() amount.Money {
	owed := -c.paid
	for _, o := range c.orders {
		owed += o.stage.due()
	}
	return owed
}

// mayOwe gives an error if, with this much more, they would owe more than their limit.
func (c *customer) mayOwe(more amount.Money) error {
	if !c.limited {
		return nil
	}
	if owed := c.owes() + more; owed > c.limit {
		return errOverLimit(c.name, owed, c.limit)
	}
	return nil
}
