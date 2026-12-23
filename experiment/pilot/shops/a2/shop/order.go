package shop

import (
	"fmt"
	"slices"
	"strings"
)

// State is where an order is, as it is written.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // to be placed, when there is enough of all that it has
	Placed    State = "placed"
	Sending   State = "sending" // a part has left, and a part has not
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

var states = []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled}

type order struct {
	number   int
	customer string
	state    State
	lines    []line // in the order they were added, one for each SKU
	code     Code   // or noCode
	// closed is the bill of when the order stopped being a draft. In a draft it is empty: see Shop.bill.
	closed bill
	toSend []parcel // what is reserved, one for each warehouse that has some, in the order in which they were made
	sent   []parcel // the parcel n is at n-1
	// returned is how much of each has come back. While there are any, the bill does not change: see Shop.cancel.
	returned map[SKU]Qty
}

type line struct {
	sku  SKU
	unit Unit // of the product
	qty  Qty
}

// howMany is the quantity as it is written.
func (l line) howMany() string { return l.unit.written(l.qty) }

// mustBe is the error of an order that is in none of these states.
func (o *order) mustBe(allowed ...State) error {
	if slices.Contains(allowed, o.state) {
		return nil
	}
	return fmt.Errorf("order %d is %s", o.number, o.state)
}

// written are the lines for the parcels sent, but for the first ones.
func (o *order) written(skip int) string {
	var b strings.Builder
	for i, p := range o.sent[skip:] {
		b.WriteString(p.written(skip + i + 1))
	}
	return b.String()
}

// left is how much of each has been sent, with what came back.
func (o *order) left() map[SKU]Qty {
	left := map[SKU]Qty{}
	for _, p := range o.sent {
		for _, l := range p.lines {
			left[l.sku] += l.qty
		}
	}
	return left
}

// keepSent leaves in the order only what has left, at the price that it had.
func (o *order) keepSent() {
	left := o.left()
	var lines []line
	for _, l := range o.lines {
		if qty := left[l.sku]; qty > 0 {
			l.qty = qty
			lines = append(lines, l)
		}
	}
	o.lines, o.closed, o.toSend = lines, o.closed.with(left), nil
}

// giveBack takes back this much of a product, and says what is given back for them.
func (o *order) giveBack(sku SKU, qty Qty) (Money, error) {
	i, err := o.mustHave(sku)
	if err != nil {
		return 0, err
	}
	if err := o.lines[i].unit.allows(sku, qty); err != nil {
		return 0, err
	}
	if o.returned[sku]+qty > o.left()[sku] {
		return 0, fmt.Errorf("not enough %s was sent", sku)
	}
	l := o.closed.lines[i]
	before := o.refund(l)
	o.returned[sku] += qty
	return o.refund(l) - before, nil
}

// refund is all that has been given back for a line of the bill.
func (o *order) refund(l billLine) Money { return l.total().share(o.returned[l.sku], l.qty) }

// writtenReturns has a line for each product with returns.
func (o *order) writtenReturns() string {
	var b strings.Builder
	for _, l := range o.closed.lines {
		if n := o.returned[l.sku]; n > 0 {
			fmt.Fprintf(&b, "returned %s %s %s\n", l.unit.written(n), l.sku, o.refund(l))
		}
	}
	return b.String()
}

// owed is what the customer has to pay for the order, less what was given back.
func (o *order) owed() Money {
	switch o.state {
	case Waiting, Placed, Sending, Shipped:
		return o.closed.total() - o.closed.sum(o.refund)
	default:
		return 0
	}
}

// mustHave is the index of the line of a SKU, or the error of not having it.
func (o *order) mustHave(sku SKU) (int, error) {
	i := o.lineOf(sku)
	if i < 0 {
		return i, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	return i, nil
}

// lineOf is the index of the line of a SKU, or -1.
func (o *order) lineOf(sku SKU) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

// add puts a line more, or more in the one that there is of its product.
func (o *order) add(l line) {
	if i := o.lineOf(l.sku); i >= 0 {
		o.lines[i].qty += l.qty
		return
	}
	o.lines = append(o.lines, l)
}
