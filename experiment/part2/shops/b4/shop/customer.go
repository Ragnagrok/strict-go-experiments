package shop

import "fmt"

// customer is who has an order, whatever its state.
type customer struct {
	name    string
	orders  []*order
	paid    Money
	limited bool
	limit   Money // the most that they may owe, if they are limited
}

func newCustomer(name string) *customer {
	return &customer{name: name, orders: []*order{}, paid: 0, limited: false, limit: 0}
}

// owes is below zero when it is the shop that owes them.
func (c *customer) owes() Money {
	sum := -c.paid
	for _, o := range c.orders {
		sum += o.owed()
	}
	return sum
}

// mayOwe is an error if this much more is over the limit.
func (c *customer) mayOwe(more Money) error {
	if owed := c.owes() + more; c.limited && owed > c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, owed, c.limit)
	}
	return nil
}

// balance is the line that says what they owe.
func (c *customer) balance() string {
	switch owed := c.owes(); {
	case owed > 0:
		return fmt.Sprintf("%s owes %v", c.name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %v", c.name, -owed)
	default:
		return c.name + " owes nothing"
	}
}
