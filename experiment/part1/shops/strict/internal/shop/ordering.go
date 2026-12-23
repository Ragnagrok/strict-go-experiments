package shop

import (
	"slices"

	"shop/internal/amount"
)

// NewOrder makes an order with no lines, whose customer is new if it is their first.
func (s *Shop) NewOrder(name string) OrderNumber {
	c := s.customerOrNew(name)
	o := &order{
		number:   OrderNumber(len(s.orders) + 1),
		customer: c,
		stage:    &draft{lines: nil, code: NoCode},
	}
	s.orders = append(s.orders, o)
	c.orders = append(c.orders, o)
	return o.number
}

func (s *Shop) customerOrNew(name string) *customer {
	if c, ok := s.customers[name]; ok {
		return c
	}
	c := &customer{name: name, orders: nil, paid: 0, limited: false, limit: 0}
	s.customers[name] = c
	return c
}

// Add puts this many more of a product in a draft.
func (s *Shop) Add(n OrderNumber, sku SKU, q amount.Quantity) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.accepts(q); err != nil {
		return err
	}
	d, err := o.draft()
	if err != nil {
		return err
	}
	d.add(p, q)
	return nil
}

// Remove takes the line of a product away from a draft.
func (s *Shop) Remove(n OrderNumber, sku SKU) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	d, err := o.draft()
	if err != nil {
		return err
	}
	if !d.remove(sku) {
		return errOrderHasNo(n, sku)
	}
	return nil
}

// Use gives a draft the discount of a code, or none with NoCode.
func (s *Shop) Use(n OrderNumber, code CodeName) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	if _, ok := s.codes[code]; !ok && code != NoCode {
		return errNoCode(code)
	}
	d, err := o.draft()
	if err != nil {
		return err
	}
	d.code = code
	return nil
}

// code is what a code is today.
func (s *Shop) code(name CodeName) Code {
	code, ok := s.codes[name]
	if !ok {
		return noCode()
	}
	return code
}

// agree ends a draft, with the prices and the code of today.
func (s *Shop) agree(d *draft, progress State) *agreement {
	return newAgreement(progress, d.items(), s.code(d.code))
}

// Placement is what came of placing an order.
type Placement struct {
	Waits    bool
	WaitsFor SKU // the first of which there is not enough, if it waits
}

// Place reserves what a draft has or, if there is not enough, leaves it waiting.
func (s *Shop) Place(n OrderNumber) (Placement, error) {
	placed := Placement{Waits: false, WaitsFor: ""}
	o, err := s.order(n)
	if err != nil {
		return placed, err
	}
	d, err := o.draft()
	if err != nil {
		return placed, err
	}
	if len(d.lines) == 0 {
		return placed, errOrderEmpty(n)
	}
	a := s.agree(d, Waiting)
	if err := o.customer.mayOwe(a.due()); err != nil {
		return placed, err
	}
	o.stage = a
	if missing, ok := s.reserve(a); !ok {
		s.waiting = append(s.waiting, o)
		return Placement{Waits: true, WaitsFor: missing}, nil
	}
	return placed, nil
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
		s.inventory.reserve(l.item.SKU, found[i])
		l.reserved = found[i]
	}
	a.progress = Placed
	return "", true
}

// placeWaiting places the orders that wait and can now be placed, and gives their numbers.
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
		o.stage = s.agree(d, Cancelled)
		return s.placeWaiting(), nil
	}
	a, err := o.agreement(Waiting, Placed, Sending)
	if err != nil {
		return nil, err
	}
	if a.hasReturns() {
		return nil, errHasReturns(n)
	}
	for _, l := range a.lines {
		s.inventory.release(l.item.SKU, l.reserved)
		l.reserved = nil
	}
	if a.progress == Sending {
		a.keepSent()
	} else {
		a.progress = Cancelled
	}
	return s.placeWaiting(), nil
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
		if p, ok := s.send(a, w); ok {
			parcels = append(parcels, p)
		}
	}
	return parcels, nil
}

// ShipFrom sends what an order has reserved in a warehouse.
func (s *Shop) ShipFrom(n OrderNumber, w Warehouse) (Parcel, error) {
	none := Parcel{Number: 0, From: w, Contents: nil}
	o, err := s.order(n)
	if err != nil {
		return none, err
	}
	if err := s.warehouse(w); err != nil {
		return none, err
	}
	a, err := o.agreement(Placed, Sending)
	if err != nil {
		return none, err
	}
	parcel, ok := s.send(a, w)
	if !ok {
		return none, errNothingIn(n, w)
	}
	return parcel, nil
}

// send makes the parcel of an order from a warehouse, if it has something reserved there.
func (s *Shop) send(a *agreement, w Warehouse) (Parcel, bool) {
	parcel := Parcel{Number: len(a.parcels) + 1, From: w, Contents: nil}
	left := 0
	for _, l := range a.lines {
		var kept []portion
		for _, part := range l.reserved {
			if part.warehouse != w {
				kept = append(kept, part)
				continue
			}
			s.inventory.send(l.item.SKU, part)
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
	none := Refund{Amount: 0, Placed: nil}
	o, err := s.order(n)
	if err != nil {
		return none, err
	}
	if err := s.warehouse(w); err != nil {
		return none, err
	}
	a, err := o.agreement(Sending, Shipped)
	if err != nil {
		return none, err
	}
	line := a.index(sku)
	if line < 0 {
		return none, errOrderHasNo(n, sku)
	}
	p, err := s.product(sku)
	if err != nil {
		return none, err
	}
	if err := p.accepts(q); err != nil {
		return none, err
	}
	if a.sent(sku)-a.lines[line].returned < q {
		return none, errNotEnoughSent(sku)
	}
	refund := a.giveBack(line, q)
	s.inventory.change(place{sku: sku, warehouse: w}, q, 0)
	return Refund{Amount: refund, Placed: s.placeWaiting()}, nil
}

// OrderView is an order as it is seen now.
type OrderView struct {
	Number   OrderNumber
	Customer string
	State    State
	Bill     Bill
	Parcels  []Parcel
	Returns  []ReturnView // of the lines with returns, in their order
}

// ReturnView is all that came back of a product, and what was given back for it.
type ReturnView struct {
	Returned Content
	Refunded amount.Money
}

// Order is the order of a number.
func (s *Shop) Order(n OrderNumber) (OrderView, error) {
	o, err := s.order(n)
	if err != nil {
		return OrderView{}, err
	}
	return s.view(o), nil
}

// Orders are all the orders, by number.
func (s *Shop) Orders() []OrderView {
	views := make([]OrderView, 0, len(s.orders))
	for _, o := range s.orders {
		views = append(views, s.view(o))
	}
	return views
}

func (s *Shop) view(o *order) OrderView {
	v := OrderView{
		Number:   o.number,
		Customer: o.customer.name,
		State:    o.stage.state(),
		Bill:     Bill{Lines: nil, Code: NoCode, Discount: 0, Net: 0, Taxes: nil},
		Parcels:  nil,
		Returns:  nil,
	}
	switch stage := o.stage.(type) {
	case *draft:
		v.Bill = charge(stage.items(), s.code(stage.code))
	case *agreement:
		v.Bill = stage.bill()
		v.Parcels = slices.Clone(stage.parcels)
		v.Returns = stage.returns()
	}
	return v
}
