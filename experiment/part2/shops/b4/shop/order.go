package shop

import (
	"fmt"
	"slices"
)

// State is that of an order.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // there was not enough to place it
	Placed    State = "placed"
	Sending   State = "sending" // a part has left, and a part has not
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

func allStates() []State { return []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled} }

// readState says false for a word that is not a state.
func readState(s string) (State, bool) {
	for _, state := range allStates() {
		if string(state) == s {
			return state, true
		}
	}
	return Draft, false
}

type line struct {
	product  *product
	quantity Quantity
	reserved map[string]Quantity // what has not left yet, by warehouse; none before it is placed
	returned Quantity            // of what left, how much came back
	refunded Money               // for all that came back
}

// left is how much is reserved, in all the warehouses.
func (l line) left() Quantity {
	sum := Quantity(0)
	for _, n := range l.reserved {
		sum += n
	}
	return sum
}

// release ends the reservations of the line.
func (l *line) release() {
	for w, n := range l.reserved {
		l.product.release(n, w)
	}
	l.reserved = map[string]Quantity{}
}

type order struct {
	number   int
	customer *customer
	state    State
	lines    []line // one at most for each product, in the order they were added
	code     usedCode
	parcels  []parcel // those that left
	agreed   bill     // of when it stopped being a draft, also if it had to wait; before that, it means nothing
}

func newOrder(number int, customer *customer) *order {
	return &order{
		number: number, customer: customer, state: Draft, lines: []line{}, code: noCode{}, parcels: []parcel{},
		agreed: newBill([]charge{}, "", noOffer()),
	}
}

// in is an error if the order is in none of these states.
func (o *order) in(allowed ...State) error {
	if !slices.Contains(allowed, o.state) {
		return fmt.Errorf("order %d is %s", o.number, o.state)
	}
	return nil
}

// find gives the index of the line of a product, or -1.
func (o *order) find(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.product.sku == sku })
}

func (o *order) add(p *product, quantity Quantity) error {
	if err := o.in(Draft); err != nil {
		return err
	}
	if i := o.find(p.sku); i >= 0 {
		o.lines[i].quantity += quantity
		return nil
	}
	o.lines = append(o.lines, line{product: p, quantity: quantity, reserved: map[string]Quantity{}, returned: 0, refunded: 0})
	return nil
}

