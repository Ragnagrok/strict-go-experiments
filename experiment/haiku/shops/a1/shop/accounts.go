package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// account is a customer, by name: someone who has an order. It has what they paid, and the most they may owe when
// they have a limit.
type account struct {
	paid    Money
	limit   Money
	limited bool
}

// openAccount makes the account of a customer, when they have none yet.
func (s *Shop) openAccount(name string) {
	if _, ok := s.accounts[name]; !ok {
		s.accounts[name] = &account{}
	}
}

func (s *Shop) findAccount(name string) (*account, error) {
	a, ok := s.accounts[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return a, nil
}

// owed is what a customer owes: the totals of their orders that are placed, sending or shipped, less what was given
// back for their returns, less what they paid. It is below 0 when they are owed.
func (s *Shop) owed(name string) Money {
	var owe Money
	for _, o := range s.orders {
		if o.customer != name {
			continue
		}
		if o.state == Placed || o.state == Sending || o.state == Shipped || o.state == Waiting {
			owe += s.billOf(o).total
		}
		owe -= o.given()
	}
	return owe - s.accounts[name].paid
}

// balanceLine says what a customer owes, or that they are owed.
func balanceLine(name string, owe Money) string {
	switch {
	case owe > 0:
		return fmt.Sprintf("%s owes %s\n", name, owe)
	case owe == 0:
		return fmt.Sprintf("%s owes nothing\n", name)
	}
	return fmt.Sprintf("%s is owed %s\n", name, -owe)
}

// balance is the balance line of one customer. Error: the customer is not there.
func (s *Shop) balance(name string) (string, error) {
	if _, err := s.findAccount(name); err != nil {
		return "", err
	}
	return balanceLine(name, s.owed(name)), nil
}

// customerList is the balance line of each customer, by name.
func (s *Shop) customerList() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.accounts)) {
		b.WriteString(balanceLine(name, s.owed(name)))
	}
	return b.String()
}

// pay takes an amount off what a customer owes.
func (s *Shop) pay(name string, amount Money) error {
	a, err := s.findAccount(name)
	if err != nil {
		return err
	}
	a.paid += amount
	return nil
}

// limit sets the most a customer may owe; none takes the limit away.
func (s *Shop) limit(name string, amount Money, none bool) error {
	a, err := s.findAccount(name)
	if err != nil {
		return err
	}
	a.limit, a.limited = amount, !none
	return nil
}

// checkLimit says why an order may not be placed: with it, its customer would owe more than their limit.
func (s *Shop) checkLimit(o *order) error {
	a := s.accounts[o.customer]
	if !a.limited {
		return nil
	}
	owe := s.owed(o.customer) + s.billOf(o).total
	if owe > a.limit {
		return fmt.Errorf("%s would owe %s, over %s", o.customer, owe, a.limit)
	}
	return nil
}
