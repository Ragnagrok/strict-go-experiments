package shop

import (
	"fmt"
	"slices"
	"strings"
)

type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // as if it was placed, but with nothing reserved: there is not enough
	Placed    State = "placed"
	Sending   State = "sending" // a part has left, and a part has not
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

// line is a quantity of a product.
type line struct {
	sku  string
	qty  Qty
	unit Unit // that of the product
}

func (l line) String() string { return fmt.Sprintf("%s %s", l.unit.text(l.qty), l.sku) }

// returned is all that came back of a line, and all that was given back for it.
type returned struct {
	qty    Qty
	refund Money
}

type order struct {
	n        int
	customer *customer
	state    State
	lines    []line // of a draft: one for each SKU, in the order they were added. Later they are the sales of sold
	code     string // of a draft: the name of the one it uses, or "". Later it is that of sold
	// sold is the bill when the order stopped being a draft. In a draft it is empty: see Shop.bill.
	sold    bill
	toSend  []lot // what is reserved for it, in the order of its lines
	parcels []parcel
	returns map[string]returned // by SKU, of those with any
}

// find gives the index of the line of the SKU, or -1.
func (o *order) find(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

func (o *order) add(l line) {
	if i := o.find(l.sku); i >= 0 {
		o.lines[i].qty += l.qty
		return
	}
	o.lines = append(o.lines, l)
}

// reserve places an order that waits, if there is enough in the warehouses of all that it has. If there is not, it changes
// nothing, and gives the first SKU that it lacks.
func (o *order) reserve(warehouses []*warehouse) (lacks string) {
	lots, lacks := allotAll(o.sold.lines(), warehouses)
	if lacks != "" {
		return lacks
	}
	for _, l := range lots {
		l.reserve()
	}
	o.toSend, o.state = lots, Placed
	return ""
}

// send makes a parcel of all that is to send from the warehouse, if there is any.
func (o *order) send(from *warehouse) (parcel, bool) {
	p := parcel{n: len(o.parcels) + 1, from: from.name, lines: nil}
	var left []lot
	for _, l := range o.toSend {
		if l.in != from {
			left = append(left, l)
			continue
		}
		l.leave()
		p.lines = append(p.lines, l.line)
	}
	if len(p.lines) == 0 {
		return p, false
	}
	o.toSend, o.parcels = left, append(o.parcels, p)
	o.state = Sending
	if len(left) == 0 {
		o.state = Shipped
	}
	return p, true
}

// release ends all that is reserved for it.
func (o *order) release() {
	for _, l := range o.toSend {
		l.release()
	}
	o.toSend = nil
}

// sent is how much has left of each SKU.
func (o *order) sent() map[string]Qty {
	qty := map[string]Qty{}
	for _, p := range o.parcels {
		for _, l := range p.lines {
			qty[l.sku] += l.qty
		}
	}
	return qty
}

// takeBack counts that much more as returned, and gives what is to give back for them.
func (o *order) takeBack(sku string, qty Qty) (Money, error) {
	sold, ok := o.sold.find(sku)
	if !ok {
		return 0, fmt.Errorf("order %d has no %s", o.n, sku)
	}
	if err := sold.unit.allows(sku, qty); err != nil {
		return 0, err
	}
	before := o.returns[sku]
	now := returned{qty: before.qty + qty, refund: 0}
	if now.qty > o.sent()[sku] {
		return 0, fmt.Errorf("not enough %s was sent", sku)
	}
	// Of all that came back, so that what is rounded each time does not add up.
	now.refund = sold.total().part(now.qty, sold.qty)
	o.returns[sku] = now
	return now.refund - before.refund, nil
}

// owed is what the customer has to pay for it, whatever they paid.
func (o *order) owed() Money {
	if o.state == Draft || o.state == Cancelled {
		return 0
	}
	owed := o.sold.total
	for _, r := range o.returns {
		owed -= r.refund
	}
	return owed
}

// show has the lines that show writes, with the bill that it is given.
func (o *order) show(b bill) string {
	var w strings.Builder
	fmt.Fprintf(&w, "order %d %s: %s\n%v", o.n, o.customer.name, o.state, b)
	for _, p := range o.parcels {
		w.WriteString(p.String())
	}
	for _, c := range b.charges {
		if r, ok := o.returns[c.sku]; ok {
			fmt.Fprintf(&w, "returned %v %v\n", line{sku: c.sku, qty: r.qty, unit: c.unit}, r.refund)
		}
	}
	return w.String()
}

// in is an error if the order is not in one of the states.
func (o *order) in(states ...State) error {
	if slices.Contains(states, o.state) {
		return nil
	}
	return fmt.Errorf("order %d is %s", o.n, o.state)
}
