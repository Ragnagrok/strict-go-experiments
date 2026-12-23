// Package shop has the products, the orders, and what each command answers.
//
// command.go reads a line into a Command, order.go has the products and the orders, quantity.go how much of a product
// can be sold and how it is written, warehouse.go what there is of each product in each place, bill.go counts what an order
// costs, with its discount and its taxes, account.go what each customer owes, and here is what each command does.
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
	products   map[string]*product
	codes      map[string]*code
	customers  map[string]*customer
	warehouses []*warehouse // in the order in which they were made
	orders     []*order     // the number of each is its index and one more
	waiting    []*order     // those in that state, from the one that began to wait first
}

func New() *Shop {
	return &Shop{products: map[string]*product{}, codes: map[string]*code{}, customers: map[string]*customer{},
		warehouses: []*warehouse{newWarehouse(mainWarehouse)}, orders: nil, waiting: nil}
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
		if _, err := io.WriteString(w, answer); err != nil {
			return err
		}
	}
	return errors.Join(lines.Err(), w.Flush())
}

var errCommand = errors.New("bad command")

// Do answers a line that is not blank nor a comment.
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
	case UseCode:
		return "", s.useCode(c)
	case AddWarehouse:
		return "", s.addWarehouse(c)
	case Receive:
		return s.receive(c)
	case Move:
		return "", s.move(c)
	case Stock:
		return s.stock(), nil
	case OpenOrder:
		return s.openOrder(c), nil
	case AddLine:
		return "", s.addLine(c)
	case RemoveLine:
		return "", s.removeLine(c)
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
	case SetLimit:
		return "", s.setLimit(c)
	case Balance:
		k, err := s.customer(c.Customer)
		if err != nil {
			return "", err
		}
		return k.balance(), nil
	case Customers:
		return s.balances(), nil
	case Show:
		o, err := s.order(c.Order)
		if err != nil {
			return "", err
		}
		return o.details(), nil
	case Orders:
		return s.list(c), nil
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

func (s *Shop) product(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (s *Shop) warehouse(name string) (*warehouse, error) {
	i := slices.IndexFunc(s.warehouses, func(w *warehouse) bool { return w.name == name })
	if i < 0 {
		return nil, fmt.Errorf("no warehouse %s", name)
	}
	return s.warehouses[i], nil
}

func (s *Shop) customer(name string) (*customer, error) {
	k, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return k, nil
}

func (s *Shop) order(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

// orderIn is the order of that number, if it is in one of these states.
func (s *Shop) orderIn(n int, states ...State) (*order, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	return o, o.mustBe(states...)
}

func (s *Shop) setProduct(c SetProduct) error {
	p, ok := s.products[c.SKU]
	if !ok {
		p = &product{sku: c.SKU, unit: c.Unit, bulk: map[Qty]Money{}}
		s.products[c.SKU] = p
	}
	if err := p.mustBeSoldBy(c.Unit); err != nil {
		return err
	}
	p.name, p.price, p.tax = c.Name, c.Price, c.Tax
	return nil
}

func (s *Shop) setBulk(c SetBulk) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.mustAllow(c.Qty); err != nil {
		return err
	}
	p.bulk[c.Qty] = c.Price
	return nil
}

// setCode changes the code in its place, for the drafts that have it.
func (s *Shop) setCode(c SetCode) error {
	var products []*product
	for _, sku := range c.SKUs {
		p, err := s.product(sku)
		if err != nil {
			return err
		}
		products = append(products, p)
	}
	k, ok := s.codes[c.Code]
	if !ok {
		k = &code{name: c.Code}
		s.codes[c.Code] = k
	}
	k.discount, k.products = c.Discount, products
	return nil
}

func (s *Shop) useCode(c UseCode) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	var k *code // nil for none
	if c.Code != "" {
		known, ok := s.codes[c.Code]
		if !ok {
			return fmt.Errorf("no code %s", c.Code)
		}
		k = known
	}
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	o.code = k
	return nil
}

func (s *Shop) addWarehouse(c AddWarehouse) error {
	if _, err := s.warehouse(c.Name); err == nil {
		return fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.warehouses = append(s.warehouses, newWarehouse(c.Name))
	return nil
}

// receive answers with the orders that no longer wait.
func (s *Shop) receive(c Receive) (string, error) {
	p, err := s.product(c.SKU)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := p.mustAllow(c.Qty); err != nil {
		return "", err
	}
	w.change(p, shelf{units: c.Qty, reserved: 0})
	return s.placeWaiting(), nil
}

func (s *Shop) move(c Move) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	from, err := s.warehouse(c.From)
	if err != nil {
		return err
	}
	to, err := s.warehouse(c.To)
	if err != nil {
		return err
	}
	if err := p.mustAllow(c.Qty); err != nil {
		return err
	}
	if from.shelves[p].free() < c.Qty {
		return fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	from.change(p, shelf{units: -c.Qty, reserved: 0})
	to.change(p, shelf{units: c.Qty, reserved: 0})
	return nil
}

func (s *Shop) stock() string {
	var out strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p, all := s.products[sku], shelf{units: 0, reserved: 0}
		for _, w := range s.warehouses {
			all = all.plus(w.shelves[p])
		}
		fmt.Fprintf(&out, "%s %s\n", sku, all.in(p.unit))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if here := w.shelves[p]; here.units > 0 {
				fmt.Fprintf(&out, "  %s %s\n", w.name, here.in(p.unit))
			}
		}
	}
	return out.String()
}

