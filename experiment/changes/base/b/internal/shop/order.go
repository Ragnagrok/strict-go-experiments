package shop

import (
	"fmt"
	"slices"

	"shop/internal/amount"
)

// OrderNumber is the number of an order: 1, 2, 3...
type OrderNumber int

// State is how far an order has gone.
type State int

// The states of an order.
const (
	Draft State = iota
	Waiting
	Placed
	Sending
	Shipped
	Cancelled
)

// String is the state as the commands write it.
func (s State) String() string {
	switch s {
	case Draft:
		return "draft"
	case Waiting:
		return "waiting"
	case Placed:
		return "placed"
	case Sending:
		return "sending"
	case Shipped:
		return "shipped"
	case Cancelled:
		return "cancelled"
	default:
		panic(fmt.Sprintf("state %d", int(s)))
	}
}

// open says if an order in this state still has something to be sent.
func (s State) open() bool {
	return s == Waiting || s == Placed || s == Sending
}

// ParseState is the state that a word names, if it is one.
func ParseState(word string) (State, bool) {
	for s := Draft; s <= Cancelled; s++ {
		if s.String() == word {
			return s, true
		}
	}
	return Draft, false
}

// order is what a customer asks for.
type order struct {
	number   OrderNumber
	customer *customer
	stage    stage
}

// stage is what an order has: a *draft, that changes with the shop, or an *agreement, that does not.
type stage interface {
	state() State
	// due is what the customer owes for it, less what was given back.
	due() amount.Money
}

func (s *Shop) order(n OrderNumber) (*order, error) {
	if n < 1 || int(n) > len(s.orders) {
		return nil, errNoOrder(n)
	}
	return s.orders[n-1], nil
}

// draft is the order as a draft, or the error that it is not one.
func (o *order) draft() (*draft, error) {
	d, ok := o.stage.(*draft)
	if !ok {
		return nil, errOrderIs(o.number, o.stage.state())
	}
	return d, nil
}

// agreement is what was agreed in an order that has to be in one of these states, or the error that it is not.
func (o *order) agreement(states ...State) (*agreement, error) {
	a, ok := o.stage.(*agreement)
	if !ok || !slices.Contains(states, a.progress) {
		return nil, errOrderIs(o.number, o.stage.state())
	}
	return a, nil
}
