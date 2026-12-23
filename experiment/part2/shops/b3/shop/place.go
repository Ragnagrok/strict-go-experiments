package shop

import (
	"fmt"
	"slices"
	"strings"
)

// place reserves what the order has or, if there is not enough, leaves it waiting.
func (s *Shop) place(c Place) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if o.state != Draft {
		return "", o.wrongState()
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	if err := o.customer.checkLimit(o.bill().total()); err != nil {
		return "", err
	}
	if sku, short := o.lacks(); short {
		o.leaveDraft(Waiting)
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku), nil
	}
	o.leaveDraft(Placed)
	o.reserve(s.warehouses)
	return "", nil
}

// lacks is the first product of the order of which there is not enough free, and
// false if there is enough of all.
func (o *order) lacks() (string, bool) {
	for _, l := range o.lines {
		if l.product.inAll().free() < l.qty {
			return l.product.sku, true
		}
	}
	return "", false
}

func (o *order) reserve(warehouses []string) {
	for _, l := range o.lines {
		l.reserve(warehouses)
	}
}

// placeWaiting places the orders that wait and of which there is enough now, and
// says which. It goes after each command that may leave more of a product free.
func (s *Shop) placeWaiting() string {
	var out strings.Builder
	var still []*order
	for _, o := range s.waiting {
		if _, short := o.lacks(); short {
			still = append(still, o)
			continue
		}
		o.state = Placed
		o.reserve(s.warehouses)
		fmt.Fprintf(&out, "order %d placed\n", o.number)
	}
	s.waiting = still
	return out.String()
}

// stopWaiting is for an order that will not be placed.
func (s *Shop) stopWaiting(o *order) {
	s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w.number == o.number })
}
