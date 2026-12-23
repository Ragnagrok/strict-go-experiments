// Package shop has the products, the orders, and what each command answers.
//
// command.go reads a line into a Command, shop.go has what each one changes,
// place.go has how an order is placed, or waits, warehouse.go has where the
// products are, what is reserved and what leaves, returns.go has what comes back,
// quantity.go has how much of a product, bill.go counts what an order costs,
// account.go has what each customer owes, and report.go has what those that ask
// write.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
)

// Offer is what a product is called, what a unit or a kilo costs, and its tax.
type Offer struct {
	Name  string
	Price Money // without the tax
	Tax   Percent
}

type product struct {
	sku     string
	sold    Measure            // always the same
	offer   Offer              // that of today
	bulk    map[Quantity]Money // the price of each, from that quantity in a line
	shelves map[string]shelf   // by warehouse; one that is not here has none
}

// priceFor is what each costs in a line of that quantity.
func (p *product) priceFor(qty Quantity) Money {
	reached, price := Quantity(0), p.offer.Price
	for from, bulk := range p.bulk {
		if reached < from && from <= qty {
			reached, price = from, bulk
		}
	}
	return price
}

// State is where an order is, as it is written.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting" // to be placed, when there is enough
	Placed    State = "placed"
	Sending   State = "sending" // a part has left, and a part has not
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

func allStates() []State { return []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled} }

type line struct {
	product  *product
	qty      Quantity
	reserved map[string]Quantity // by warehouse, what has not left; none is 0
	returned Quantity            // of those that left
}

type order struct {
	number   int
	customer *customer
	state    State
	lines    []*line // in the order they were added, one for each product
	code     orderCode
	agreed   bill // once it is not a draft
	parcels  []parcel
}

// lineOf is the index of the line of that SKU, or -1.
func (o *order) lineOf(sku string) int {
	return slices.IndexFunc(o.lines, func(l *line) bool { return l.product.sku == sku })
}

func (o *order) findLine(sku string) (int, error) {
	i := o.lineOf(sku)
	if i < 0 {
		return 0, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	return i, nil
}

// bill is that of today for a draft, and after that the one agreed.
func (o *order) bill() bill {
	if o.state == Draft {
		return billOf(o.lines, o.code)
	}
	return o.agreed
}

// leaveDraft keeps the bill of today.
func (o *order) leaveDraft(to State) {
	o.agreed = o.bill()
	o.state = to
}

func (o *order) canSend() bool { return o.state == Placed || o.state == Sending }

func (o *order) wrongState() error { return fmt.Errorf("order %d is %s", o.number, o.state) }

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product
	warehouses []string // in the order they were made
	codes      map[string]*code
	orders     []*order             // the order n is at n-1
	waiting    []*order             // from the one that began to wait first
	customers  map[string]*customer // by name
}

func New() *Shop {
	return &Shop{products: map[string]*product{}, warehouses: []string{mainWarehouse},
		codes: map[string]*code{}, orders: nil, waiting: nil, customers: map[string]*customer{}}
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
		fmt.Fprint(w, answer)
	}
	return errors.Join(lines.Err(), w.Flush())
}

var errCommand = errors.New("bad command")

