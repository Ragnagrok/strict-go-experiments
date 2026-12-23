// Package shop has the products, what there is of each, the orders, and what each command answers.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strings"
)

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[SKU]*product
	warehouses []Warehouse // in the order in which they were made
	codes      map[Code]offer
	orders     []*order // the order n is at n-1
	waiting    []*order // those that are Waiting, from the one that began to wait first
	customers  map[string]*customer
}

func New() *Shop {
	return &Shop{
		products: map[SKU]*product{}, warehouses: []Warehouse{mainWarehouse}, codes: map[Code]offer{}, orders: nil,
		waiting: nil, customers: map[string]*customer{},
	}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(nil, math.MaxInt) // a line can be of any length
	for lines.Scan() {
		if isNothing(lines.Text()) {
			continue
		}
		answer, err := shop.Do(lines.Text())
		if err != nil {
			answer = fmt.Sprintf("error: %v\n", err)
		}
		if _, err := w.WriteString(answer); err != nil {
			return err
		}
	}
	return errors.Join(lines.Err(), w.Flush())
}

var errCommand = errors.New("bad command")

// Do is what a line that is not nothing answers.
func (s *Shop) Do(line string) (string, error) {
	command, ok := readCommand(line)
	if !ok {
		return "", errCommand
	}
	switch c := command.(type) {
	case SetProduct:
		return "", s.setProduct(c)
	case SetBulk:
		return "", s.setBulk(c)
	case SetCode:
		return "", s.setCode(c)
	case NewWarehouse:
		return "", s.newWarehouse(c)
	case Receive:
		return s.receive(c)
	case Move:
		return "", s.move(c)
	case Stock:
		return s.stock(), nil
	case NewOrder:
		return s.newOrder(c), nil
	case Add:
		return "", s.add(c)
	case Remove:
		return "", s.remove(c)
	case Use:
		return "", s.use(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case Cancel:
		return s.cancel(c)
	case Return:
		return s.takeBack(c)
	case Pay:
		return "", s.pay(c)
	case Balance:
		return s.balance(c)
	case Customers:
		return s.balances(), nil
	case SetLimit:
		return "", s.setLimit(c)
	case Show:
		return s.show(c)
	case Orders:
		return s.list(c), nil
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

func (s *Shop) product(sku SKU) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

// hasWarehouse is the error of a warehouse that there is not.
func (s *Shop) hasWarehouse(w Warehouse) error {
	if !slices.Contains(s.warehouses, w) {
		return fmt.Errorf("no warehouse %s", w)
	}
	return nil
}

func (s *Shop) order(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

// orderIn is an order that has to be in one of these states.
func (s *Shop) orderIn(n int, allowed ...State) (*order, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	return o, o.mustBe(allowed...)
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

func (s *Shop) setProduct(c SetProduct) error {
	l := label{name: c.Name, price: c.Price, tax: c.Tax}
	if p, ok := s.products[c.SKU]; ok {
		if p.unit != c.Unit {
			return p.unit.isHow(c.SKU)
		}
		p.label = l
		return nil
	}
	s.products[c.SKU] = newProduct(l, c.Unit)
	return nil
}

func (s *Shop) setBulk(c SetBulk) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return err
	}
	p.bulk[c.Qty] = c.Price
	return nil
}

func (s *Shop) setCode(c SetCode) error {
	for _, sku := range c.SKUs {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	s.codes[c.Code] = offer{discount: c.Discount, skus: c.SKUs}
	return nil
}

func (s *Shop) newWarehouse(c NewWarehouse) error {
	if slices.Contains(s.warehouses, c.Warehouse) {
		return fmt.Errorf("warehouse %s exists", c.Warehouse)
	}
	s.warehouses = append(s.warehouses, c.Warehouse)
	return nil
}

// receive writes the orders that waited and are placed.
func (s *Shop) receive(c Receive) (string, error) {
	p, err := s.product(c.SKU)
	if err != nil {
		return "", err
	}
	if err := s.hasWarehouse(c.To); err != nil {
		return "", err
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return "", err
	}
	p.at(c.To).there += c.Qty
	return s.placeWaiting(), nil
}

func (s *Shop) move(c Move) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	for _, w := range []Warehouse{c.From, c.To} {
		if err := s.hasWarehouse(w); err != nil {
			return err
		}
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return err
	}
	if p.at(c.From).free() < c.Qty {
		return fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	p.at(c.From).there -= c.Qty
	p.at(c.To).there += c.Qty
	return nil
}

func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		fmt.Fprintf(&b, "%s %s\n", sku, p.all().written(p.unit))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if there := *p.at(w); there.there > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w, there.written(p.unit))
			}
		}
	}
	return b.String()
}

