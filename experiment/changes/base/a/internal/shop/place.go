package shop

import "fmt"

// Place reserves what a draft has. If there is not enough, the order waits, and
// Place returns the first product that it waits for; else it returns "".
func (s *Shop) Place(n OrderNumber) (waitsFor SKU, err error) {
	o, err := s.order(n)
	if err != nil {
		return "", err
	}
	if o.state != Draft {
		return "", o.is()
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", n)
	}
	today := s.termsToday(o)
	if err := o.customer.checkLimit(today.bill(o.lines).Total); err != nil {
		return "", err
	}

	o.fixed = &today
	if l := o.lacking(); l != nil {
		o.state = Waiting
		s.waiting = append(s.waiting, o)
		return l.product.sku, nil
	}
	s.reserve(o)
	return "", nil
}

// lacking is the first line of which there is not enough free, or nil.
func (o *order) lacking() *line {
	for _, l := range o.lines {
		if l.product.total().free() < l.qty {
			return l
		}
	}
	return nil
}

// reserve makes an order placed. There has to be enough of all its lines.
func (s *Shop) reserve(o *order) {
	for _, l := range o.lines {
		l.reserved = s.allot(l.product, l.qty)
		for w, qty := range l.reserved {
			l.product.reserve(w, qty)
		}
	}
	o.state = Placed
}

// allot chooses the warehouses for a quantity: the first that has all of it
// free or, if none has, what each has free until there is enough.
func (s *Shop) allot(p *product, qty Qty) map[WarehouseName]Qty {
	for _, w := range s.warehouses {
		if p.levels[w].free() >= qty {
			return map[WarehouseName]Qty{w: qty}
		}
	}
	allotted := map[WarehouseName]Qty{}
	for _, w := range s.warehouses {
		if part := min(p.levels[w].free(), qty); part > 0 {
			allotted[w] = part
			qty -= part
		}
	}
	return allotted
}

// placeWaiting places the waiting orders of which there is now enough, from the
// one that began to wait first, and returns them.
func (s *Shop) placeWaiting() []OrderNumber {
	var placed []OrderNumber
	var still []*order
	for _, o := range s.waiting {
		if o.lacking() != nil {
			still = append(still, o)
			continue
		}
		s.reserve(o)
		placed = append(placed, o.number)
	}
	s.waiting = still
	return placed
}
