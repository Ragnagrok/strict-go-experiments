package shop

import (
	"maps"
	"slices"

	"shop/internal/amount"
)

// Pay notes that a customer paid, which may be more than what they owe.
func (s *Shop) Pay(name string, paid amount.Money) error {
	c, err := s.customer(name)
	if err != nil {
		return err
	}
	c.paid += paid
	return nil
}

// Limit gives the most that a customer may owe when an order of theirs is placed.
func (s *Shop) Limit(name string, limit amount.Money) error {
	c, err := s.customer(name)
	if err != nil {
		return err
	}
	c.limited, c.limit = true, limit
	return nil
}

// Unlimit leaves a customer without a limit.
func (s *Shop) Unlimit(name string) error {
	c, err := s.customer(name)
	if err != nil {
		return err
	}
	c.limited, c.limit = false, 0
	return nil
}

// Account is a customer, with their orders and what they owe, below 0 if it is the shop that owes them.
type Account struct {
	Customer string
	Orders   int // whatever their state
	Open     int // those of them that wait, are placed or are sending
	Owes     amount.Money
}

func (c *customer) account() Account {
	open := 0
	for _, o := range c.orders {
		if o.stage.state().open() {
			open++
		}
	}
	return Account{Customer: c.name, Orders: len(c.orders), Open: open, Owes: c.owes()}
}

// Account is that of a customer.
func (s *Shop) Account(name string) (Account, error) {
	c, err := s.customer(name)
	if err != nil {
		return Account{}, err
	}
	return c.account(), nil
}

// Accounts are those of all the customers, by name.
func (s *Shop) Accounts() []Account {
	accounts := make([]Account, 0, len(s.customers))
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		c, ok := s.customers[name]
		if !ok {
			continue
		}
		accounts = append(accounts, c.account())
	}
	return accounts
}