func (s *Shop) newOrder(c NewOrder) string {
	o := &order{
		number: len(s.orders) + 1, customer: c.Customer, state: Draft, lines: nil, code: noCode,
		closed: newBill(nil, noCode, noOffer), toSend: nil, sent: nil, returned: map[SKU]Qty{},
	}
	s.orders = append(s.orders, o)
	who, ok := s.customers[c.Customer]
	if !ok {
		who = newCustomer(c.Customer)
		s.customers[c.Customer] = who
	}
	who.orders = append(who.orders, o)
	return fmt.Sprintf("order %d\n", o.number)
}

func (s *Shop) add(c Add) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return err
	}
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	o.add(line{sku: c.SKU, unit: p.unit, qty: c.Qty})
	return nil
}

func (s *Shop) remove(c Remove) error {
	o, err := s.orderIn(c.Order, Draft)
	if err != nil {
		return err
	}
	i, err := o.mustHave(c.SKU)
	if err != nil {
		return err
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

func (s *Shop) use(c Use) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if _, ok := s.codes[c.Code]; !ok && c.Code != noCode {
		return fmt.Errorf("no code %s", c.Code)
	}
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	o.code = c.Code
	return nil
}

// place leaves the order waiting if there is not enough of what it has, and writes so.
func (s *Shop) place(c Place) (string, error) {
	o, err := s.orderIn(c.Order, Draft)
	if err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	who, err := s.customer(o.customer)
	if err != nil {
		return "", err
	}
	if err := who.mayOwe(s.bill(o).total()); err != nil {
		return "", err
	}
	s.leaveDraft(o, Waiting)
	if lacks, ok := s.reserve(o); !ok {
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, lacks), nil
	}
	return "", nil
}

// reserve makes an order that is waiting a placed one. If there is not enough, it changes nothing and says false, with the first
// product that lacks.
func (s *Shop) reserve(o *order) (lacks SKU, ok bool) {
	parcels, lacks, ok := s.parcelsFor(o.lines)
	if !ok {
		return lacks, false
	}
	for _, p := range parcels {
		for _, l := range p.lines {
			s.products[l.sku].at(p.from).reserved += l.qty
		}
	}
	o.toSend, o.state = parcels, Placed
	return "", true
}

// placeWaiting places the orders that wait and of which there is now enough, and writes them. It goes after all that can leave
// more of a product free.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var still []*order
	for _, o := range s.waiting {
		if _, ok := s.reserve(o); !ok {
			still = append(still, o)
			continue
		}
		fmt.Fprintf(&b, "order %d placed\n", o.number)
	}
	s.waiting = still
	return b.String()
}

// parcelsFor is what each warehouse would send for these lines, each of another product, and changes nothing. If there is not
// enough, it says false, with the first product that lacks.
func (s *Shop) parcelsFor(lines []line) (parcels []parcel, lacks SKU, ok bool) {
	byWarehouse := map[Warehouse][]line{}
	for _, l := range lines {
		from, ok := s.products[l.sku].allot(l.qty, s.warehouses)
		if !ok {
			return nil, l.sku, false
		}
		for w, qty := range from {
			byWarehouse[w] = append(byWarehouse[w], line{sku: l.sku, unit: l.unit, qty: qty})
		}
	}
	for _, w := range s.warehouses {
		if lines := byWarehouse[w]; len(lines) > 0 {
			parcels = append(parcels, parcel{from: w, lines: lines})
		}
	}
	return parcels, "", true
}

