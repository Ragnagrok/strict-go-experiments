package shop

import (
	"cmp"
	"slices"

	"shop/internal/amount"
)

// Balance is what a customer owes, below 0 if it is the shop that owes them.
type Balance struct {
	Customer string
	Owes     amount.Money
}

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

// Balance is that of a customer.
func (s *Shop) Balance(name string) (Balance, error) {
	c, err := s.customer(name)
	if err != nil {
		return Balance{Customer: name, Owes: 0}, err
	}
	return Balance{Customer: name, Owes: c.owes()}, nil
}

// Balances are those of all the customers, by name.
func (s *Shop) Balances() []Balance {
	balances := make([]Balance, 0, len(s.customers))
	for _, c := range s.customers {
		balances = append(balances, Balance{Customer: c.name, Owes: c.owes()})
	}
	slices.SortFunc(balances, func(a, b Balance) int { return cmp.Compare(a.Customer, b.Customer) })
	return balances
}
