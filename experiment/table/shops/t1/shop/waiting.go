package shop

import (
	"fmt"
	"slices"
	"strings"
)

// lacks is the first product of an order of which there is not enough free in all the warehouses, and false if there is
// enough of all.
func (s *Shop) lacks(o *order) (SKU, bool) {
	for _, l := range o.lines {
		if p := s.products[l.sku]; p.count.total()-p.reserved.total() < l.qty {
			return l.sku, true
		}
	}
	return "", false
}

// place reserves what a draft has or, if there is not enough, has it wait and says for what.
func (s *Shop) place(o *order) string {
	if sku, short := s.lacks(o); short {
		s.close(o, Waiting)
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku)
	}
	s.close(o, Placed)
	s.reserve(o)
	return ""
}

// placeWaiting places the orders that wait of which there is now enough, and says which. Every command that can make
// more of a product free has to call it.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	s.waiting = slices.DeleteFunc(s.waiting, func(o *order) bool {
		if _, short := s.lacks(o); short {
			return false
		}
		o.state = Placed
		s.reserve(o)
		fmt.Fprintf(&b, "order %d placed\n", o.number)
		return true
	})
	return b.String()
}

// stopWaiting takes an order out of those that wait, if it is one.
func (s *Shop) stopWaiting(o *order) {
	s.waiting = slices.DeleteFunc(s.waiting, func(other *order) bool { return other == o })
}
