package shop

import (
	"fmt"
	"slices"
)

// State is where an order is in its life.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // placed, when there was not enough to reserve
	Placed    State = "placed"  // all of it is reserved
	Sending   State = "sending" // a part has left, the rest is reserved
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

// ParseState is the state with that name.
func ParseState(name string) (State, bool) {
	switch st := State(name); st {
	case Draft, Waiting, Placed, Sending, Shipped, Cancelled:
		return st, true
	}
	return "", false
}

type order struct {
	number   OrderNumber
	customer *customer
	state    State
	lines    []*line  // in the order they were added, one at most for each product
	code     CodeName // of a draft; empty if it has none
	fixed    *terms   // nil only in a draft, whose terms are those of today
	parcels  []Parcel
}

type line struct {
	product  *product
	qty      Qty
	reserved map[WarehouseName]Qty // what is to be sent from each warehouse
	sent     Qty
	returned Qty   // part of sent
	refunded Money // for all that was returned
}

// Parcel is what an order sent from a warehouse.
type Parcel struct {
	Number int // in its order, from 1
	From   WarehouseName
	Items  []ParcelItem
}

// ParcelItem is what a parcel has of a product.
type ParcelItem struct {
	SKU  SKU
	Unit Unit
	Qty  Qty
}

func (o *order) is() error {
	return fmt.Errorf("order %d is %s", o.number, o.state)
}

// line is that of a product, or nil.
func (o *order) line(sku SKU) *line {
	for _, l := range o.lines {
		if l.product.sku == sku {
			return l
		}
	}
	return nil
}

func (o *order) hasNo(sku SKU) error {
	return fmt.Errorf("order %d has no %s", o.number, sku)
}

// NewOrder makes a draft with no lines.
func (s *Shop) NewOrder(customerName string) OrderNumber {
	c, ok := s.customers[customerName]
	if !ok {
		c = &customer{name: customerName}
		s.customers[customerName] = c
	}
	o := &order{number: OrderNumber(len(s.orders) + 1), customer: c, state: Draft}
	s.orders = append(s.orders, o)
	c.orders = append(c.orders, o)
	return o.number
}

// Add puts more of a product in a draft.
func (s *Shop) Add(n OrderNumber, sku SKU, qty Qty) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.checkQty(qty); err != nil {
		return err
	}
	if o.state != Draft {
		return o.is()
	}
	l := o.line(sku)
	if l == nil {
		l = &line{product: p}
		o.lines = append(o.lines, l)
	}
	l.qty += qty
	return nil
}

// Remove takes the line of a product out of a draft.
func (s *Shop) Remove(n OrderNumber, sku SKU) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	if o.state != Draft {
		return o.is()
	}
	l := o.line(sku)
	if l == nil {
		return o.hasNo(sku)
	}
	o.lines = slices.DeleteFunc(o.lines, func(other *line) bool { return other == l })
	return nil
}

// UseCode gives a draft the discount of a code, in place of any other.
func (s *Shop) UseCode(n OrderNumber, name CodeName) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	if _, ok := s.codes[name]; !ok {
		return fmt.Errorf("no code %s", name)
	}
	return o.setCode(name)
}

// UseNoCode leaves a draft with no discount.
func (s *Shop) UseNoCode(n OrderNumber) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	return o.setCode("")
}

func (o *order) setCode(name CodeName) error {
	if o.state != Draft {
		return o.is()
	}
	o.code = name
	return nil
}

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
			l.product.adjust(w, 0, qty)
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
			l.product.adjust(w, -qty, -qty)
			delete(l.reserved, w)
			l.sent += qty
			parcel.Items = append(parcel.Items, ParcelItem{l.product.sku, l.product.unit, qty})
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
			l.product.adjust(w, 0, -qty)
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

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 })
}

// Return takes back to a warehouse some of what an order sent. It returns what
// is given back for it, and the orders that were waiting and are now placed.
func (s *Shop) Return(n OrderNumber, sku SKU, qty Qty, w WarehouseName) (Money, []OrderNumber, error) {
	o, err := s.order(n)
	if err != nil {
		return 0, nil, err
	}
	if err := s.checkWarehouse(w); err != nil {
		return 0, nil, err
	}
	if o.state != Sending && o.state != Shipped {
		return 0, nil, o.is()
	}
	i := slices.IndexFunc(o.lines, func(l *line) bool { return l.product.sku == sku })
	if i < 0 {
		return 0, nil, o.hasNo(sku)
	}
	l := o.lines[i]
	if err := l.product.checkQty(qty); err != nil {
		return 0, nil, err
	}
	if l.returned+qty > l.sent {
		return 0, nil, fmt.Errorf("not enough %s was sent", sku)
	}

	paid := o.fixed.bill(o.lines).Lines[i].paid()
	l.returned += qty
	refund := paid.share(l.returned, l.qty) - l.refunded
	l.refunded += refund
	l.product.adjust(w, qty, 0)
	return refund, s.placeWaiting(), nil
}

// OrderSummary is an order in short.
type OrderSummary struct {
	Number   OrderNumber
	Customer string
	State    State
	Total    Money
}

// OrderDetail is all that there is to know of an order.
type OrderDetail struct {
	OrderSummary
	Bill    Bill
	Parcels []Parcel
	Returns []ProductReturn
}

// ProductReturn is all that came back of a product of an order.
type ProductReturn struct {
	SKU      SKU
	Unit     Unit
	Qty      Qty
	Refunded Money
}

// Orders are all the orders, by number.
func (s *Shop) Orders() []OrderSummary {
	all := make([]OrderSummary, len(s.orders))
	for i, o := range s.orders {
		all[i] = o.summary(s.bill(o))
	}
	return all
}

// Order is an order with its lines, parcels and returns.
func (s *Shop) Order(n OrderNumber) (OrderDetail, error) {
	o, err := s.order(n)
	if err != nil {
		return OrderDetail{}, err
	}
	bill := s.bill(o)
	d := OrderDetail{OrderSummary: o.summary(bill), Bill: bill, Parcels: slices.Clone(o.parcels)}
	for _, l := range o.lines {
		if l.returned > 0 {
			d.Returns = append(d.Returns, ProductReturn{l.product.sku, l.product.unit, l.returned, l.refunded})
		}
	}
	return d, nil
}

func (o *order) summary(b Bill) OrderSummary {
	return OrderSummary{Number: o.number, Customer: o.customer.name, State: o.state, Total: b.Total}
}
