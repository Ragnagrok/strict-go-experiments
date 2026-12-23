package shop

import "slices"

// Discount is what a code takes from the lines that it is for: a [Percent] of
// each, or an amount of [Money] from all of them.
type Discount interface {
	// from is what it takes from a line with that cost, when it has already
	// taken something from those before.
	from(cost, taken Money) Money
}

func (p Percent) from(cost, _ Money) Money   { return p.of(cost) }
func (m Money) from(cost, taken Money) Money { return min(cost, m-taken) }

// code never changes: giving a code again makes another one.
type code struct {
	name     CodeName
	discount Discount
	only     []SKU // the products it is for; with none, it is for all
}

func (c *code) isFor(sku SKU) bool {
	return len(c.only) == 0 || slices.Contains(c.only, sku)
}

// SetCode makes a code for a discount on some products or, with none, on all.
// It takes the place of the one with the same name.
func (s *Shop) SetCode(name CodeName, d Discount, only []SKU) error {
	for _, sku := range only {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	s.codes[name] = &code{name: name, discount: d, only: slices.Clone(only)}
	return nil
}
