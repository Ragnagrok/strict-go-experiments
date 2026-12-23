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

// States are all those of an order.
var States = []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled}

// isOwed tells if the customer owes what an order in this state costs.
func (st State) isOwed() bool { return st.isOpen() || st == Shipped }

// isOpen tells if an order in this state has something left to send.
func (st State) isOpen() bool { return st == Waiting || st == Placed || st == Sending }

// hasSent tells if some of an order in this state has left.
func (st State) hasSent() bool { return st == Sending || st == Shipped }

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

func (o *order) is() error {
	return fmt.Errorf("order %d is %s", o.number, o.state)
}

// index is where the line of a product is, or below zero if there is none.
func (o *order) index(sku SKU) int {
	return slices.IndexFunc(o.lines, func(l *line) bool { return l.product.sku == sku })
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
	i := o.index(sku)
	if i < 0 {
		i = len(o.lines)
		o.lines = append(o.lines, &line{product: p})
	}
	o.lines[i].qty += qty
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
	i := o.index(sku)
	if i < 0 {
		return o.hasNo(sku)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

// UseCode gives a draft the discount of a code, in place of any other.
func (s *Shop) UseCode(n OrderNumber, name CodeName) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	if _, err := find(s.codes, "code", name); err != nil {
		return err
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
	Goods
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
			d.Returns = append(d.Returns, ProductReturn{l.product.goods(l.returned), l.refunded})
		}
	}
	return d, nil
}

func (o *order) summary(b Bill) OrderSummary {
	return OrderSummary{Number: o.number, Customer: o.customer.name, State: o.state, Total: b.Total}
}

// IsWaiting tells if there is such an order and it waits.
func (s *Shop) IsWaiting(n OrderNumber) bool {
	o, err := s.order(n)
	return err == nil && o.state == Waiting
}
