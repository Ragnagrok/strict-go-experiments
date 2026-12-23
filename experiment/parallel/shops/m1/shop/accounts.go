package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// pay writes nothing. Error: `no customer Ana`.
func (s *Shop) pay(c Pay) (string, error) {
	customer, err := s.findCustomer(c.Customer)
	if err != nil {
		return "", err
	}
	customer.Paid += c.Amount
	return "", nil
}

// showBalance writes `Ana Paz owes 12.30`, `Ana Paz owes nothing` or `Ana Paz is owed 2.00`. Error: `no customer Ana`.
func (s *Shop) showBalance(c ShowBalance) (string, error) {
	customer, err := s.findCustomer(c.Customer)
	if err != nil {
		return "", err
	}
	return accountLine(customer.Name, s.accountOwed(customer)), nil
}

// listCustomers writes the line of showBalance for each customer, by name. It has no errors.
func (s *Shop) listCustomers(ListCustomers) (string, error) {
	owed := map[string]Cents{}
	for _, o := range s.Orders {
		owed[o.Customer] += s.accountOrder(o)
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.Customers)) {
		b.WriteString(accountLine(name, owed[name]-s.Customers[name].Paid))
	}
	return b.String(), nil
}

// setLimit writes nothing. Error: `no customer Ana`.
func (s *Shop) setLimit(c SetLimit) (string, error) {
	customer, err := s.findCustomer(c.Customer)
	if err != nil {
		return "", err
	}
	customer.Limit = c.Limit
	return "", nil
}

// accountOwed is what a customer owes, negative if they are owed.
func (s *Shop) accountOwed(c *Customer) Cents {
	owed := -c.Paid
	for _, o := range s.Orders {
		if o.Customer == c.Name {
			owed += s.accountOrder(o)
		}
	}
	return owed
}

// accountOrder is what is owed for an order: its total less what was given back, or nothing if it is a draft or cancelled.
func (s *Shop) accountOrder(o *Order) Cents {
	if o.State == Draft || o.State == Cancelled {
		return 0
	}
	owed := s.bill(o).Total
	for _, l := range o.Lines {
		owed -= l.Refunded
	}
	return owed
}

// accountLine is the line of `balance`.
func accountLine(name string, owed Cents) string {
	switch {
	case owed > 0:
		return fmt.Sprintf("%s owes %v\n", name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %v\n", name, -owed)
	default:
		return name + " owes nothing\n"
	}
}
