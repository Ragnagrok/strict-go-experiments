package shop

import "fmt"

// Limit is the most that a customer may owe.
type Limit interface{ isLimit() }

type (
	NoLimit struct{}
	LimitOf struct{ Amount Money }
)

func (NoLimit) isLimit() {}
func (LimitOf) isLimit() {}

// customer is who has an order: there is none without one.
type customer struct {
	name   string
	orders []*order
	paid   Money
	limit  Limit
}

func newCustomer(name string) *customer {
	return &customer{name: name, orders: nil, paid: 0, limit: NoLimit{}}
}

// owes is negative when it is the shop that owes the customer.
func (c *customer) owes() Money {
	owed := -c.paid
	for _, o := range c.orders {
		owed += o.owed()
	}
	return owed
}

// mayOwe is an error if with that much more the customer would be over the limit.
func (c *customer) mayOwe(more Money) error {
	switch l := c.limit.(type) {
	case NoLimit:
		return nil
	case LimitOf:
		if owed := c.owes() + more; owed > l.Amount {
			return fmt.Errorf("%s would owe %s, over %s", c.name, owed, l.Amount)
		}
		return nil
	default:
		panic(fmt.Sprintf("no such limit: %T", l))
	}
}

// balance is the line that says what the customer owes.
func (c *customer) balance() string {
	switch owed := c.owes(); {
	case owed > 0:
		return fmt.Sprintf("%s owes %s\n", c.name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %s\n", c.name, -owed)
	}
	return fmt.Sprintf("%s owes nothing\n", c.name)
}
