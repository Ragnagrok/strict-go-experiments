package shop

import (
	"fmt"
	"slices"
	"strings"
)

// State is written as it is.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // to be placed, when there is enough of what it has
	Placed    State = "placed"
	Sending   State = "sending" // a part has left, and a part has not
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

var states = []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled}

// label is what the command product says of one, all of which it changes.
type label struct {
	name  string
	price Money
	tax   Percent
}

// product is what is sold; how many there are is in the warehouses.
type product struct {
	item
	label label
	bulk  map[Quantity]Money // the price of each, from a quantity
}

// priceFor is what each costs in a line of that many.
func (p *product) priceFor(qty Quantity) Money {
	reached, price := Quantity(0), p.label.price
	for from, bulkPrice := range p.bulk {
		if from <= qty && from > reached {
			reached, price = from, bulkPrice
		}
	}
	return price
}

type line struct {
	product *product
	qty     Quantity
}

type order struct {
	number   int
	customer *customer
	state    State
	lines    []line // those of the draft, in the order they were added, one for each product; after that they do not change, and fixed has what they cost
	code     usedCode
	fixed    bill      // that of the moment the order stopped being a draft; until then it is not used
	reserved []portion // what has not left, in the order of the lines
	parcels  []parcel
	returned map[string]Quantity // how many of each SKU came back, of what left
}

func newOrder(number int, customer *customer) *order {
	return &order{
		number: number, customer: customer, state: Draft, lines: nil, code: noCode{}, fixed: newBill(nil, noCode{}),
		reserved: nil, parcels: nil, returned: map[string]Quantity{},
	}
}

// mustBe is an error if the order is in none of the states.
func (o *order) mustBe(allowed ...State) error {
	if !slices.Contains(allowed, o.state) {
		return fmt.Errorf("order %d is %s", o.number, o.state)
	}
	return nil
}

// lineOf is the index of the line of a SKU, or -1.
func (o *order) lineOf(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.product.sku == sku })
}

func (o *order) add(p *product, qty Quantity) error {
	if err := p.check(qty); err != nil {
		return err
	}
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	if i := o.lineOf(p.sku); i >= 0 {
		o.lines[i].qty += qty
		return nil
	}
	o.lines = append(o.lines, line{product: p, qty: qty})
	return nil
}

func (o *order) remove(sku string) error {
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	i := o.lineOf(sku)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", o.number, sku)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

// use takes the place of the code that the order had.
func (o *order) use(c usedCode) error {
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	o.code = c
	return nil
}

// place reserves what the order has, or leaves it waiting if there is not enough, and then gives the line that says so.
func (o *order) place(warehouses []*warehouse) (string, error) {
	if err := o.mustBe(Draft); err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	if err := o.customer.mayOwe(o.billOfToday().total); err != nil {
		return "", err
	}
	o.leaveDraft(Waiting)
	if missing, ok := o.reserve(warehouses); !ok {
		return fmt.Sprintf("order %d waits for %s\n", o.number, missing), nil
	}
	return "", nil
}

// reserve is for an order that waits. It reserves each line, and the order is placed; or nothing if there is not enough for
// one, and then it gives the first SKU of which there is not, and false.
func (o *order) reserve(warehouses []*warehouse) (string, bool) {
	var chosen []portion // no line takes from what another chose: each is of another product
	for _, l := range o.lines {
		portions, ok := choose(warehouses, l.product.item, l.qty)
		if !ok {
			return l.product.sku, false
		}
		chosen = append(chosen, portions...)
	}
	for _, p := range chosen {
		p.reserve()
	}
	o.reserved = chosen
	o.state = Placed
	return "", true
}

// ship sends all that is left, and gives the lines of the parcels.
func (o *order) ship(warehouses []*warehouse) (string, error) {
	if err := o.mustBe(Placed, Sending); err != nil {
		return "", err
	}
	var sent strings.Builder
	for _, w := range warehouses {
		sent.WriteString(o.send(w))
	}
	return sent.String(), nil
}

// shipFrom sends what is left in one warehouse, and gives the line of the parcel.
func (o *order) shipFrom(w *warehouse) (string, error) {
	if err := o.mustBe(Placed, Sending); err != nil {
		return "", err
	}
	sent := o.send(w)
	if sent == "" {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, w.name)
	}
	return sent, nil
}

