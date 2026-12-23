package shop

import (
	"fmt"
	"strings"
)

// missing is the SKU of the first line of the order of which there is not enough free in all the warehouses, or "" if there is of all.
func (s *Shop) missing(o *order) string {
	for _, l := range o.lines {
		if s.products[l.sku].everywhere().free() < l.qty {
			return l.sku
		}
	}
	return ""
}

// startWaiting puts an order that has just been closed as waiting after those that wait already.
func (s *Shop) startWaiting(o *order) { s.queue = append(s.queue, o) }

// stopWaiting takes the order out of those that wait, if it is there.
func (s *Shop) stopWaiting(o *order) {
	var still []*order
	for _, other := range s.queue {
		if other != o {
			still = append(still, other)
		}
	}
	s.queue = still
}

// placeWaiting places the orders that wait and of which there is now enough, from the one that began to wait first, and gives a line for
// each. Every command that may leave more free ends with it. One look at each is enough, as placing one only leaves less for the others.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var still []*order
	for _, o := range s.queue {
		if s.missing(o) != "" {
			still = append(still, o)
			continue
		}
		s.reserveLines(o)
		o.state = placed
		fmt.Fprintf(&b, "order %d placed\n", o.number)
	}
	s.queue = still
	return b.String()
}
