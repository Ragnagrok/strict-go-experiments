package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// account is what a customer has paid, and the most they may owe if they have a limit. A customer is
// one who has an order; a new one has paid nothing and has no limit.
type account struct {
	paid    int  // in cents
	limited bool // whether there is a limit
	limit   int  // in cents, the most they may owe; used only when limited
}

// accountOf is the account of a customer, made the first time they have an order.
func (s *Shop) accountOf(name string) account {
	if a, ok := s.customers[name]; ok {
		return a
	}
	a := account{paid: 0, limited: false, limit: 0}
	s.customers[name] = a
	return a
}

// known says whether there is a customer of this name.
func (s *Shop) known(name string) bool {
	_, ok := s.customers[name]
	return ok
}

// owed is what a customer owes, in cents, and is below 0 when they are owed: the totals of their orders
// that are placed, waiting, sending or shipped, less what was given back on their orders, less what they paid.
func (s *Shop) owed(name string) int {
	owed := 0
	for _, o := range s.orders {
		if o.customer != name {
			continue
		}
		if o.state == placed || o.state == sending || o.state == shipped || o.state == waiting {
			owed += s.billOf(o).total
		}
		owed -= o.givenBack()
	}
	return owed - s.customers[name].paid
}

// balanceLine says what a customer owes, or is owed, as balance writes it.
func balanceLine(name string, owed int) string {
	switch {
	case owed > 0:
		return fmt.Sprintf("%s owes %s\n", name, money(owed))
	case owed < 0:
		return fmt.Sprintf("%s is owed %s\n", name, money(-owed))
	default:
		return fmt.Sprintf("%s owes nothing\n", name)
	}
}

// pay takes a payment from a customer.
func (s *Shop) pay(c Pay) error {
	if !s.known(c.Customer) {
		return fmt.Errorf("no customer %s", c.Customer)
	}
	a := s.customers[c.Customer]
	a.paid += c.Amount
	s.customers[c.Customer] = a
	return nil
}

// balance says what a customer owes, or is owed.
func (s *Shop) balance(c Balance) (string, error) {
	if !s.known(c.Customer) {
		return "", fmt.Errorf("no customer %s", c.Customer)
	}
	return balanceLine(c.Customer, s.owed(c.Customer)), nil
}

// customerLines writes the balance of each customer, in the order of their names.
func (s *Shop) customerLines() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(balanceLine(name, s.owed(name)))
	}
	return b.String()
}

// limit sets the most a customer may owe, or takes the limit away.
func (s *Shop) limit(c Limit) error {
	if !s.known(c.Customer) {
		return fmt.Errorf("no customer %s", c.Customer)
	}
	a := s.customers[c.Customer]
	a.limited, a.limit = !c.None, c.Amount
	s.customers[c.Customer] = a
	return nil
}
