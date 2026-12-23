package shop

import (
	"fmt"
	"slices"
	"strings"
)

// State is that of an order, as it is written.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // there is not enough of what it has, and nothing is reserved for it
	Placed    State = "placed"
	Sending   State = "sending" // a part has left, and a part has not
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

func readState(s string) (State, bool) {
	switch s {
	case string(Draft):
		return Draft, true
	case string(Waiting):
		return Waiting, true
	case string(Placed):
		return Placed, true
	case string(Sending):
		return Sending, true
	case string(Shipped):
		return Shipped, true
	case string(Cancelled):
		return Cancelled, true
	}
	return "", false
}

type order struct {
	number   int
	customer *customer
	state    State
	lines    []*line // those of the draft, in the order they were added, one for each SKU; after it, look at the bill for what it has
	coupon   coupon
	fixed    bill                // that of the moment the order was no longer a draft; before, it says nothing
	reserved []parcel            // what is reserved, one for each warehouse that has some, in the order of the warehouses
	sent     []parcel            // the parcel n is at n-1
	returned map[string]returned // by SKU
}

// returned is all that came back of a line, and all that was given back for it.
type returned struct {
	qty    Quantity
	refund Money
}

type line struct {
	product *product
	qty     Quantity
}

// item is the line with the name, the price and the tax of now.
func (l *line) item() item {
	p := l.product
	return item{sku: p.sku, name: p.offer.Name, unit: p.unit, qty: l.qty, price: p.price(l.qty), tax: p.offer.Tax}
}

func newOrder(number int, customer *customer) *order {
	return &order{number: number, customer: customer, state: Draft, lines: []*line{}, coupon: noCode{}, fixed: newBill(nil, noCode{}),
		reserved: []parcel{}, sent: []parcel{}, returned: map[string]returned{}}
}

// must says what is wrong if the order is in none of these states.
func (o *order) must(states ...State) error {
	if !slices.Contains(states, o.state) {
		return fmt.Errorf("order %d is %s", o.number, o.state)
	}
	return nil
}

func (o *order) add(p *product, qty Quantity) {
	if i := o.index(p.sku); i >= 0 {
		o.lines[i].qty += qty
		return
	}
	o.lines = append(o.lines, &line{product: p, qty: qty})
}

// index is that of the line of a SKU, or -1.
func (o *order) index(sku string) int {
	return slices.IndexFunc(o.lines, func(l *line) bool { return l.product.sku == sku })
}

// become changes the state. A draft that is no longer one keeps the bill of now.
func (o *order) become(state State) {
	if o.state == Draft {
		o.fixed = o.bill()
	}
	o.state = state
}

// place reserves the parcels, which are all that the order has.
func (o *order) place(parcels []parcel) {
	for _, p := range parcels {
		p.reserve()
	}
	o.reserved = parcels
	o.become(Placed)
}

// hasIn says if the order has something reserved in the warehouse.
func (o *order) hasIn(w *warehouse) bool {
	return slices.ContainsFunc(o.reserved, func(p parcel) bool { return p.from == w })
}

// send makes the parcels that are reserved and wanted leave, and writes them.
func (o *order) send(wanted func(parcel) bool) string {
	before := len(o.sent)
	var reserved []parcel
	for _, p := range o.reserved {
		if !wanted(p) {
			reserved = append(reserved, p)
			continue
		}
		p.leave()
		o.sent = append(o.sent, p)
	}
	o.reserved = reserved
	if len(reserved) > 0 {
		o.become(Sending)
	} else {
		o.become(Shipped)
	}
	return parcelLines(before+1, o.sent[before:])
}

// cancel ends what is reserved. If a part has left, the order is that part, and it is shipped.
func (o *order) cancel() {
	for _, p := range o.reserved {
		p.release()
	}
	o.reserved = []parcel{}
	if o.state != Sending {
		o.become(Cancelled)
		return
	}
	o.fixed = o.fixed.only(o.left())
	o.become(Shipped)
}

// left is how many of each SKU have left, also those that came back.
func (o *order) left() map[string]Quantity {
	left := map[string]Quantity{}
	for _, p := range o.sent {
		for _, c := range p.content {
			left[c.sku] += c.qty
		}
	}
	return left
}

// takeBack is for what comes back to a warehouse, which has left before, and says what is given back for it.
func (o *order) takeBack(sku string, qty Quantity, to *warehouse) Money {
	before := o.returned[sku]
	now := returned{qty: before.qty + qty, refund: o.fixed.refund(sku, before.qty+qty)}
	o.returned[sku] = now
	to.have[sku] += qty
	return now.refund - before.refund
}

// owed is what the customer has to pay for the order, less what was given back.
func (o *order) owed() Money {
	switch o.state {
	case Draft, Cancelled:
		return 0
	case Waiting, Placed, Sending, Shipped:
	}
	owed := o.fixed.total()
	for _, r := range o.returned {
		owed -= r.refund
	}
	return owed
}

// bill is that of now for a draft, and that of the moment it was no longer one after that.
func (o *order) bill() bill {
	if o.state == Draft {
		items := make([]item, 0, len(o.lines))
		for _, l := range o.lines {
			items = append(items, l.item())
		}
		return newBill(items, o.coupon)
	}
	return o.fixed
}

// summary is its line in a list of orders.
func (o *order) summary() string {
	return fmt.Sprintf("%d %s %s %v\n", o.number, o.customer.name, o.state, o.bill().total())
}

// details is the order with its lines, what it costs, the parcels that have left, and what came back.
func (o *order) details() string {
	return fmt.Sprintf("order %d %s: %s\n%v%s%s", o.number, o.customer.name, o.state, o.bill(), parcelLines(1, o.sent), o.returnedLines())
}

func (o *order) returnedLines() string {
	var s strings.Builder
	for _, it := range o.bill().items {
		if r := o.returned[it.sku]; r.qty > 0 {
			fmt.Fprintf(&s, "returned %s %s %v\n", it.unit.write(r.qty), it.sku, r.refund)
		}
	}
	return s.String()
}
