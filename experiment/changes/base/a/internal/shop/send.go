package shop

import (
	"fmt"
	"slices"
)

// Parcel is what an order sent from a warehouse.
type Parcel struct {
	Number int // in its order, from 1
	From   WarehouseName
	Items  []Goods
}

// Ship sends all that is left to send of an order, a parcel from each warehouse
// that has some.
func (s *Shop) Ship(n OrderNumber) ([]Parcel, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	if !o.canShip() {
		return nil, o.is()
	}
	var sent []Parcel
	for _, w := range s.warehouses {
		if parcel, ok := o.send(w); ok {
			sent = append(sent, parcel)
		}
	}
	return sent, nil
}

// ShipFrom sends what an order has reserved in a warehouse.
func (s *Shop) ShipFrom(n OrderNumber, w WarehouseName) (Parcel, error) {
	o, err := s.order(n)
	if err != nil {
		return Parcel{}, err
	}
	if err := s.checkWarehouse(w); err != nil {
		return Parcel{}, err
	}
	if !o.canShip() {
		return Parcel{}, o.is()
	}
	parcel, ok := o.send(w)
	if !ok {
		return Parcel{}, fmt.Errorf("order %d has nothing in %s", n, w)
	}
	return parcel, nil
}

func (o *order) canShip() bool { return o.state == Placed || o.state == Sending }

// send makes a parcel of what is reserved in a warehouse, if anything is.
func (o *order) send(w WarehouseName) (Parcel, bool) {
	parcel := Parcel{Number: len(o.parcels) + 1, From: w}
	left := false
	for _, l := range o.lines {
		if qty, ok := l.reserved[w]; ok {
			l.product.reserve(w, -qty)
			l.product.change(w, -qty, Cause{"ship", int(o.number)})
			delete(l.reserved, w)
			l.sent += qty
			parcel.Items = append(parcel.Items, l.product.goods(qty))
		}
		left = left || len(l.reserved) > 0
	}
	if len(parcel.Items) == 0 {
		return Parcel{}, false
	}
	o.parcels = append(o.parcels, parcel)
	o.state = Shipped
	if left {
		o.state = Sending
	}
	return parcel, true
}

// Cancel ends an order. If a part of it has left, the order is then only that
// part. It returns the orders that were waiting and are now placed.
func (s *Shop) Cancel(n OrderNumber) ([]OrderNumber, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	switch o.state {
	case Draft:
		today := s.termsToday(o)
		o.fixed = &today
		o.state = Cancelled
	case Waiting:
		s.waiting = slices.DeleteFunc(s.waiting, func(other *order) bool { return other == o })
		o.state = Cancelled
	case Placed:
		o.release()
		o.state = Cancelled
	case Sending:
		if o.hasReturns() {
			return nil, fmt.Errorf("order %d has returns", n)
		}
		o.release()
		o.keepSent()
		o.state = Shipped
	case Shipped, Cancelled:
		return nil, o.is()
	}
	return s.placeWaiting(), nil
}

// release ends the reservations of an order.
func (o *order) release() {
	for _, l := range o.lines {
		for w, qty := range l.reserved {
			l.product.reserve(w, -qty)
		}
		l.reserved = nil
	}
}

// keepSent leaves in the order only what has been sent.
func (o *order) keepSent() {
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.sent == 0 })
	for _, l := range o.lines {
		l.qty = l.sent
	}
}
