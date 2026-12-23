package shop

import (
	"fmt"
	"slices"
)

// code is a discount that an order can have, and the products that it is for.
type code struct {
	discount discount
	skus     []string // all of them, if it is empty
}

func (c code) isFor(sku string) bool { return len(c.skus) == 0 || slices.Contains(c.skus, sku) }

// takeFrom gives what the code takes from each line.
func (c code) takeFrom(lines []billLine) []money {
	costs := make([]money, len(lines)) // 0 for the lines that it is not for
	for i, l := range lines {
		if c.isFor(l.sku) {
			costs[i] = l.cost()
		}
	}
	return c.discount.takeFrom(costs)
}

type discount interface {
	// takeFrom gives what the discount takes from each cost, which is never more than the cost.
	takeFrom(costs []money) []money
}

func (p percent) takeFrom(costs []money) []money {
	taken := make([]money, len(costs))
	for i, cost := range costs {
		taken[i] = p.of(cost)
	}
	return taken
}

// An amount is used up in the order of the costs.
func (m money) takeFrom(costs []money) []money {
	taken, left := make([]money, len(costs)), m
	for i, cost := range costs {
		taken[i] = min(cost, left)
		left -= taken[i]
	}
	return taken
}

func (c setCode) do(s *Shop) (string, error) {
	for _, sku := range c.skus {
		if _, err := s.findProduct(sku); err != nil {
			return "", err
		}
	}
	s.codes[c.name] = c.code
	return "", nil
}

func (c useCode) do(s *Shop) (string, error) {
	o, err := s.findOrder(c.order)
	if err != nil {
		return "", err
	}
	// The code goes before the state of the order.
	if _, ok := s.codes[c.code]; !ok && c.code != noCode {
		return "", fmt.Errorf("no code %s", c.code)
	}
	if o.state != draft {
		return "", o.errState()
	}
	o.code = c.code
	return "", nil
}
