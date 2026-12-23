package shop

import (
	"fmt"
	"slices"
)

type state string

const (
	draft     state = "draft"
	waiting   state = "waiting" // to be placed, when there is enough of all that it has
	placed    state = "placed"
	sending   state = "sending" // a part has left, and a part has not
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

var states = []state{draft, waiting, placed, sending, shipped, cancelled}

type order struct {
	number   int
	customer string
	state    state
	lines    []line   // in the order they were added, one for each SKU
	code     string   // of its discount, or "" if it has none
	given    discount // that of the code when the order stopped being a draft; before that, see Shop.discountOf
	parcels  []parcel // those that have left
}

type line struct {
	sku  string
	qty  quantity
	sold item // the product, at the price for qty, when the order stopped being a draft; before that, see Shop.itemOf
	// reserved is how much is reserved and has not left, by warehouse; there is none that is 0.
	reserved map[string]quantity
	returned quantity // how much of what has left came back
}

// sent is how much of a line has left, once the order has been placed.
func (l line) sent() quantity {
	n := l.qty
	for _, reserved := range l.reserved {
		n -= reserved
	}
	return n
}

// find is where the line of that SKU is, or -1.
func (o *order) find(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

// lineOf is where the line of that SKU is, which there has to be.
func (o *order) lineOf(sku string) (int, error) {
	i := o.find(sku)
	if i < 0 {
		return 0, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	return i, nil
}

// itemOf is the name, the price and the tax that a line of the order has: today's while it is a draft, and then those it was left with.
func (s *Shop) itemOf(o *order, l line) item {
	if o.state == draft {
		return s.products[l.sku].itemFor(l.qty)
	}
	return l.sold
}

// discountOf is the discount that the order has, today's or the one it was left with as in itemOf. Without a code, it takes nothing.
func (s *Shop) discountOf(o *order) discount {
	if o.state == draft {
		return s.codes[o.code]
	}
	return o.given
}

// close takes a draft to another state, with the names, the prices, the taxes and the discount of today.
func (s *Shop) close(o *order, to state) {
	for i, l := range o.lines {
		o.lines[i].sold = s.itemOf(o, l)
	}
	o.given = s.discountOf(o)
	o.state = to
}

// isSold says if the order is one that its customer has to pay.
func (o *order) isSold() bool {
	return o.state == waiting || o.state == placed || o.state == sending || o.state == shipped
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l line) bool { return l.returned > 0 })
}

// hasReserved says if the order has something reserved that has not left.
func (o *order) hasReserved() bool {
	return slices.ContainsFunc(o.lines, func(l line) bool { return len(l.reserved) > 0 })
}
