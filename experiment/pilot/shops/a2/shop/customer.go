package shop

import (
	"fmt"
	"math"
)

// noLimit is that of a customer who may owe any amount.
const noLimit Money = math.MaxInt64

// customer is who has an order, whatever its state.
type customer struct {
	name   string
	orders []*order
	paid   Money
	limit  Money // the most that they may owe, or noLimit
}

func newCustomer(name string) *customer {
	return &customer{name: name, orders: nil, paid: 0, limit: noLimit}
}

// owes is below 0 when it is the shop that owes them.
func (c *customer) owes() Money {
	owes := -c.paid
	for _, o := range c.orders {
		owes += o.owed()
	}
	return owes
}

// mayOwe is the error of owing this much more, if it goes over the limit.
func (c *customer) mayOwe(more Money) error {
	if owes := c.owes() + more; owes > c.limit {
		return fmt.Errorf("%s would owe %s, over %s", c.name, owes, c.limit)
	}
	return nil
}

// balance is the line for what they owe.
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
