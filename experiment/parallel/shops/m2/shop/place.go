package shop

import (
	"fmt"
	"slices"
	"strings"
)

// place writes nothing if the order is placed, and `order 7 waits for APPLE` if it has to wait. Errors: `no order 7`,
// `order 7 is shipped` (if it is not a draft), `order 7 is empty`, `Ana would owe 30.00, over 20.00` (also when it would wait).
func (s *Shop) place(c Place) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if o.state != draft {
		return "", o.stateError()
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	if buyer := s.customers[o.customer]; buyer.limited {
		if would := s.owes(o.customer) + s.bill(o).total; would > buyer.limit {
			return "", fmt.Errorf("%s would owe %s, over %s", o.customer, would, buyer.limit)
		}
	}
	s.freeze(o)
	if sku, short := s.placeShort(o); short {
		o.state = waiting
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku), nil
	}
	s.placeReserve(o)
	return "", nil
}

// placeWaiting places the orders that wait and now can be, from the one that began first, and gives a line for each:
// `order 7 placed`. It is for after what may leave more of a product free.
func (s *Shop) placeWaiting() string {
	var out strings.Builder
	s.waiting = slices.DeleteFunc(s.waiting, func(o *order) bool {
		if _, short := s.placeShort(o); short {
			return false
		}
		s.placeReserve(o)
		fmt.Fprintf(&out, "order %d placed\n", o.number)
		return true
	})
	return out.String()
}

// placeShort is the SKU of the first line of which there is not enough free, and whether there is one.
func (s *Shop) placeShort(o *order) (string, bool) {
	for _, l := range o.lines {
		if s.free(l.sku) < l.qty {
			return l.sku, true
		}
	}
	return "", false
}

// placeReserve reserves all the lines of an order, of which there has to be enough, and leaves it placed.
func (s *Shop) placeReserve(o *order) {
	for _, l := range o.lines {
		l.reserved = s.reserve(l.sku, l.qty)
	}
	o.state = placed
}

// cancel writes what placeWaiting gives. Errors: `no order 7`, `order 7 is shipped` (if it is shipped or cancelled),
// `order 7 has returns`.
func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if o.state == shipped || o.state == cancelled {
		return "", o.stateError()
	}
	if slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 }) {
		return "", fmt.Errorf("order %d has returns", o.number)
	}
	switch o.state {
	case draft:
		s.freeze(o)
	case waiting:
		s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
	}
	for _, l := range o.lines {
		for warehouse, q := range l.reserved {
			s.change(l.sku, warehouse, 0, -q)
		}
	}
	o.cancelRest()
	return s.placeWaiting(), nil
}

// cancelRest takes out of an order what it has reserved. If a part of it was sent, that is what it has now, and it is
// shipped; if not, it keeps its lines, and it is cancelled.
func (o *order) cancelRest() {
	for _, l := range o.lines {
		l.reserved = nil
	}
	if o.state != sending {
		o.state = cancelled
		return
	}
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.sent == 0 })
	for _, l := range o.lines {
		l.qty = l.sent
	}
	o.state = shipped
}
