// Package shop has the products, what there is of each, the orders, the customers, and what each command answers.
//
// A line is read into a Command (command.go), and Shop.Do changes the shop with it. A new command is a type there, its case in
// readCommand, and its case in Do.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product  // by SKU
	codes      map[string]*code     // by name
	warehouses []*warehouse         // in the order they were made
	orders     []*order             // the order n is at n-1
	waiting    []*order             // those that wait, from the one that began to first
	customers  map[string]*customer // by name
}

func New() *Shop {
	return &Shop{products: map[string]*product{}, codes: map[string]*code{},
		warehouses: []*warehouse{newWarehouse(mainWarehouse)}, orders: []*order{}, waiting: []*order{}, customers: map[string]*customer{}}
}

const longestLine = 1 << 30

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(nil, longestLine)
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
	case UseNone:
		return "", s.useNone(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case ShipFrom:
		return s.shipFrom(c)
	case Cancel:
		return s.cancel(c)
	case Return:
		return s.takeBack(c)
	case Show:
		o, err := s.order(c.Order)
		if err != nil {
			return "", err
		}
		return o.details(), nil
	case Orders:
		return s.list(func(*order) bool { return true }), nil
	case OrdersIn:
		return s.list(func(o *order) bool { return o.state == c.State }), nil
	case Pay:
		return "", s.pay(c)
	case Balance:
		who, err := s.customer(c.Customer)
		if err != nil {
			return "", err
		}
		return who.balance(), nil
	case Customers:
		return s.balances(), nil
	case SetLimit:
		return "", s.setLimit(c)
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

func (s *Shop) order(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) warehouse(name string) (*warehouse, error) {
	i := slices.IndexFunc(s.warehouses, func(w *warehouse) bool { return w.name == name })
	if i < 0 {
		return nil, fmt.Errorf("no warehouse %s", name)
	}
	return s.warehouses[i], nil
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// customerFor is the customer of that name, who is a new one if there is none.
func (s *Shop) customerFor(name string) *customer {
	if c, ok := s.customers[name]; ok {
		return c
	}
	c := newCustomer(name)
	s.customers[name] = c
	return c
}

func (s *Shop) setProduct(c SetProduct) error {
	if p, ok := s.products[c.SKU]; ok {
		if p.unit != c.Unit {
			return errSoldBy(p.sku, p.unit)
		}
		p.offer = c.Offer
		return nil
	}
	s.products[c.SKU] = newProduct(c.SKU, c.Unit, c.Offer)
	return nil
}

func (s *Shop) setBulk(c SetBulk) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.allows(c.Qty); err != nil {
		return err
	}
	p.bulk[c.Qty] = c.Price
	return nil
}

// setCode changes the code there is, if there is one: the drafts that have it have the new one.
func (s *Shop) setCode(c SetCode) error {
	for _, sku := range c.Terms.SKUs {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	if old, ok := s.codes[c.Code]; ok {
		old.terms = c.Terms
		return nil
	}
	s.codes[c.Code] = &code{name: c.Code, terms: c.Terms}
	return nil
}

func (s *Shop) newWarehouse(c NewWarehouse) error {
	if _, err := s.warehouse(c.Warehouse); err == nil {
		return fmt.Errorf("warehouse %s exists", c.Warehouse)
	}
	s.warehouses = append(s.warehouses, newWarehouse(c.Warehouse))
	return nil
}

func (s *Shop) receive(c Receive) (string, error) {
	p, err := s.product(c.SKU)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := p.allows(c.Qty); err != nil {
		return "", err
	}
	w.have[p.sku] += c.Qty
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
	if err := p.allows(c.Qty); err != nil {
		return err
	}
	if c.Qty > from.free(p.sku) {
		return fmt.Errorf("not enough %s in %s", p.sku, from.name)
	}
	from.have[p.sku] -= c.Qty
	to.have[p.sku] += c.Qty
	return nil
}

func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p, ok := s.products[sku]
		if !ok {
			continue
		}
		var have, reserved Quantity
		for _, w := range s.warehouses {
			have += w.have[sku]
			reserved += w.reserved[sku]
		}
		b.WriteString(stockLine(sku, p.unit, have, reserved))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if w.have[sku] > 0 {
				b.WriteString("  " + stockLine(w.name, p.unit, w.have[sku], w.reserved[sku]))
			}
		}
	}
	return b.String()
}

