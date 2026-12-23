package shop

import "shop/internal/amount"

// Parcel is what an order sent from a warehouse at once.
type Parcel struct {
	Number   int // in its order
	From     Warehouse
	Contents []Content
}

// Content is how many of a product there are in a parcel.
type Content struct {
	SKU      SKU
	Measure  Measure
	Quantity amount.Quantity
}

// Ship sends all that an order has reserved, in a parcel from each warehouse that has some.
func (s *Shop) Ship(n OrderNumber) ([]Parcel, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	a, err := o.agreement(Placed, Sending)
	if err != nil {
		return nil, err
	}
	var parcels []Parcel
	for _, w := range s.inventory.warehouses {
		if p, ok := s.send(n, a, w); ok {
			parcels = append(parcels, p)
		}
	}
	return parcels, nil
}

// ShipFrom sends what an order has reserved in a warehouse.
func (s *Shop) ShipFrom(n OrderNumber, w Warehouse) (Parcel, error) {
	o, err := s.order(n)
	if err != nil {
		return Parcel{}, err
	}
	if err := s.warehouse(w); err != nil {
		return Parcel{}, err
	}
	a, err := o.agreement(Placed, Sending)
	if err != nil {
		return Parcel{}, err
	}
	parcel, ok := s.send(n, a, w)
	if !ok {
		return Parcel{}, errNothingIn(n, w)
	}
	return parcel, nil
}

// send makes the parcel of an order from a warehouse, if it has something reserved there.
func (s *Shop) send(n OrderNumber, a *agreement, w Warehouse) (Parcel, bool) {
	parcel := Parcel{Number: len(a.parcels) + 1, From: w, Contents: nil}
	left := 0
	for _, l := range a.lines {
		var kept []portion
		for _, part := range l.reserved {
			if part.warehouse != w {
				kept = append(kept, part)
				continue
			}
			s.inventory.release(l.item.SKU, part)
			s.inventory.change(place{sku: l.item.SKU, warehouse: w}, -part.quantity, Sent{Order: n})
			l.sent += part.quantity
			parcel.Contents = append(parcel.Contents,
				Content{SKU: l.item.SKU, Measure: l.item.Measure, Quantity: part.quantity})
		}
		l.reserved = kept
		left += len(kept)
	}
	if len(parcel.Contents) == 0 {
		return parcel, false
	}
	a.parcels = append(a.parcels, parcel)
	a.progress = Sending
	if left == 0 {
		a.progress = Shipped
	}
	return parcel, true
}

// Refund is what came of a return.
type Refund struct {
	Amount amount.Money
	Placed []OrderNumber // the orders that waited and are now placed
}

// Return brings back to a warehouse some of what an order sent.
func (s *Shop) Return(n OrderNumber, sku SKU, q amount.Quantity, w Warehouse) (Refund, error) {
	o, err := s.order(n)
	if err != nil {
		return Refund{}, err
	}
	if err := s.warehouse(w); err != nil {
		return Refund{}, err
	}
	a, err := o.agreement(Sending, Shipped)
	if err != nil {
		return Refund{}, err
	}
	line := a.index(sku)
	if line < 0 {
		return Refund{}, errOrderHasNo(n, sku)
	}
	p, err := s.product(sku)
	if err != nil {
		return Refund{}, err
	}
	if err := p.accepts(q); err != nil {
		return Refund{}, err
	}
	if a.lines[line].sent-a.lines[line].returned < q {
		return Refund{}, errNotEnoughSent(sku)
	}
	refund := a.giveBack(line, q)
	s.inventory.change(place{sku: sku, warehouse: w}, q, Returned{Order: n})
	return Refund{Amount: refund, Placed: s.placeWaiting()}, nil
}
