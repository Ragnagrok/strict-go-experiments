package shop

// Placement is what came of placing an order.
type Placement struct {
	Waits    bool
	WaitsFor SKU // the first of which there is not enough, if it waits
}

// Place reserves what a draft has or, if there is not enough, leaves it waiting.
func (s *Shop) Place(n OrderNumber) (Placement, error) {
	o, err := s.order(n)
	if err != nil {
		return Placement{}, err
	}
	d, err := o.draft()
	if err != nil {
		return Placement{}, err
	}
	if len(d.lines) == 0 {
		return Placement{}, errOrderEmpty(n)
	}
	a := s.agree(d, o.customer, Waiting)
	if err := o.customer.mayOwe(a.due()); err != nil {
		return Placement{}, err
	}
	o.stage = a
	if missing, ok := s.reserve(a); !ok {
		s.waiting = append(s.waiting, o)
		return Placement{Waits: true, WaitsFor: missing}, nil
	}
	return Placement{Waits: false, WaitsFor: ""}, nil
}

// reserve places an agreement that waits, if there is enough for all its lines. If not, it changes nothing, and gives the
// first product of which there is not.
func (s *Shop) reserve(a *agreement) (SKU, bool) {
	found := make([][]portion, 0, len(a.lines))
	for _, l := range a.lines {
		parts, ok := s.inventory.find(l.item.SKU, l.item.Quantity)
		if !ok {
			return l.item.SKU, false
		}
		found = append(found, parts)
	}
	for i, l := range a.lines {
		l.reserved = found[i]
		for _, part := range l.reserved {
			s.inventory.reserve(l.item.SKU, part)
		}
	}
	a.progress = Placed
	return "", true
}

// placeWaiting places the orders that wait and can now be placed, and gives their numbers. All that may leave more of
// something free ends with it.
func (s *Shop) placeWaiting() []OrderNumber {
	var placed []OrderNumber
	var waiting []*order
	for _, o := range s.waiting {
		a, err := o.agreement(Waiting)
		if err != nil {
			continue // it was cancelled
		}
		if _, ok := s.reserve(a); ok {
			placed = append(placed, o.number)
		} else {
			waiting = append(waiting, o)
		}
	}
	s.waiting = waiting
	return placed
}

// Cancel ends an order, or what of it has not left. It gives the orders that waited and are now placed.
func (s *Shop) Cancel(n OrderNumber) ([]OrderNumber, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	if d, ok := o.stage.(*draft); ok {
		o.stage = s.agree(d, o.customer, Cancelled)
		return nil, nil
	}
	a, err := o.agreement(Waiting, Placed, Sending)
	if err != nil {
		return nil, err
	}
	if a.hasReturns() {
		return nil, errHasReturns(n)
	}
	for _, l := range a.lines {
		for _, part := range l.reserved {
			s.inventory.release(l.item.SKU, part)
		}
		l.reserved = nil
	}
	if a.progress == Sending {
		a.keepSent()
	} else {
		a.progress = Cancelled
	}
	return s.placeWaiting(), nil
}
