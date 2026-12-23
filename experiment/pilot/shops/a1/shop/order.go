package shop

import (
	"fmt"
	"slices"
	"strings"
)

type State int

const (
	Draft   State = iota
	Waiting       // for there to be enough of what it has, with nothing reserved
	Placed
	Sending // a part has left, and a part has not
	Shipped
	Cancelled
)

var allStates = []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled}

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
		panic(fmt.Sprintf("no such state: %d", int(s)))
	}
}

type product struct {
	sku   string
	name  string
	unit  Unit  // always the same
	price Money // of a unit or a kilo, without the tax
	tax   Percent
	bulk  map[Qty]Money // the price, from each quantity
}

// mustBeSoldBy is an error if the product is sold by the other unit.
func (p *product) mustBeSoldBy(u Unit) error {
	if p.unit != u {
		return fmt.Errorf("%s is sold by the %v", p.sku, p.unit)
	}
	return nil
}

// mustAllow is an error if there cannot be that much of the product.
func (p *product) mustAllow(qty Qty) error {
	if qty.isWhole() {
		return nil
	}
	return p.mustBeSoldBy(Kilo)
}

// priceFor is the price of a unit or a kilo in a line with this many.
func (p *product) priceFor(qty Qty) Money {
	price, reached := p.price, Qty(0)
	for from, bulkPrice := range p.bulk {
		if from <= qty && from > reached {
			price, reached = bulkPrice, from
		}
	}
	return price
}

type line struct {
	product  *product
	qty      Qty
	reserved []reservation // what is still to send, if the order is placed or sending
	returned Qty           // how many of those sent came back
	refunded Money         // all that was given back for them
}

// unsent is how many are still to send.
func (l line) unsent() Qty {
	sum := Qty(0)
	for _, r := range l.reserved {
		sum += r.qty
	}
	return sum
}

type order struct {
	number   int
	customer *customer
	state    State
	lines    []line // in the order they were added, with one at most for each product
	code     *code  // or nil
	agreed   bill   // once the order is not a draft, with the same lines
	parcels  []parcel
}

// bill is today's while the order is a draft, and after that the one agreed.
func (o *order) bill() bill {
	if o.state == Draft {
		return newBill(o.lines, o.code)
	}
	return o.agreed
}

// agree fixes the bill as it is now, if it was not before.
func (o *order) agree(to State) {
	o.agreed = o.bill()
	o.state = to
}

// reserve places the order, with these reservations for each line.
func (o *order) reserve(reservations [][]reservation) {
	for i := range o.lines {
		l := &o.lines[i]
		l.reserved = reservations[i]
		for _, r := range l.reserved {
			r.from.change(l.product, shelf{units: 0, reserved: r.qty})
		}
	}
	o.agree(Placed)
}

// send makes a parcel with what the order has reserved in a warehouse, and says false if that is nothing.
func (o *order) send(from *warehouse) (parcel, bool) {
	p, unsent := parcel{number: len(o.parcels) + 1, from: from.name, items: nil}, Qty(0)
	for i := range o.lines {
		l := &o.lines[i]
		if j := slices.IndexFunc(l.reserved, func(r reservation) bool { return r.from == from }); j >= 0 {
			qty := l.reserved[j].qty
			from.change(l.product, shelf{units: -qty, reserved: -qty})
			l.reserved = slices.Delete(l.reserved, j, j+1)
			p.items = append(p.items, parcelItem{sku: l.product.sku, unit: l.product.unit, qty: qty})
		}
		unsent += l.unsent()
	}
	if len(p.items) == 0 {
		return p, false
	}
	o.parcels = append(o.parcels, p)
	o.state = Sending
	if unsent == 0 {
		o.state = Shipped
	}
	return p, true
}

// cancel ends the reservations. If a part has left, the order is then only that part.
func (o *order) cancel() {
	if o.state == Draft || o.state == Waiting {
		o.agree(Cancelled)
		return
	}
	sent := make([]Qty, len(o.lines))
	for i := range o.lines {
		l := &o.lines[i]
		sent[i] = l.qty - l.unsent()
		for _, r := range l.reserved {
			r.from.change(l.product, shelf{units: 0, reserved: -r.qty})
		}
		l.reserved = nil
	}
	if o.state == Placed {
		o.state = Cancelled
		return
	}
	for i := range o.lines {
		o.lines[i].qty = sent[i]
	}
	o.lines = slices.DeleteFunc(o.lines, func(l line) bool { return l.qty == 0 })
	o.agreed = o.agreed.withQuantities(sent)
	o.state = Shipped
}

// takeBack puts in a warehouse some of what was sent of a line, given by its index, and gives what is refunded for it.
func (o *order) takeBack(i int, qty Qty, to *warehouse) Money {
	l := &o.lines[i]
	to.change(l.product, shelf{units: qty, reserved: 0})
	before := l.refunded
	l.returned += qty
	l.refunded = o.agreed.lines[i].total().share(int(l.returned), int(l.qty))
	return l.refunded - before
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l line) bool { return l.returned > 0 })
}

// charged is what the customer has to pay for the order, less what was given back.
func (o *order) charged() Money {
	if o.state == Draft || o.state == Cancelled {
		return 0
	}
	sum := o.agreed.total()
	for _, l := range o.lines {
		sum -= l.refunded
	}
	return sum
}

// find gives the index of the line of that SKU, or -1.
func (o *order) find(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.product.sku == sku })
}

// mustBe is an error if the order is in none of these states.
func (o *order) mustBe(states ...State) error {
	if !slices.Contains(states, o.state) {
		return fmt.Errorf("order %d is %v", o.number, o.state)
	}
	return nil
}

// summary is its line in the list of orders.
func (o *order) summary() string {
	return fmt.Sprintf("%d %s %v %v\n", o.number, o.customer.name, o.state, o.bill().total())
}

func (o *order) details() string {
	var s strings.Builder
	fmt.Fprintf(&s, "order %d %s: %v\n%v", o.number, o.customer.name, o.state, o.bill())
	for _, p := range o.parcels {
		s.WriteString(p.String())
	}
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&s, "returned %s %s %v\n", l.returned.in(l.product.unit), l.product.sku, l.refunded)
		}
	}
	return s.String()
}
