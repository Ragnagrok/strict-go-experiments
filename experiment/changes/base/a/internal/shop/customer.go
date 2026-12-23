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
	limit  *Money    // the most that they may owe; nil if there is no limit
	list   priceList // nil if they buy by none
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
	if !o.state.isOwed() {
		return 0
	}
	owed := o.fixed.bill(o.lines).Total
	for _, l := range o.lines {
		owed -= l.refunded
	}
	return owed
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

// Account is how it stands with a customer.
type Account struct {
	Customer string
	Orders   int
	Open     int   // the orders with something left to send
	Owes     Money // below zero, what they are owed
}

func (c *customer) account() Account {
	a := Account{Customer: c.name, Orders: len(c.orders), Owes: c.owes()}
	for _, o := range c.orders {
		if o.state.isOpen() {
			a.Open++
		}
	}
	return a
}

// Account is that of one customer.
func (s *Shop) Account(name string) (Account, error) {
	c, err := s.customer(name)
	if err != nil {
		return Account{}, err
	}
	return c.account(), nil
}

// Accounts are those of all the customers, by name.
func (s *Shop) Accounts() []Account {
	var all []Account
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		all = append(all, s.customers[name].account())
	}
	return all
}
