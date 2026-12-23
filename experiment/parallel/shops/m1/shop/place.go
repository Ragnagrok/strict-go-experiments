package shop

import (
	"fmt"
	"strings"
)

// place fixes the terms of the order, and reserves what it has, and it is Placed; or, if there is not enough, it is Waiting, the
// last of s.Waiting, and it writes `order 7 waits for APPLE`. Errors, which leave the draft as it was: `no order 7`,
// `order 7 is shipped`, `order 7 is empty`, `Ana Paz would owe 30.00, over 20.00` (also if it was going to wait).
func (s *Shop) place(c Place) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if o.State != Draft {
		return "", fmt.Errorf("order %d is %s", o.Number, o.State)
	}
	if len(o.Lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.Number)
	}
	customer, err := s.findCustomer(o.Customer)
	if err != nil {
		return "", err
	}
	if customer.Limit != nil {
		if owed := s.accountOwed(customer) + s.bill(o).Total; owed > *customer.Limit {
			return "", fmt.Errorf("%s would owe %v, over %v", customer.Name, owed, *customer.Limit)
		}
	}

	s.fixTerms(o)
	if sku, short := s.placeShort(o); short {
		o.State = Waiting
		s.Waiting = append(s.Waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.Number, sku), nil
	}
	s.placeReserve(o)
	return "", nil
}

// placeWaiting looks once at each order of s.Waiting, from the first. One of which there is enough is reserved and Placed, with
// the terms that it has and without looking at the limit, and leaves s.Waiting. It gives a line `order 7 placed` for each.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var still []*Order
	for _, o := range s.Waiting {
		if _, short := s.placeShort(o); short {
			still = append(still, o)
			continue
		}
		s.placeReserve(o)
		fmt.Fprintf(&b, "order %d placed\n", o.Number)
	}
	s.Waiting = still
	return b.String()
}

// placeShort is the SKU of the first line of which there is not enough free, and false if there is enough of all. An order has
// one line at most for each SKU, so each line is looked at on its own.
func (s *Shop) placeShort(o *Order) (string, bool) {
	for _, l := range o.Lines {
		if total := s.stockTotal(l.SKU); total.There-total.Reserved < l.Qty {
			return l.SKU, true
		}
	}
	return "", false
}

// placeReserve reserves all the lines of an order, of which there is enough, and it is Placed.
func (s *Shop) placeReserve(o *Order) {
	for _, l := range o.Lines {
		s.placeReserveLine(l)
	}
	o.State = Placed
}

// placeReserveLine reserves in the first warehouse that has all of the line free, or if none has, what each has.
func (s *Shop) placeReserveLine(l *Line) {
	l.Reserved = map[*Warehouse]Qty{}
	reserve := func(w *Warehouse, q Qty) {
		w.stockChange(l.SKU, 0, q)
		l.Reserved[w] = q
	}
	for _, w := range s.Warehouses {
		if w.stockFree(l.SKU) >= l.Qty {
			reserve(w, l.Qty)
			return
		}
	}
	left := l.Qty
	for _, w := range s.Warehouses {
		if q := min(left, w.stockFree(l.SKU)); q > 0 {
			reserve(w, q)
			left -= q
		}
	}
}
