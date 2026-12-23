// Package shop reads commands and writes what they answer: words.go and command.go read a line into a Command, Shop.Do
// answers it, quantity.go has the quantities and what products are sold by, order.go has the products and the orders, with what can be done to each, warehouse.go what there is in each
// warehouse and what leaves it, code.go the codes, bill.go counts what an order
// costs, and customer.go what each customer owes.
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
	products   map[string]*product  // by SKU
	warehouses []*warehouse         // in the order they were made
	codes      map[string]*code     // by name
	orders     []*order             // the order n is at n-1
	customers  map[string]*customer // by name, those that have an order
	waiting    []*order             // from the one that began to wait first
}

func New() *Shop {
	return &Shop{
		products: map[string]*product{}, warehouses: []*warehouse{newWarehouse(mainWarehouse)}, codes: map[string]*code{}, orders: nil,
		customers: map[string]*customer{}, waiting: nil,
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

// isNothing is for the blank lines and the comments.
func isNothing(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text == "" || text[0] == '#'
}

var errCommand = errors.New("bad command")

// Do gives what a command answers: whole lines, or nothing.
func (s *Shop) Do(line string) (string, error) {
	command, ok := readCommand(line)
	if !ok {
		return "", errCommand
	}
	switch c := command.(type) {
	case SetProduct:
		return "", s.setProduct(item{sku: c.SKU, soldBy: c.SoldBy}, label{name: c.Name, price: c.Price, tax: c.Tax})
	case SetBulk:
		p, err := s.findProduct(c.SKU)
		if err != nil {
			return "", err
		}
		if err := p.check(c.Qty); err != nil {
			return "", err
		}
		p.bulk[c.Qty] = c.Price
		return "", nil
	case SetCode:
		for _, sku := range c.SKUs {
			if _, err := s.findProduct(sku); err != nil {
				return "", err
			}
		}
		s.setCode(c)
		return "", nil
	case Receive:
		p, err := s.findProduct(c.SKU)
		if err != nil {
			return "", err
		}
		w, err := s.findWarehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		if err := p.check(c.Qty); err != nil {
			return "", err
		}
		w.receive(p.sku, c.Qty)
		return s.placeWaiting(), nil
	case AddWarehouse:
		if _, err := s.findWarehouse(c.Name); err == nil {
			return "", fmt.Errorf("warehouse %s exists", c.Name)
		}
		s.warehouses = append(s.warehouses, newWarehouse(c.Name))
		return "", nil
	case Move:
		p, err := s.findProduct(c.SKU)
		if err != nil {
			return "", err
		}
		from, err := s.findWarehouse(c.From)
		if err != nil {
			return "", err
		}
		to, err := s.findWarehouse(c.To)
		if err != nil {
			return "", err
		}
		if err := p.check(c.Qty); err != nil {
			return "", err
		}
		return "", from.move(p.sku, c.Qty, to)
	case ListStock:
		return s.listStock(), nil
	case NewOrder:
		return fmt.Sprintf("order %d\n", s.addOrder(s.customerFor(c.Customer))), nil
	case AddLine:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		p, err := s.findProduct(c.SKU)
		if err != nil {
			return "", err
		}
		return "", o.add(p, c.Qty)
	case RemoveLine:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		return "", o.remove(c.SKU)
	case UseCode:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		used, err := s.findCode(c.Code)
		if err != nil {
			return "", err
		}
		return "", o.use(used)
	case UseNoCode:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		return "", o.use(noCode{})
	case Place:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		answer, err := o.place(s.warehouses)
		if err != nil {
			return "", err
		}
		if o.state == Waiting {
			s.waiting = append(s.waiting, o)
		}
		return answer, nil
	case Ship:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		return o.ship(s.warehouses)
	case ShipFrom:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		w, err := s.findWarehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		return o.shipFrom(w)
	case Return:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		w, err := s.findWarehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		refund, err := o.takeBack(c.SKU, c.Qty, w)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("refund %s\n", refund) + s.placeWaiting(), nil
	case Cancel:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		if err := o.cancel(); err != nil {
			return "", err
		}
		return s.placeWaiting(), nil
	case ShowOrder:
		o, err := s.findOrder(c.Order)
		if err != nil {
			return "", err
		}
		return o.show(), nil
	case ListOrders:
		var b strings.Builder
		for _, o := range s.orders {
			b.WriteString(o.summary())
		}
		return b.String(), nil
	case ListOrdersIn:
		var b strings.Builder
		for _, o := range s.orders {
			if o.state == c.State {
				b.WriteString(o.summary())
			}
		}
		return b.String(), nil
	case Pay:
		who, err := s.findCustomer(c.Customer)
		if err != nil {
			return "", err
		}
		who.paid += c.Amount
		return "", nil
	case SetLimit:
		who, err := s.findCustomer(c.Customer)
		if err != nil {
			return "", err
		}
		who.limit = c.Limit
		return "", nil
	case ShowBalance:
		who, err := s.findCustomer(c.Customer)
		if err != nil {
			return "", err
		}
		return who.balance(), nil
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

func (s *Shop) findWarehouse(name string) (*warehouse, error) {
	for _, w := range s.warehouses {
		if w.name == name {
			return w, nil
		}
	}
	return nil, fmt.Errorf("no warehouse %s", name)
}

func (s *Shop) findCode(name string) (*code, error) {
	c, ok := s.codes[name]
	if !ok {
		return nil, fmt.Errorf("no code %s", name)
	}
	return c, nil
}

func (s *Shop) findOrder(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) findCustomer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// customerFor is the customer of that name, a new one if there is none.
func (s *Shop) customerFor(name string) *customer {
	if c, ok := s.customers[name]; ok {
		return c
	}
	c := newCustomer(name)
	s.customers[name] = c
	return c
}

// addOrder gives the number of the new order.
func (s *Shop) addOrder(c *customer) int {
	o := newOrder(len(s.orders)+1, c)
	s.orders = append(s.orders, o)
	c.orders = append(c.orders, o)
	return o.number
}

// placeWaiting is for after there may be more of something. It places the orders that wait and no longer have to, and gives a
// line for each.
func (s *Shop) placeWaiting() string {
	var b strings.Builder
	var still []*order
	for _, o := range s.waiting {
		if o.state != Waiting { // it was cancelled
			continue
		}
		if _, ok := o.reserve(s.warehouses); ok {
			fmt.Fprintf(&b, "order %d placed\n", o.number)
		} else {
			still = append(still, o)
		}
	}
	s.waiting = still
	return b.String()
}

// setProduct is an error if there is one of that SKU that is sold by something else.
func (s *Shop) setProduct(i item, l label) error {
	if p, ok := s.products[i.sku]; ok {
		if p.soldBy != i.soldBy {
			return p.wrongMeasure()
		}
		p.label = l
		return nil
	}
	s.products[i.sku] = &product{item: i, label: l, bulk: map[Quantity]Money{}}
	return nil
}

// setCode changes the code there is, if there is one, for the drafts that use it.
func (s *Shop) setCode(c SetCode) {
	if old, ok := s.codes[c.Code]; ok {
		old.discount, old.skus = c.Discount, c.SKUs
		return
	}
	s.codes[c.Code] = &code{name: c.Code, discount: c.Discount, skus: c.SKUs}
}

func (s *Shop) listCustomers() string {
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

func (s *Shop) listStock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p, ok := s.products[sku]
		if !ok {
			continue
		}
		all := shelf{stock: 0, reserved: 0}
		for _, w := range s.warehouses {
			all = all.plus(w.shelves[sku])
		}
		fmt.Fprintf(&b, "%s %s\n", sku, all.write(p.item))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if here := w.shelves[sku]; here.stock > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w.name, here.write(p.item))
			}
		}
	}
	return b.String()
}
