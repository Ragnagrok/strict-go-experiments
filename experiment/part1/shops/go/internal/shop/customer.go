package shop

import (
	"fmt"
	"maps"
	"slices"
)

type customer struct {
	name   string
	orders []*order
	paid   Money
	limit  *Money // the most that they may owe; nil if there is no limit
}

// owes is what the customer owes; below zero, what they are owed.
func (c *customer) owes() Money {
	owed := -c.paid
	for _, o := range c.orders {
		owed += o.owed()
	}
	return owed
}

// owed is what is owed for an order, whatever has been paid.
func (o *order) owed() Money {
	switch o.state {
	case Waiting, Placed, Sending, Shipped:
		owed := o.fixed.bill(o.lines).Total
		for _, l := range o.lines {
			owed -= l.refunded
		}
		return owed
	case Draft, Cancelled:
	}
	return 0
}

// checkLimit is an error if the customer may not owe this much more.
func (c *customer) checkLimit(more Money) error {
	if c.limit == nil {
		return nil
	}
	if owed := c.owes() + more; owed > *c.limit {
		return fmt.Errorf("%s would owe %s, over %s", c.name, owed, *c.limit)
	}
	return nil
}

// Pay takes note of what a customer paid.
func (s *Shop) Pay(name string, amount Money) error {
	c, err := s.customer(name)
	if err != nil {
		return err
	}
	c.paid += amount
	return nil
}

// SetLimit sets the most that a customer may owe; nil is no limit.
func (s *Shop) SetLimit(name string, limit *Money) error {
	c, err := s.customer(name)
	if err != nil {
		return err
	}
	c.limit = limit
	return nil
}

// Balance is the account of a customer.
type Balance struct {
	Customer string
	Owes     Money // below zero, what they are owed
}

// Balance is that of one customer.
func (s *Shop) Balance(name string) (Balance, error) {
	c, err := s.customer(name)
	if err != nil {
		return Balance{}, err
	}
	return Balance{c.name, c.owes()}, nil
}

// Balances are those of all the customers, by name.
func (s *Shop) Balances() []Balance {
	var all []Balance
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		all = append(all, Balance{name, s.customers[name].owes()})
	}
	return all
}
