package shop

import (
	"slices"

	"shop/internal/amount"
)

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

// Waits says if there is an order of this number, and it waits.
func (s *Shop) Waits(n OrderNumber) bool {
	o, err := s.order(n)
	if err != nil {
		return false
	}
	return o.stage.state() == Waiting
}

func (s *Shop) view(o *order) OrderView {
	v := OrderView{
		Number:   o.number,
		Customer: o.customer.name,
		State:    o.stage.state(),
		Bill:     Bill{Lines: nil, Code: NoCode, Discount: 0},
		Parcels:  nil,
		Returns:  nil,
	}
	switch stage := o.stage.(type) {
	case *draft:
		v.Bill = charge(s.items(stage, o.customer), s.code(stage.code))
	case *agreement:
		v.Bill = stage.bill()
		v.Parcels = slices.Clone(stage.parcels)
		v.Returns = stage.returns()
	}
	return v
}

// returns is what came back of each line of which something did.
func (a *agreement) returns() []ReturnView {
	var returns []ReturnView
	for _, l := range a.lines {
		if l.returned > 0 {
			returned := Content{SKU: l.item.SKU, Measure: l.item.Measure, Quantity: l.returned}
			returns = append(returns, ReturnView{Returned: returned, Refunded: l.refunded})
		}
	}
	return returns
}
