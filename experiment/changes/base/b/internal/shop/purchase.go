package shop

import (
	"fmt"

	"shop/internal/amount"
)

// PurchaseNumber is the number of a purchase: 1, 2, 3...
type PurchaseNumber int

// PurchaseState is how far a purchase has gone.
type PurchaseState int

// The states of a purchase.
const (
	PurchaseAsked PurchaseState = iota
	PurchaseArriving
	PurchaseArrived
	PurchaseDropped
)

// String is the state as the commands write it.
func (s PurchaseState) String() string {
	switch s {
	case PurchaseAsked:
		return "asked"
	case PurchaseArriving:
		return "arriving"
	case PurchaseArrived:
		return "arrived"
	case PurchaseDropped:
		return "dropped"
	default:
		panic(fmt.Sprintf("purchase state %d", int(s)))
	}
}

// ParsePurchaseState is the state that a word names, if it is one.
func ParsePurchaseState(word string) (PurchaseState, bool) {
	for s := PurchaseAsked; s <= PurchaseDropped; s++ {
		if s.String() == word {
			return s, true
		}
	}
	return PurchaseAsked, false
}

// purchase is what the shop asked a supplier for.
type purchase struct {
	number    PurchaseNumber
	supplier  string
	product   *product
	warehouse Warehouse // to which it comes
	cost      amount.Money
	quantity  amount.Quantity // all that will come, if it was not dropped
	arrived   amount.Quantity
	dropped   bool // before anything arrived
}

func (p *purchase) state() PurchaseState {
	switch {
	case p.dropped:
		return PurchaseDropped
	case p.arrived == 0:
		return PurchaseAsked
	case p.arrived < p.quantity:
		return PurchaseArriving
	default:
		return PurchaseArrived
	}
}

// coming is how many are on their way.
func (p *purchase) coming() amount.Quantity {
	if p.dropped {
		return 0
	}
	return p.quantity - p.arrived
}

// onItsWay gives an error if nothing more of the purchase will come.
func (p *purchase) onItsWay() error {
	if p.coming() == 0 {
		return errPurchaseIs(p.number, p.state())
	}
	return nil
}