func stockLine(name string, unit Unit, have, reserved Quantity) string {
	if reserved == 0 {
		return fmt.Sprintf("%s %s\n", name, unit.write(have))
	}
	return fmt.Sprintf("%s %s (%s reserved)\n", name, unit.write(have), unit.write(reserved))
}

// free is how many there are and are not reserved, in all the warehouses.
func (s *Shop) free(sku string) Quantity {
	var free Quantity
	for _, w := range s.warehouses {
		free += w.free(sku)
	}
	return free
}

func (s *Shop) newOrder(c NewOrder) string {
	who := s.customerFor(c.Customer)
	o := newOrder(len(s.orders)+1, who)
	s.orders = append(s.orders, o)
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
	if err := p.allows(c.Qty); err != nil {
		return err
	}
	if err := o.must(Draft); err != nil {
		return err
	}
	o.add(p, c.Qty)
	return nil
}

func (s *Shop) remove(c Remove) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if err := o.must(Draft); err != nil {
		return err
	}
	i := o.index(c.SKU)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", o.number, c.SKU)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

func (s *Shop) use(c Use) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	used, ok := s.codes[c.Code]
	if !ok {
		return fmt.Errorf("no code %s", c.Code)
	}
	if err := o.must(Draft); err != nil {
		return err
	}
	o.coupon = used
	return nil
}

func (s *Shop) useNone(c UseNone) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if err := o.must(Draft); err != nil {
		return err
	}
	o.coupon = noCode{}
	return nil
}

// place makes the order wait if there is not enough of what it has.
func (s *Shop) place(c Place) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	if err := o.must(Draft); err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.number)
	}
	if err := o.customer.mayOwe(o.bill().total()); err != nil {
		return "", err
	}
	if sku, lacks := s.lacks(o); lacks {
		o.become(Waiting)
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.number, sku), nil
	}
	o.place(pack(o.lines, s.warehouses))
	return "", nil
}

// lacks is the first SKU of the order of which there is not enough free, and false if there is enough of all.
func (s *Shop) lacks(o *order) (string, bool) {
	for _, l := range o.lines {
		if l.qty > s.free(l.product.sku) {
			return l.product.sku, true
		}
	}
	return "", false
}

// placeWaiting places the orders that wait and of which there is enough now, and writes which. It is for after each command that
// may leave more free.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var waiting []*order
	for _, o := range s.waiting {
		if _, lacks := s.lacks(o); lacks {
			waiting = append(waiting, o)
			continue
		}
		o.place(pack(o.lines, s.warehouses))
		fmt.Fprintf(&b, "order %d placed\n", o.number)
	}
	s.waiting = waiting
	return b.String()
}

func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	if err := o.must(Placed, Sending); err != nil {
		return "", err
	}
	return o.send(func(parcel) bool { return true }), nil
}

func (s *Shop) shipFrom(c ShipFrom) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := o.must(Placed, Sending); err != nil {
		return "", err
	}
	if !o.hasIn(w) {
		return "", fmt.Errorf("order %d has nothing in %s", o.number, w.name)
	}
	return o.send(func(p parcel) bool { return p.from == w }), nil
}

func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	if err := o.must(Draft, Waiting, Placed, Sending); err != nil {
		return "", err
	}
	if len(o.returned) > 0 {
		return "", fmt.Errorf("order %d has returns", o.number)
	}
	o.cancel()
	s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
	return s.placeWaiting(), nil
}

func (s *Shop) takeBack(c Return) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := o.must(Sending, Shipped); err != nil {
		return "", err
	}
	if !o.bill().has(c.SKU) {
		return "", fmt.Errorf("order %d has no %s", o.number, c.SKU)
	}
	p, err := s.product(c.SKU)
	if err != nil {
		return "", err
	}
	if err := p.allows(c.Qty); err != nil {
		return "", err
	}
	if o.returned[c.SKU].qty+c.Qty > o.left()[c.SKU] {
		return "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	refund := o.takeBack(c.SKU, c.Qty, w)
	return fmt.Sprintf("refund %v\n", refund) + s.placeWaiting(), nil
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

// balances is what each customer owes, in the order of their names.
func (s *Shop) balances() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		c, ok := s.customers[name]
		if !ok {
			continue
		}
		b.WriteString(c.balance())
	}
	return b.String()
}

func (s *Shop) list(wanted func(*order) bool) string {
	var b strings.Builder
	for _, o := range s.orders {
		if wanted(o) {
			b.WriteString(o.summary())
		}
	}
	return b.String()
}
