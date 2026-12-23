package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// pay writes nothing. Error: `no customer Ana`.
func (s *Shop) pay(c Pay) (string, error) {
	who, err := s.findCustomer(c.Customer)
	if err != nil {
		return "", err
	}
	who.paid += c.Amount
	return "", nil
}

// balance writes the line of a customer: `Ana owes 12.30`, `Ana owes nothing` or `Ana is owed 2.00`.
// Error: `no customer Ana`.
func (s *Shop) balance(c Balance) (string, error) {
	if _, err := s.findCustomer(c.Customer); err != nil {
		return "", err
	}
	return s.balanceLine(c.Customer), nil
}

// listCustomers writes the line of balance for each customer, by name. It has no errors.
func (s *Shop) listCustomers() (string, error) {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(s.balanceLine(name))
	}
	return b.String(), nil
}

// setLimit writes nothing. Error: `no customer Ana`.
func (s *Shop) setLimit(c SetLimit) (string, error) {
	who, err := s.findCustomer(c.Customer)
	if err != nil {
		return "", err
	}
	who.limited, who.limit = c.Limited, c.Limit
	return "", nil
}

// owes is the total of the orders of a customer that are waiting, placed, sending or shipped, less what was refunded and
// what they paid. It is negative if they are owed. The customer has to be there.
func (s *Shop) owes(name string) Money {
	who := s.customers[name]
	owed := -who.paid
	for _, o := range who.orders {
		if o.state == draft || o.state == cancelled {
			continue
		}
		owed += s.bill(o).total
		for _, l := range o.lines {
			owed -= l.refunded
		}
	}
	return owed
}

// findCustomer has the error `no customer Ana`.
func (s *Shop) findCustomer(name string) (*customer, error) {
	who, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return who, nil
}

// balanceLine is what a customer owes or is owed, with its "\n".
func (s *Shop) balanceLine(name string) string {
	switch owed := s.owes(name); {
	case owed > 0:
		return fmt.Sprintf("%s owes %v\n", name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %v\n", name, -owed)
	default:
		return fmt.Sprintf("%s owes nothing\n", name)
	}
}
