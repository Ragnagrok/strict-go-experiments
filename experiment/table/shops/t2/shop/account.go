package shop

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// noLimit is more than what anyone can owe.
const noLimit Money = math.MaxInt

// customer is who has an order, whatever its state.
type customer struct {
	name   string
	orders []*order
	paid   Money
	limit  Money // the most that they may owe, or noLimit
}

// parseLimit reads an amount, which may be 0.00, or "none".
func parseLimit(s string) (Money, bool) {
	if s == "none" {
		return noLimit, true
	}
	return amount(s)
}

// customer is the one of that name, who is a new one if there was none.
func (s *Shop) customer(name string) *customer {
	c := s.customers[name]
	if c == nil {
		c = &customer{name: name, limit: noLimit}
		s.customers[name] = c
	}
	return c
}

// owes is negative if it is the shop that owes them.
func (c *customer) owes() Money {
	owed := -c.paid
	for _, o := range c.orders {
		owed += o.owed()
	}
	return owed
}

// accepts is an error if with this order, which is still a draft, they would owe more than their limit.
func (c *customer) accepts(o *order) error {
	if owed := c.owes() + o.bill().total; owed > c.limit {
		return fmt.Errorf("%s would owe %v, over %v", c.name, owed, c.limit)
	}
	return nil
}

func (c *customer) balance() string {
	switch owed := c.owes(); {
	case owed > 0:
		return fmt.Sprintf("%s owes %v\n", c.name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %v\n", c.name, -owed)
	default:
		return fmt.Sprintf("%s owes nothing\n", c.name)
	}
}

func (s *Shop) customersReport() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(s.customers[name].balance())
	}
	return b.String()
}
