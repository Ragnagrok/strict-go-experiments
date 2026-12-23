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

// draft is an order that is still being written. Its prices are those of today.
type draft struct {
	lines []draftLine
	code  CodeName // NoCode, if it has none
}

type draftLine struct {
	product  *product
	quantity amount.Quantity
}

func (d *draft) state() State { return Draft }

func (d *draft) due() amount.Money { return 0 }

func (d *draft) add(p *product, q amount.Quantity) {
	i := d.index(p.SKU)
	if i < 0 {
		d.lines = append(d.lines, draftLine{product: p, quantity: q})
		return
	}
	d.lines[i].quantity += q
}

// remove takes away the line of a product, and says if there was one.
func (d *draft) remove(sku SKU) bool {
	i := d.index(sku)
	if i < 0 {
		return false
	}
	d.lines = slices.Delete(d.lines, i, i+1)
	return true
}

func (d *draft) index(sku SKU) int {
	return slices.IndexFunc(d.lines, func(l draftLine) bool { return l.product.SKU == sku })
}

func (d *draft) items() []Item {
	items := make([]Item, 0, len(d.lines))
	for _, l := range d.lines {
		items = append(items, l.product.item(l.quantity))
	}
	return items
}

// agreement is an order that is no longer a draft. Its names, prices, taxes and code stay as they were at that moment.
type agreement struct {
	progress State // any but Draft
	lines    []*agreedLine
	code     Code
	parcels  []Parcel
}

type agreedLine struct {
	item     Item
	reserved []portion // what is still to be sent, in the order of the warehouses
	returned amount.Quantity
	refunded amount.Money
}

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

func newAgreement(progress State, items []Item, code Code) *agreement {
	lines := make([]*agreedLine, 0, len(items))
	for _, item := range items {
		lines = append(lines, &agreedLine{item: item, reserved: nil, returned: 0, refunded: 0})
	}
	return &agreement{progress: progress, lines: lines, code: code, parcels: nil}
}

func (a *agreement) state() State { return a.progress }

func (a *agreement) due() amount.Money {
	if a.progress == Cancelled {
		return 0
	}
	due := a.bill().Total()
	for _, l := range a.lines {
		due -= l.refunded
	}
	return due
}

func (a *agreement) bill() Bill {
	items := make([]Item, 0, len(a.lines))
	for _, l := range a.lines {
		items = append(items, l.item)
	}
	return charge(items, a.code)
}

func (a *agreement) hasReturns() bool {
	return slices.ContainsFunc(a.lines, func(l *agreedLine) bool { return l.returned > 0 })
}

// sent is how many of a product have left.
func (a *agreement) sent(sku SKU) amount.Quantity {
	var sent amount.Quantity
	for _, p := range a.parcels {
		for _, c := range p.Contents {
			if c.SKU == sku {
				sent += c.Quantity
			}
		}
	}
	return sent
}

// keepSent leaves in the order only what has left, which is then all of it.
func (a *agreement) keepSent() {
	var kept []*agreedLine
	for _, l := range a.lines {
		l.reserved = nil
		l.item.Quantity = a.sent(l.item.SKU)
		if l.item.Quantity > 0 {
			kept = append(kept, l)
		}
	}
	a.lines = kept
	a.progress = Shipped
}

// giveBack notes that this many more of a line came back, and says what is given back for them. What all of them get is
// counted together, so that the cents that are rounded are not lost.
func (a *agreement) giveBack(line int, q amount.Quantity) amount.Money {
	l := a.lines[line]
	paid := a.bill().Lines[line].Total()
	l.returned += q
	before := l.refunded
	l.refunded = paid.Share(l.returned, l.item.Quantity)
	return l.refunded - before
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

func (a *agreement) index(sku SKU) int {
	return slices.IndexFunc(a.lines, func(l *agreedLine) bool { return l.item.SKU == sku })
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