func (o *order) remove(sku string) error {
	if err := o.in(Draft); err != nil {
		return err
	}
	i := o.find(sku)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", o.number, sku)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

// use changes the code of the order for this one.
func (o *order) use(c usedCode) error {
	if err := o.in(Draft); err != nil {
		return err
	}
	o.code = c
	return nil
}

// lacks gives the first product of which there is not enough for the order, or says false.
func (o *order) lacks() (string, bool) {
	for _, l := range o.lines {
		if l.quantity > l.product.total().free() {
			return l.product.sku, true
		}
	}
	return "", false
}

// place reserves what the order has in these warehouses, that are all, in their order. If there is not enough, the order waits.
func (o *order) place(warehouses []string) error {
	if err := o.in(Draft); err != nil {
		return err
	}
	if len(o.lines) == 0 {
		return fmt.Errorf("order %d is empty", o.number)
	}
	if err := o.customer.mayOwe(o.today().total()); err != nil {
		return err
	}
	o.leaveDraft(Waiting)
	o.placeIfEnough(warehouses)
	return nil
}

// placeIfEnough places an order that waits, and says whether it did. If there is not enough of a line, it changes nothing.
func (o *order) placeIfEnough(warehouses []string) bool {
	if _, lacks := o.lacks(); lacks {
		return false
	}
	for i, l := range o.lines {
		o.lines[i].reserved = l.product.reserve(l.quantity, warehouses)
	}
	o.state = Placed
	return true
}

// ship sends all that is left, from these warehouses, that are all, and gives the new parcels.
func (o *order) ship(warehouses []string) ([]parcel, error) {
	if err := o.in(Placed, Sending); err != nil {
		return nil, err
	}
	var sent []parcel
	for _, w := range warehouses {
		if p, ok := o.send(w); ok {
			sent = append(sent, p)
		}
	}
	return sent, nil
}

// shipFrom sends what is reserved in a warehouse, and gives its parcel.
func (o *order) shipFrom(warehouse string) ([]parcel, error) {
	if err := o.in(Placed, Sending); err != nil {
		return nil, err
	}
	p, ok := o.send(warehouse)
	if !ok {
		return nil, fmt.Errorf("order %d has nothing in %s", o.number, warehouse)
	}
	return []parcel{p}, nil
}

// send makes a parcel of what is reserved in a warehouse. It says false, and changes nothing, if there is nothing.
func (o *order) send(warehouse string) (parcel, bool) {
	p := parcel{number: len(o.parcels) + 1, from: warehouse, items: []item{}}
	for _, l := range o.lines {
		if n := l.reserved[warehouse]; n > 0 {
			l.product.send(n, warehouse)
			delete(l.reserved, warehouse)
			p.items = append(p.items, item{sku: l.product.sku, quantity: n, measure: l.product.measure})
		}
	}
	if len(p.items) == 0 {
		return p, false
	}
	o.parcels = append(o.parcels, p)
	o.state = Shipped
	if slices.ContainsFunc(o.lines, func(l line) bool { return l.left() > 0 }) {
		o.state = Sending
	}
	return p, true
}

func (o *order) cancel() error {
	if err := o.in(Draft, Waiting, Placed, Sending); err != nil {
		return err
	}
	if slices.ContainsFunc(o.lines, func(l line) bool { return l.returned > 0 }) {
		return fmt.Errorf("order %d has returns", o.number)
	}
	switch o.state {
	case Draft:
		o.leaveDraft(Cancelled)
	case Sending:
		o.keepWhatLeft()
		o.state = Shipped
	case Waiting, Placed, Shipped, Cancelled:
		for i := range o.lines {
			o.lines[i].release()
		}
		o.state = Cancelled
	}
	return nil
}

// takeBack returns some of what was sent to a warehouse, and gives the refund: that of all that came back by now, less what
// was given back before.
func (o *order) takeBack(sku string, quantity Quantity, warehouse string) (Money, error) {
	if err := o.in(Sending, Shipped); err != nil {
		return 0, err
	}
	i := o.find(sku)
	if i < 0 {
		return 0, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	l := &o.lines[i]
	if err := l.product.allows(quantity); err != nil {
		return 0, err
	}
	if quantity > l.quantity-l.left()-l.returned {
		return 0, fmt.Errorf("not enough %s was sent", sku)
	}
	l.product.receive(quantity, warehouse)
	l.returned += quantity
	before := l.refunded
	l.refunded = o.agreed.charges[i].total().share(l.returned, l.quantity)
	return l.refunded - before, nil
}

// owed is what the customer has to pay for the order, less what was given back.
func (o *order) owed() Money {
	switch o.state {
	case Waiting, Placed, Sending, Shipped:
		owed := o.agreed.total()
		for _, l := range o.lines {
			owed -= l.refunded
		}
		return owed
	case Draft, Cancelled:
	}
	return 0
}

// keepWhatLeft takes out of the order, and of its bill, what is still in the warehouses.
func (o *order) keepWhatLeft() {
	var lines []line
	quantities := map[string]Quantity{}
	for _, l := range o.lines {
		l.quantity -= l.left()
		l.release()
		if l.quantity > 0 {
			lines = append(lines, l)
			quantities[l.product.sku] = l.quantity
		}
	}
	o.lines, o.agreed = lines, o.agreed.only(quantities)
}

// leaveDraft fixes the bill, that from now on does not follow the products and the codes.
func (o *order) leaveDraft(to State) {
	o.agreed = o.today()
	o.state = to
}

// bill is that of today for a draft, and the agreed one after that.
func (o *order) bill() bill {
	if o.state == Draft {
		return o.today()
	}
	return o.agreed
}

// today is the bill with the products and the code as they are now.
func (o *order) today() bill {
	var charges []charge
	for _, l := range o.lines {
		p := l.product
		charges = append(charges, charge{
			sku: p.sku, name: p.terms.Name, quantity: l.quantity, measure: p.measure, price: p.price(l.quantity), discount: 0,
			tax: p.terms.Tax,
		})
	}
	switch c := o.code.(type) {
	case noCode:
		return newBill(charges, "", noOffer())
	case *code:
		return newBill(charges, c.name, c.offer)
	default:
		panic(fmt.Sprintf("no such code: %T", c))
	}
}

// summary is the line of the order in a list of them.
func (o *order) summary() string {
	return fmt.Sprintf("%d %s %s %v", o.number, o.customer.name, o.state, o.bill().total())
}

// returns has a line for each product of which some came back.
func (o *order) returns() []string {
	var lines []string
	for _, l := range o.lines {
		if l.returned > 0 {
			lines = append(lines, fmt.Sprintf("returned %s %s %v", l.product.measure.write(l.returned), l.product.sku, l.refunded))
		}
	}
	return lines
}

// show is the whole order, with its bill, its parcels and its returns.
func (o *order) show() []string {
	title := fmt.Sprintf("order %d %s: %s", o.number, o.customer.name, o.state)
	return slices.Concat([]string{title}, o.bill().lines(), parcelLines(o.parcels), o.returns())
}
