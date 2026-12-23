package shop

import (
	"fmt"
	"strings"
)

// place reserves what a draft has or, if there is not enough, leaves it waiting, and tells for what. Either way what the order
// says is fixed from now on.
func (s *Shop) place(o *order) string {
	o.fixTerms()
	if sku, short := o.shortOf(s.warehouses); short {
		o.state = Waiting
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku)
	}
	o.reserve(s.warehouses)
	return ""
}

// placeWaiting places the orders that wait of which there is now enough, and tells which. It is for after each command that can
// free something, or take an order out of those that wait.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var still []*order
	for _, o := range s.waiting {
		if o.state != Waiting { // it was cancelled
			continue
		}
		if _, short := o.shortOf(s.warehouses); short {
			still = append(still, o)
			continue
		}
		o.reserve(s.warehouses)
		fmt.Fprintf(&b, "order %d placed\n", o.number)
	}
	s.waiting = still
	return b.String()
}
