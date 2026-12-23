package shop

import (
	"fmt"
	"slices"
)

// discount is a code: a percent of each line it is for, or an amount taken from those lines in order.
type discount struct {
	name    string
	percent int      // from 1 to 100, or 0 when the code takes an amount
	amount  int      // cents, above 0, when percent is 0
	skus    []string // the products it is for; none means all of them
}

// noDiscount is the discount of an order that has no code.
func noDiscount() discount { return discount{name: "", percent: 0, amount: 0, skus: nil} }

// covers says whether the code is for the product sku.
func (d discount) covers(sku string) bool { return len(d.skus) == 0 || slices.Contains(d.skus, sku) }

// takes is what the code takes from each row of an order, in the order of the rows. A percent is taken from each
// row it covers; an amount is taken from those rows in order, each up to what it costs, until it is used up.
func (d discount) takes(rows []row) []int {
	out := make([]int, len(rows))
	left := d.amount
	for i, r := range rows {
		if !d.covers(r.sku) {
			continue
		}
		if d.percent > 0 {
			out[i] = percentOf(r.gross, d.percent)
			continue
		}
		out[i] = min(left, r.gross)
		left -= out[i]
	}
	return out
}

// defineCode gives a code its discount and the products it is for. The same code given again is the new one.
func (s *Shop) defineCode(c Code) (string, error) {
	for _, sku := range c.SKUs {
		if _, ok := s.products[sku]; !ok {
			return "", fmt.Errorf("no product %s", sku)
		}
	}
	s.codes[c.Code] = discount{name: c.Code, percent: c.Percent, amount: c.Amount, skus: c.SKUs}
	return "", nil
}

// useCode gives an order the discount of a code, in place of the one it has; `none` takes it away.
func (s *Shop) useCode(c Use) (string, error) {
	o, err := s.find(c.Order)
	if err != nil {
		return "", err
	}
	if !c.None {
		if _, ok := s.codes[c.Code]; !ok {
			return "", fmt.Errorf("no code %s", c.Code)
		}
	}
	if o.state != draft {
		return "", fmt.Errorf("order %d is %s", c.Order, o.state)
	}
	o.hasCode, o.codeName = !c.None, c.Code
	return "", nil
}

// codeOf is the discount of an order: the code of today while it is a draft, else the code it had when it left the
// draft.
func (s *Shop) codeOf(o *order) discount {
	switch {
	case !o.hasCode:
		return noDiscount()
	case o.state != draft:
		return o.frozenCode
	default:
		return s.codes[o.codeName]
	}
}
