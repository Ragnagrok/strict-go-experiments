package shop

import "fmt"

// customer is who has an order, whatever its state.
type customer struct {
	name   string
	orders []*order // all of theirs, by number
	paid   Money
	limit  limit
}

// limit is the most that a customer may owe: a noLimit or an upTo.
type limit interface{ isLimit() }

type (
	noLimit struct{}
	upTo    struct{ most Money }
)

func (noLimit) isLimit() {}
func (upTo) isLimit()    {}

func newCustomer(name string) *customer {
	return &customer{name: name, orders: []*order{}, paid: 0, limit: noLimit{}}
}

// owes is negative when it is the shop that owes them.
func (c *customer) owes() Money {
	owes := -c.paid
	for _, o := range c.orders {
		owes += o.owed()
	}
	return owes
}

// mayOwe says what is wrong if they would owe too much with this more.
func (c *customer) mayOwe(more Money) error {
	switch l := c.limit.(type) {
	case noLimit:
	case upTo:
		if owes := c.owes() + more; owes > l.most {
			return fmt.Errorf("%s would owe %v, over %v", c.name, owes, l.most)
		}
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
	}
	return fmt.Sprintf("%s owes nothing\n", c.name)
}