// ship writes the parcels that it sends.
func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	if c.From != anyWarehouse {
		if err := s.hasWarehouse(c.From); err != nil {
			return "", err
		}
	}
	if err := o.mustBe(Placed, Sending); err != nil {
		return "", err
	}
	var now, later []parcel
	for _, p := range o.toSend {
		if c.From == anyWarehouse || c.From == p.from {
			now = append(now, p)
		} else {
			later = append(later, p)
		}
	}
	if len(now) == 0 {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.From)
	}
	for _, p := range now {
		for _, l := range p.lines {
			from := s.products[l.sku].at(p.from)
			from.there -= l.qty
			from.reserved -= l.qty
		}
	}
	before := len(o.sent)
	o.sent, o.toSend = append(o.sent, now...), later
	o.state = Shipped
	if len(later) > 0 {
		o.state = Sending
	}
	return o.written(before), nil
}

// cancel ends the reservations, and writes the orders that waited and are placed. An order of which a part has left stays with
// that part, as shipped.
func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.orderIn(c.Order, Draft, Waiting, Placed, Sending)
	if err != nil {
		return "", err
	}
	if len(o.returned) > 0 {
		return "", fmt.Errorf("order %d has returns", o.number)
	}
	for _, p := range o.toSend {
		for _, l := range p.lines {
			s.products[l.sku].at(p.from).reserved -= l.qty
		}
	}
	switch o.state {
	case Draft:
		s.leaveDraft(o, Cancelled)
	case Waiting:
		s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
		o.state = Cancelled
	case Sending:
		o.keepSent()
		o.state = Shipped
	default:
		o.toSend = nil
		o.state = Cancelled
	}
	return s.placeWaiting(), nil
}

// takeBack puts what the customer brings back in a warehouse, and writes what it gives back for it, and the orders that waited
// and are placed.
func (s *Shop) takeBack(c Return) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	if err := s.hasWarehouse(c.To); err != nil {
		return "", err
	}
	if err := o.mustBe(Sending, Shipped); err != nil {
		return "", err
	}
	refund, err := o.giveBack(c.SKU, c.Qty)
	if err != nil {
		return "", err
	}
	s.products[c.SKU].at(c.To).there += c.Qty
	return fmt.Sprintf("refund %s\n", refund) + s.placeWaiting(), nil
}

func (s *Shop) pay(c Pay) error {
	who, err := s.customer(c.Customer)
	if err != nil {
		return err
	}
	who.paid += c.Amount
	return nil
}

func (s *Shop) setLimit(c SetLimit) error {
	who, err := s.customer(c.Customer)
	if err != nil {
		return err
	}
	who.limit = c.Limit
	return nil
}

func (s *Shop) balance(c Balance) (string, error) {
	who, err := s.customer(c.Customer)
	if err != nil {
		return "", err
	}
	return who.balance(), nil
}

// balances has the line of each customer, by name.
func (s *Shop) balances() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(s.customers[name].balance())
	}
	return b.String()
}

// leaveDraft keeps in the order its bill of now, which no longer changes.
func (s *Shop) leaveDraft(o *order, to State) {
	o.closed = s.bill(o)
	o.state = to
}

// bill is what an order costs: with the names, the prices and the code of today if it is a draft.
func (s *Shop) bill(o *order) bill {
	if o.state != Draft {
		return o.closed
	}
	var lines []billLine
	for _, l := range o.lines {
		// Products are never taken away, and add checks that there is one.
		lines = append(lines, billLine{line: l, label: s.products[l.sku].labelFor(l.qty), taken: 0})
	}
	// Codes are never taken away, and use checks that there is one. That of noCode is noOffer.
	return newBill(lines, o.code, s.codes[o.code])
}

func (s *Shop) show(c Show) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("order %d %s: %s\n%s%s%s", o.number, o.customer, o.state, s.bill(o), o.written(0), o.writtenReturns()), nil
}

func (s *Shop) list(c Orders) string {
	var b strings.Builder
	for _, o := range s.orders {
		if slices.Contains(c.States, o.state) {
			fmt.Fprintf(&b, "%d %s %s %s\n", o.number, o.customer, o.state, s.bill(o).total())
		}
	}
	return b.String()
}