func (s *Shop) openOrder(c OpenOrder) string {
	k, ok := s.customers[c.Customer]
	if !ok {
		k = &customer{name: c.Customer}
		s.customers[c.Customer] = k
	}
	o := &order{number: len(s.orders) + 1, customer: k, state: Draft}
	s.orders, k.orders = append(s.orders, o), append(k.orders, o)
	return fmt.Sprintf("order %d\n", o.number)
}

func (s *Shop) addLine(c AddLine) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.mustAllow(c.Qty); err != nil {
		return err
	}
	if err := o.mustBe(Draft); err != nil {
		return err
	}
	if i := o.find(c.SKU); i >= 0 {
		o.lines[i].qty += c.Qty
		return nil
	}
	o.lines = append(o.lines, line{product: p, qty: c.Qty})
	return nil
}

func (s *Shop) removeLine(c RemoveLine) error {
	o, err := s.orderIn(c.Order, Draft)
	if err != nil {
		return err
	}
	i := o.find(c.SKU)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", o.number, c.SKU)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

// place answers only if the order has to wait.
func (s *Shop) place(c Place) (string, error) {
	o, err := s.orderIn(c.Order, Draft)
	if err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	if err := o.customer.mayOwe(o.customer.owes() + o.bill().total()); err != nil {
		return "", err
	}
	reservations, lacking := s.allocateAll(o)
	if lacking != nil {
		o.agree(Waiting)
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, lacking.sku), nil
	}
	o.reserve(reservations)
	return "", nil
}

// allocateAll says from where each line of an order would be taken, or else the first product of which there is not enough.
// It reserves nothing.
func (s *Shop) allocateAll(o *order) (reservations [][]reservation, lacking *product) {
	for _, l := range o.lines { // each is of another product, so one does not take from what is free for the next
		parts, ok := allocate(s.warehouses, l.product, l.qty)
		if !ok {
			return nil, l.product
		}
		reservations = append(reservations, parts)
	}
	return reservations, nil
}

// placeWaiting places the orders that wait and of which there is now enough, and answers which. It goes after whatever
// may leave more of a product free.
func (s *Shop) placeWaiting() string {
	var out strings.Builder
	var still []*order
	for _, o := range s.waiting {
		reservations, lacking := s.allocateAll(o)
		if lacking != nil {
			still = append(still, o)
			continue
		}
		o.reserve(reservations)
		fmt.Fprintf(&out, "order %d placed\n", o.number)
	}
	s.waiting = still
	return out.String()
}

// ship answers with the parcels that it sends.
func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	from := s.warehouses
	if c.Warehouse != "" {
		w, err := s.warehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		from = []*warehouse{w}
	}
	if err := o.mustBe(Placed, Sending); err != nil {
		return "", err
	}
	var out strings.Builder
	for _, w := range from {
		if p, ok := o.send(w); ok {
			out.WriteString(p.String())
		}
	}
	if out.Len() == 0 { // only with a warehouse: an order in these states has something to send
		return "", fmt.Errorf("order %d has nothing in %s", o.number, c.Warehouse)
	}
	return out.String(), nil
}

// cancel answers with the orders that no longer wait.
func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.orderIn(c.Order, Draft, Waiting, Placed, Sending)
	if err != nil {
		return "", err
	}
	if o.hasReturns() {
		return "", fmt.Errorf("order %d has returns", o.number)
	}
	o.cancel()
	s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
	return s.placeWaiting(), nil
}

// takeBack answers with what is refunded, and the orders that no longer wait.
func (s *Shop) takeBack(c Return) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := o.mustBe(Sending, Shipped); err != nil {
		return "", err
	}
	i := o.find(c.SKU)
	if i < 0 {
		return "", fmt.Errorf("order %d has no %s", o.number, c.SKU)
	}
	l := o.lines[i]
	if err := l.product.mustAllow(c.Qty); err != nil {
		return "", err
	}
	if l.returned+c.Qty > l.qty-l.unsent() {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	refund := o.takeBack(i, c.Qty, w)
	return fmt.Sprintf("refund %v\n", refund) + s.placeWaiting(), nil
}

func (s *Shop) pay(c Pay) error {
	k, err := s.customer(c.Customer)
	if err != nil {
		return err
	}
	k.paid += c.Amount
	return nil
}

func (s *Shop) setLimit(c SetLimit) error {
	k, err := s.customer(c.Customer)
	if err != nil {
		return err
	}
	k.limit = c.Limit
	return nil
}

func (s *Shop) balances() string {
	var out strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		out.WriteString(s.customers[name].balance())
	}
	return out.String()
}

func (s *Shop) list(c Orders) string {
	var out strings.Builder
	for _, o := range s.orders {
		if slices.Contains(c.States, o.state) {
			out.WriteString(o.summary())
		}
	}
	return out.String()
}
