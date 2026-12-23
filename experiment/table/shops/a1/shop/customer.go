package shop

import "fmt"

// customer is who has an order, in any state. The same name is the same customer.
type customer struct {
	name   string
	orders []*order
	paid   Money
	limit  *Money // the most that they may owe, or nil if there is no limit
}

// owes is less than 0 if it is the shop that owes them.
func (c *customer) owes() Money {
	owed := -c.paid
	for _, o := range c.orders {
		owed += o.owed()
	}
	return owed
}

// mayOwe is an error if with that much more they would owe more than their limit.
func (c *customer) mayOwe(more Money) error {
	if owed := c.owes() + more; c.limit != nil && owed > *c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, owed, *c.limit)
	}
	return nil
}

// String is the line of balance.
func (c *customer) String() string {
	switch owed := c.owes(); {
	case owed > 0:
		return fmt.Sprintf("%s owes %v\n", c.name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %v\n", c.name, -owed)
	default:
		return fmt.Sprintf("%s owes nothing\n", c.name)
	}
}
