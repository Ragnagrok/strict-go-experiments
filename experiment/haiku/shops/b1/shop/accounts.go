package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// account is what a customer has paid, and the most they may owe. A customer is a name that has an order, whatever
// its state: the order makes the account, which starts with nothing paid and no limit.
type account struct {
	paid     int  // cents
	hasLimit bool // false: no limit
	limit    int  // cents, when hasLimit
}

// open makes the account of a customer, unless they have one already.
func (s *Shop) open(customer string) {
	if _, ok := s.accounts[customer]; !ok {
		s.accounts[customer] = account{paid: 0, hasLimit: false, limit: 0}
	}
}

// owing says whether the total of an order in this state is owed: it is placed, sending or shipped, or waiting, since
// what a waiting order has is as if it was placed.
func owing(st state) bool { return st == placed || st == sending || st == shipped || st == waiting }

// owed is what a customer owes now: the totals of their orders that are owed, less what was given back on them, less
// what they have paid. It is negative when the shop owes them.
func (s *Shop) owed(customer string) int {
	n := -s.accounts[customer].paid
	for _, o := range s.orders {
		if o.customer == customer && owing(o.state) {
			n += s.billOf(o).total - o.givenBack()
		}
	}
	return n
}

// balanceLine says what a customer owes, or is owed.
func (s *Shop) balanceLine(customer string) string {
	switch owed := s.owed(customer); {
	case owed > 0:
		return fmt.Sprintf("%s owes %s", customer, formatAmount(owed))
	case owed == 0:
		return customer + " owes nothing"
	default:
		return fmt.Sprintf("%s is owed %s", customer, formatAmount(-owed))
	}
}

// balance writes the balance of one customer.
func (s *Shop) balance(c Balance) (string, error) {
	if _, ok := s.accounts[c.Customer]; !ok {
		return "", fmt.Errorf("no customer %s", c.Customer)
	}
	return s.balanceLine(c.Customer) + "\n", nil
}

// customerLines writes the balance of each customer, in the order of their names.
func (s *Shop) customerLines() (string, error) {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.accounts)) {
		b.WriteString(s.balanceLine(name) + "\n")
	}
	return b.String(), nil
}

// pay records money a customer has paid.
func (s *Shop) pay(c Pay) (string, error) {
	a, ok := s.accounts[c.Customer]
	if !ok {
		return "", fmt.Errorf("no customer %s", c.Customer)
	}
	a.paid += c.Amount
	s.accounts[c.Customer] = a
	return "", nil
}

// setLimit gives a customer the most they may owe, or none.
func (s *Shop) setLimit(c Limit) (string, error) {
	a, ok := s.accounts[c.Customer]
	if !ok {
		return "", fmt.Errorf("no customer %s", c.Customer)
	}
	a.hasLimit, a.limit = !c.None, c.Amount
	s.accounts[c.Customer] = a
	return "", nil
}

// checkLimit is the error for placing o, if that would take its customer over their limit: what they would owe with
// it, which is the totals of what they owe now, and the total of o as it is priced now.
func (s *Shop) checkLimit(o *order) error {
	a := s.accounts[o.customer]
	if !a.hasLimit {
		return nil
	}
	after := s.owed(o.customer) + s.billOf(o).total
	if after > a.limit {
		return fmt.Errorf("%s would owe %s, over %s", o.customer, formatAmount(after), formatAmount(a.limit))
	}
	return nil
}
