package shop

import "fmt"

// customer is who has an order, whatever its state.
type customer struct {
	name   string
	orders []*order // by number
	paid   cents
	limit  limit
}

// limit is the most that a customer may owe. At the start there is none.
type limit struct {
	set  bool
	most cents // if it is set
}

func (l limit) allows(owed cents) bool { return !l.set || owed <= l.most }

// owes is negative when it is the shop that owes the customer.
func (c *customer) owes() cents {
	sum := -c.paid
	for _, o := range c.orders {
		sum += o.owed()
	}
	return sum
}

// owed is what the customer has to pay for the order, without what they have paid.
func (o *order) owed() cents {
	switch o.state {
	case waiting, placed, sending, shipped:
		sum := o.kept.total()
		for _, r := range o.returns {
			sum -= r.refunded
		}
		return sum
	default:
		return 0
	}
}

// balance is the line that says what the customer owes.
func (c *customer) balance() string {
	switch owed := c.owes(); {
	case owed > 0:
		return fmt.Sprintf("%s owes %v\n", c.name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %v\n", c.name, -owed)
	default:
		return fmt.Sprintf("%s owes nothing\n", c.name)
	}
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}
