package shop

import (
	"slices"

	"shop/internal/amount"
)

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
	sent     amount.Quantity
	returned amount.Quantity
	refunded amount.Money
}

func newAgreement(progress State, items []Item, code Code) *agreement {
	lines := make([]*agreedLine, 0, len(items))
	for _, item := range items {
		lines = append(lines, &agreedLine{item: item, reserved: nil, sent: 0, returned: 0, refunded: 0})
	}
	return &agreement{progress: progress, lines: lines, code: code, parcels: nil}
}

func (a *agreement) state() State { return a.progress }

func (a *agreement) due() amount.Money {
	if !a.owed() {
		return 0
	}
	due := a.bill().Total()
	for _, l := range a.lines {
		due -= l.refunded
	}
	return due
}

func (a *agreement) owed() bool {
	return a.progress != Cancelled
}

func (a *agreement) bill() Bill {
	items := make([]Item, 0, len(a.lines))
	for _, l := range a.lines {
		items = append(items, l.item)
	}
	return charge(items, a.code)
}

func (a *agreement) index(sku SKU) int {
	return slices.IndexFunc(a.lines, func(l *agreedLine) bool { return l.item.SKU == sku })
}

func (a *agreement) hasReturns() bool {
	return slices.ContainsFunc(a.lines, func(l *agreedLine) bool { return l.returned > 0 })
}

// keepSent leaves in the order only what has left, which is then all of it.
func (a *agreement) keepSent() {
	var kept []*agreedLine
	for _, l := range a.lines {
		if l.sent > 0 {
			l.item.Quantity = l.sent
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
	before := l.refunded
	l.returned += q
	l.refunded = paid.Share(l.returned, l.item.Quantity)
	return l.refunded - before
}
