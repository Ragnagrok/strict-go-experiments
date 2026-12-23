package shop

import (
	"fmt"
	"slices"
	"strings"
)

func (c placeOrder) do(s *Shop) (string, error) {
	o, err := s.findOrderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", c.order)
	}
	if err := o.customer.checkLimit(s.billToday(o).total()); err != nil {
		return "", err
	}
	parcels, missing := s.pack(o.lines)
	if missing != "" {
		s.leaveDraft(o, waiting)
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, missing), nil
	}
	s.leaveDraft(o, placed)
	o.reserve(parcels)
	return "", nil
}

func (o *order) reserve(parcels []parcel) {
	for _, p := range parcels {
		p.reserve()
	}
	o.toSend = parcels
}

// placeWaiting places the orders that wait and of which there is now enough, and writes them. Every command that can
// make more of a product free has to call it, when it has done the rest. The limit of the customer is not looked at:
// they owed the order already.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var left []*order
	for _, o := range s.waiting {
		parcels, missing := s.pack(o.lines)
		if missing != "" {
			left = append(left, o)
			continue
		}
		o.state = placed
		o.reserve(parcels)
		fmt.Fprintf(&b, "order %d placed\n", o.number)
	}
	s.waiting = left
	return b.String()
}

func (s *Shop) stopWaiting(o *order) {
	s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
}