// send gives the line of the parcel, or nothing if the order has nothing reserved there.
func (o *order) send(w *warehouse) string {
	var leaving, staying []portion
	for _, p := range o.reserved {
		if p.from == w {
			leaving = append(leaving, p)
		} else {
			staying = append(staying, p)
		}
	}
	if len(leaving) == 0 {
		return ""
	}
	for _, p := range leaving {
		p.leave()
	}
	sent := parcel{number: len(o.parcels) + 1, from: w.name, portions: leaving}
	o.parcels = append(o.parcels, sent)
	o.reserved = staying
	o.state = Sending
	if len(staying) == 0 {
		o.state = Shipped
	}
	return sent.String()
}

func (o *order) cancel() error {
	if err := o.mustBe(Draft, Waiting, Placed, Sending); err != nil {
		return err
	}
	if len(o.returned) > 0 {
		return fmt.Errorf("order %d has returns", o.number)
	}
	if o.state == Draft {
		o.leaveDraft(Cancelled)
		return nil
	}
	for _, p := range o.reserved {
		p.release()
	}
	o.reserved = nil
	if o.state == Waiting || o.state == Placed {
		o.state = Cancelled
		return nil
	}
	o.fixed = newBill(o.sentLines(), o.code)
	o.state = Shipped
	return nil
}

// takeBack puts in a warehouse some of what was sent, and gives what is given back for it.
func (o *order) takeBack(sku string, qty Quantity, to *warehouse) (Money, error) {
	if err := o.mustBe(Sending, Shipped); err != nil {
		return 0, err
	}
	l, ok := o.fixed.lineOf(sku)
	if !ok {
		return 0, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	if err := l.check(qty); err != nil {
		return 0, err
	}
	before := o.returned[sku]
	if before+qty > o.sent()[sku] {
		return 0, fmt.Errorf("not enough %s was sent", sku)
	}
	o.returned[sku] = before + qty
	to.receive(sku, qty)
	return l.partFor(before+qty) - l.partFor(before), nil
}

// owed is what the customer has to pay for the order, less what was given back.
func (o *order) owed() Money {
	switch o.state {
	case Draft, Cancelled:
		return 0
	case Waiting, Placed, Sending, Shipped:
		owed := o.fixed.total
		for _, l := range o.fixed.lines {
			owed -= l.partFor(o.returned[l.sku])
		}
		return owed
	default:
		panic(fmt.Sprintf("no such state: %s", o.state))
	}
}

// sent is how many of each SKU left in the parcels, also those that came back.
func (o *order) sent() map[string]Quantity {
	sent := map[string]Quantity{}
	for _, parcel := range o.parcels {
		for _, p := range parcel.portions {
			sent[p.sku] += p.qty
		}
	}
	return sent
}

// sentLines are those of the fixed bill, with only what left in the parcels.
func (o *order) sentLines() []billLine {
	sent := o.sent()
	var lines []billLine
	for _, l := range o.fixed.lines {
		if qty := sent[l.sku]; qty > 0 {
			lines = append(lines, l.withQty(qty))
		}
	}
	return lines
}

// leaveDraft fixes the code and the bill, with what counts today.
func (o *order) leaveDraft(to State) {
	o.code = o.code.ofNow()
	o.fixed = o.billOfToday()
	o.state = to
}

func (o *order) billOfToday() bill {
	var lines []billLine
	for _, l := range o.lines {
		lines = append(lines, newBillLine(l.product.item, l.product.label, l.qty, l.product.priceFor(l.qty)))
	}
	return newBill(lines, o.code)
}

func (o *order) bill() bill {
	if o.state == Draft {
		return o.billOfToday()
	}
	return o.fixed
}

// summary is the line of the order in a list of them.
func (o *order) summary() string {
	return fmt.Sprintf("%d %s %s %s\n", o.number, o.customer.name, o.state, o.bill().total)
}

func (o *order) show() string {
	var s strings.Builder
	fmt.Fprintf(&s, "order %d %s: %s\n%s", o.number, o.customer.name, o.state, o.bill())
	for _, p := range o.parcels {
		s.WriteString(p.String())
	}
	for _, l := range o.fixed.lines {
		if qty := o.returned[l.sku]; qty > 0 {
			fmt.Fprintf(&s, "returned %s %s %s\n", l.write(qty), l.sku, l.partFor(qty))
		}
	}
	return s.String()
}
