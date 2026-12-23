package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// account is what the shop knows of a customer: there is one for each name that has an order.
type account struct {
	orders []*order // all of theirs, in any state
	paid   Money
	limit  *Money // the most that they may owe, or nil if there is no limit
}

// readLimit reads an amount that the table has found to be of the form 0.00, or `none`, which is nil.
func readLimit(s string) (*Money, bool) {
	if s == "none" {
		return nil, true
	}
	m, ok := amount(s)
	return &m, ok
}

// open makes a new order of a customer.
func (s *Shop) open(customer string) {
	o := &order{number: len(s.orders) + 1, customer: customer, state: Draft}
	s.orders = append(s.orders, o)
	a := s.accounts[customer]
	if a == nil {
		a = &account{}
		s.accounts[customer] = a
	}
	a.orders = append(a.orders, o)
}

// owes is negative if it is the shop that owes them.
func (a *account) owes() Money {
	sum := -a.paid
	for _, o := range a.orders {
		sum += o.owed()
	}
	return sum
}

// owed is what an order adds to what its customer owes.
func (o *order) owed() Money {
	if o.state == Draft || o.state == Cancelled {
		return 0
	}
	sum := billOf(o.lines).total()
	for _, l := range o.lines {
		sum -= l.refunded
	}
	return sum
}

// withinLimit is an error if to place this draft would have its customer owe more than they may.
func (s *Shop) withinLimit(o *order) error {
	a := s.accounts[o.customer]
	if a.limit == nil {
		return nil
	}
	if owes := a.owes() + billOf(s.lines(o)).total(); owes > *a.limit {
		return fmt.Errorf("%s would owe %s, over %s", o.customer, owes, *a.limit)
	}
	return nil
}

// balance is the line that says what a customer owes.
func (a *account) balance(customer string) string {
	switch owes := a.owes(); {
	case owes > 0:
		return fmt.Sprintf("%s owes %s\n", customer, owes)
	case owes < 0:
		return fmt.Sprintf("%s is owed %s\n", customer, -owes)
	default:
		return fmt.Sprintf("%s owes nothing\n", customer)
	}
}

func (s *Shop) balances() string {
	var b strings.Builder
	for _, customer := range slices.Sorted(maps.Keys(s.accounts)) {
		b.WriteString(s.accounts[customer].balance(customer))
	}
	return b.String()
}