// Do is the answer to a line, which may be empty.
func (s *Shop) Do(text string) (string, error) {
	command, ok := readCommand(text)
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
	case ListStock:
		return s.stock(), nil
	case NewOrder:
		return s.newOrder(c), nil
	case AddLine:
		return "", s.addLine(c)
	case RemoveLine:
		return "", s.removeLine(c)
	case UseCode:
		return "", s.useCode(c)
	case UseNoCode:
		return "", s.useNoCode(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case ShipFrom:
		return s.shipFrom(c)
	case Cancel:
		return s.cancel(c)
	case ShowOrder:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		return o.show(), nil
	case ListOrders:
		return s.listOrders(c), nil
	case Return:
		return s.returnSent(c)
	case Pay:
		return "", s.pay(c)
	case SetLimit:
		return "", s.setLimit(c)
	case SetNoLimit:
		return "", s.setNoLimit(c)
	case ShowBalance:
		return s.balance(c)
	case ListCustomers:
		return s.listCustomers(), nil
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

func (s *Shop) findProduct(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (s *Shop) findOrder(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) checkWarehouse(name string) error {
	if !slices.Contains(s.warehouses, name) {
		return fmt.Errorf("no warehouse %s", name)
	}
	return nil
}

func (s *Shop) setProduct(c SetProduct) error {
	if p, ok := s.products[c.SKU]; ok {
		if p.sold != c.Sold {
			return p.wrongMeasure()
		}
		p.offer = c.Offer
		return nil
	}
	s.products[c.SKU] = &product{sku: c.SKU, sold: c.Sold, offer: c.Offer, bulk: map[Quantity]Money{}, shelves: map[string]shelf{}}
	return nil
}

func (s *Shop) setBulk(c SetBulk) error {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return err
	}
	if err := p.checkQuantity(c.From); err != nil {
		return err
	}
	p.bulk[c.From] = c.Price
	return nil
}

// setCode changes the code that there is, so that the drafts that use it follow.
func (s *Shop) setCode(c SetCode) error {
	for _, sku := range c.SKUs {
		if _, err := s.findProduct(sku); err != nil {
			return err
		}
	}
	if old, ok := s.codes[c.Code]; ok {
		old.discount, old.skus = c.Discount, c.SKUs
		return nil
	}
	s.codes[c.Code] = &code{name: c.Code, discount: c.Discount, skus: c.SKUs}
	return nil
}

func (s *Shop) newWarehouse(c NewWarehouse) error {
	if slices.Contains(s.warehouses, c.Name) {
		return fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.warehouses = append(s.warehouses, c.Name)
	return nil
}

func (s *Shop) receive(c Receive) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.At); err != nil {
		return "", err
	}
	if err := p.checkQuantity(c.Qty); err != nil {
		return "", err
	}
	p.arrive(c.At, c.Qty)
	return s.placeWaiting(), nil
}

func (s *Shop) move(c Move) error {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return err
	}
	if err := s.checkWarehouse(c.From); err != nil {
		return err
	}
	if err := s.checkWarehouse(c.To); err != nil {
		return err
	}
	if err := p.checkQuantity(c.Qty); err != nil {
		return err
	}
	if p.shelves[c.From].free() < c.Qty {
		return fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	p.arrive(c.From, -c.Qty)
	p.arrive(c.To, c.Qty)
	return nil
}

func (s *Shop) newOrder(c NewOrder) string {
	who := s.customerFor(c.Customer)
	o := &order{number: len(s.orders) + 1, customer: who, state: Draft, lines: nil,
		code: noCode{}, agreed: emptyBill(), parcels: nil}
	s.orders = append(s.orders, o)
	who.orders = append(who.orders, o)
	return fmt.Sprintf("order %d\n", o.number)
}

func (s *Shop) addLine(c AddLine) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return err
	}
	if err := p.checkQuantity(c.Qty); err != nil {
		return err
	}
	if o.state != Draft {
		return o.wrongState()
	}
	if i := o.lineOf(c.SKU); i >= 0 {
		o.lines[i].qty += c.Qty
		return nil
	}
	o.lines = append(o.lines, &line{product: p, qty: c.Qty, reserved: map[string]Quantity{}, returned: 0})
	return nil
}

func (s *Shop) removeLine(c RemoveLine) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	if o.state != Draft {
		return o.wrongState()
	}
	i, err := o.findLine(c.SKU)
	if err != nil {
		return err
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

func (s *Shop) useCode(c UseCode) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	used, ok := s.codes[c.Code]
	if !ok {
		return fmt.Errorf("no code %s", c.Code)
	}
	if o.state != Draft {
		return o.wrongState()
	}
	o.code = used
	return nil
}

func (s *Shop) useNoCode(c UseNoCode) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	if o.state != Draft {
		return o.wrongState()
	}
	o.code = noCode{}
	return nil
}

func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if !o.canSend() {
		return "", o.wrongState()
	}
	return listParcels(o.send(s.warehouses)), nil
}

func (s *Shop) shipFrom(c ShipFrom) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.From); err != nil {
		return "", err
	}
	if !o.canSend() {
		return "", o.wrongState()
	}
	if !o.hasReservedIn(c.From) {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.From)
	}
	return listParcels(o.send([]string{c.From})), nil
}

func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	switch o.state {
	case Draft:
		o.leaveDraft(Cancelled)
	case Waiting:
		s.stopWaiting(o)
		o.state = Cancelled
	case Placed:
		for _, l := range o.lines {
			l.releaseAll()
		}
		o.state = Cancelled
	case Sending:
		if o.hasReturns() {
			return "", fmt.Errorf("order %d has returns", o.number)
		}
		o.keepSent()
	case Shipped, Cancelled:
		return "", o.wrongState()
	}
	return s.placeWaiting(), nil
}
