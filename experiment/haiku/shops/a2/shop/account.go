package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// owes says whether the total of an order counts in what its customer owes.
func (o *order) owes() bool {
	return o.state == placed || o.state == sending || o.state == shipped || o.state == waiting
}

// hasCustomer says whether a customer has an order, whatever its state.
func (s *Shop) hasCustomer(name string) bool {
	return slices.ContainsFunc(s.orders, func(o *order) bool { return o.customer == name })
}

// owed is what a customer owes: the total of each of their orders that owes, less what was given back on them and
// what they paid. It is negative when the shop owes them.
func (s *Shop) owed(name string) int {
	owe := -s.paid[name]
	for _, o := range s.orders {
		if o.customer != name || !o.owes() {
			continue
		}
		owe += s.billOf(o).total
		for _, l := range o.lines {
			owe -= l.refunded
		}
	}
	return owe
}

// balanceLine says what a customer owes, or is owed.
func (s *Shop) balanceLine(name string) string {
	switch owe := s.owed(name); {
	case owe > 0:
		return fmt.Sprintf("%s owes %s", name, money(owe))
	case owe == 0:
		return fmt.Sprintf("%s owes nothing", name)
	default:
		return fmt.Sprintf("%s is owed %s", name, money(-owe))
	}
}

func (s *Shop) balance(name string) (string, error) {
	if !s.hasCustomer(name) {
		return "", fmt.Errorf("no customer %s", name)
	}
	return s.balanceLine(name) + "\n", nil
}

// customers has the balance line of each customer, in the order of their names.
func (s *Shop) customers() string {
	names := map[string]bool{}
	for _, o := range s.orders {
		names[o.customer] = true
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(names)) {
		b.WriteString(s.balanceLine(name) + "\n")
	}
	return b.String()
}

func (s *Shop) pay(c Pay) error {
	if !s.hasCustomer(c.Customer) {
		return fmt.Errorf("no customer %s", c.Customer)
	}
	s.paid[c.Customer] += c.Amount
	return nil
}

func (s *Shop) setLimit(c Limit) error {
	if !s.hasCustomer(c.Customer) {
		return fmt.Errorf("no customer %s", c.Customer)
	}
	if c.None {
		delete(s.limits, c.Customer)
	} else {
		s.limits[c.Customer] = c.Amount
	}
	return nil
}

// checkLimit is the error when placing o would take its customer over their limit.
func (s *Shop) checkLimit(o *order) error {
	limit, ok := s.limits[o.customer]
	if !ok {
		return nil
	}
	if owe := s.owed(o.customer) + s.billOf(o).total; owe > limit {
		return fmt.Errorf("%s would owe %s, over %s", o.customer, money(owe), money(limit))
	}
	return nil
}
