package shop

import "fmt"

// customer is who has an order. The same name is the same customer.
type customer struct {
	name   string
	orders []*order // all of them, whatever their state
	paid   Money
	limit  *Money // the most that they may owe, or nil if there is no limit
}

// owes is what they still have to pay, and it is negative if it is the shop that owes them.
func (c *customer) owes() Money {
	sum := -c.paid
	for _, o := range c.orders {
		sum += o.charged()
	}
	return sum
}

// mayOwe is an error if owing that much is over their limit.
func (c *customer) mayOwe(amount Money) error {
	if c.limit != nil && amount > *c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, amount, *c.limit)
	}
	return nil
}

// balance is the line that says what they owe.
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
