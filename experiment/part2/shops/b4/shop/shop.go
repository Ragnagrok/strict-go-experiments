// Package shop reads commands and writes what they answer.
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
	codes      map[string]*code     // by name
	orders     []*order             // the order n is at n-1
	waiting    []*order             // those that wait, from the one that began first
	customers  map[string]*customer // by name
	warehouses []string             // in the order in which they were made
}

// mainWarehouse is there from the start.
const mainWarehouse = "MAIN"

func New() *Shop {
	return &Shop{
		products: map[string]*product{}, codes: map[string]*code{}, orders: []*order{}, waiting: []*order{},
		customers: map[string]*customer{}, warehouses: []string{mainWarehouse},
	}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(nil, math.MaxInt) // a line may be of any length
	for lines.Scan() {
		if isNothing(lines.Text()) {
			continue
		}
		answer, err := shop.Do(lines.Text())
		if err != nil {
			answer = []string{fmt.Sprintf("error: %v", err)}
		}
		for _, l := range answer {
			fmt.Fprintln(w, l)
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return w.Flush()
}

var errCommand = errors.New("bad command")

// Do gives the lines that a command answers.
func (s *Shop) Do(text string) ([]string, error) {
	command, ok := readCommand(text)
	if !ok {
		return nil, errCommand
	}
	switch c := command.(type) {
	case SetProduct:
		return nil, s.setProduct(c.SKU, c.Measure, c.Terms)
	case AddWarehouse:
		if slices.Contains(s.warehouses, c.Warehouse) {
			return nil, fmt.Errorf("warehouse %s exists", c.Warehouse)
		}
		s.warehouses = append(s.warehouses, c.Warehouse)
		return nil, nil
	case Receive:
		p, err := s.product(c.SKU)
		if err != nil {
			return nil, err
		}
		if err := s.haveWarehouses(c.Warehouse); err != nil {
			return nil, err
		}
		if err := p.allows(c.Quantity); err != nil {
			return nil, err
		}
		p.receive(c.Quantity, c.Warehouse)
		return s.placeWaiting(), nil
	case Move:
		p, err := s.product(c.SKU)
		if err != nil {
			return nil, err
		}
		if err := s.haveWarehouses(c.From, c.To); err != nil {
			return nil, err
		}
		if err := p.allows(c.Quantity); err != nil {
			return nil, err
		}
		return nil, p.move(c.Quantity, c.From, c.To)
	case SetBulk:
		p, err := s.product(c.SKU)
		if err != nil {
			return nil, err
		}
		if err := p.allows(c.From); err != nil {
			return nil, err
		}
		p.bulk[c.From] = c.Price
		return nil, nil
	case SetCode:
		return nil, s.setCode(c.Code, c.Offer)
	case ListStock:
		return s.stock(), nil
	case NewOrder:
		o := s.newOrder(c.Customer)
		return []string{fmt.Sprintf("order %d", o.number)}, nil
	case AddLine:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		p, err := s.product(c.SKU)
		if err != nil {
			return nil, err
		}
		if err := p.allows(c.Quantity); err != nil {
			return nil, err
		}
		return nil, o.add(p, c.Quantity)
	case RemoveLine:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		return nil, o.remove(c.SKU)
	case UseCode:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		used, err := s.code(c.Code)
		if err != nil {
			return nil, err
		}
		return nil, o.use(used)
	case DropCode:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		return nil, o.use(noCode{})
	case Place:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		return s.place(o)
	case Ship:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		sent, err := o.ship(s.warehouses)
		return parcelLines(sent), err
	case ShipFrom:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		if err := s.haveWarehouses(c.Warehouse); err != nil {
			return nil, err
		}
		sent, err := o.shipFrom(c.Warehouse)
		return parcelLines(sent), err
	case Cancel:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		if err := o.cancel(); err != nil {
			return nil, err
		}
		return s.placeWaiting(), nil
	case Return:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		if err := s.haveWarehouses(c.Warehouse); err != nil {
			return nil, err
		}
		refund, err := o.takeBack(c.SKU, c.Quantity, c.Warehouse)
		if err != nil {
			return nil, err
		}
		return append([]string{fmt.Sprintf("refund %v", refund)}, s.placeWaiting()...), nil
	case ShowOrder:
		o, err := s.order(c.Order)
		if err != nil {
			return nil, err
		}
		return o.show(), nil
	case ListOrders:
		return s.list(c.States), nil
	case Pay:
		who, err := s.customer(c.Customer)
		if err != nil {
			return nil, err
		}
		who.paid += c.Amount
		return nil, nil
	case SetLimit:
		who, err := s.customer(c.Customer)
		if err != nil {
			return nil, err
		}
		who.limited, who.limit = true, c.Limit
		return nil, nil
	case DropLimit:
		who, err := s.customer(c.Customer)
		if err != nil {
			return nil, err
		}
		who.limited, who.limit = false, 0
		return nil, nil
	case ShowBalance:
		who, err := s.customer(c.Customer)
		if err != nil {
			return nil, err
		}
		return []string{who.balance()}, nil
	case ListCustomers:
		return s.balances(), nil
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

// haveWarehouses is an error for the first of these that there is not.
func (s *Shop) haveWarehouses(names ...string) error {
	for _, name := range names {
		if !slices.Contains(s.warehouses, name) {
			return fmt.Errorf("no warehouse %s", name)
		}
	}
	return nil
}

func (s *Shop) code(name string) (*code, error) {
	c, ok := s.codes[name]
	if !ok {
		return nil, fmt.Errorf("no code %s", name)
	}
	return c, nil
}

func (s *Shop) order(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

// customerFor finds the customer of that name, or makes a new one.
func (s *Shop) customerFor(name string) *customer {
	if c, ok := s.customers[name]; ok {
		return c
	}
	c := newCustomer(name)
	s.customers[name] = c
	return c
}

func (s *Shop) newOrder(customer string) *order {
	c := s.customerFor(customer)
	o := newOrder(len(s.orders)+1, c)
	s.orders, c.orders = append(s.orders, o), append(c.orders, o)
	return o
}

// place places an order, or else puts it after those that wait.
func (s *Shop) place(o *order) ([]string, error) {
	if err := o.place(s.warehouses); err != nil {
		return nil, err
	}
	sku, lacks := o.lacks()
	if o.state != Waiting || !lacks {
		return nil, nil
	}
	s.waiting = append(s.waiting, o)
	return []string{fmt.Sprintf("order %d waits for %s", o.number, sku)}, nil
}

// placeWaiting places the orders that wait and of which there is now enough, and gives a line for each. It has to come after all
// that frees or brings products, or ends a wait.
func (s *Shop) placeWaiting() []string {
	var answer []string
	var still []*order
	for _, o := range s.waiting {
		switch {
		case o.state != Waiting: // it was cancelled
		case o.placeIfEnough(s.warehouses):
			answer = append(answer, fmt.Sprintf("order %d placed", o.number))
		default:
			still = append(still, o)
		}
	}
	s.waiting = still
	return answer
}

// setProduct makes a product, or changes the terms of the one there is, whose measure has to be the same.
func (s *Shop) setProduct(sku string, measure Measure, terms Terms) error {
	if p, ok := s.products[sku]; ok {
		if p.measure != measure {
			return p.soldBy()
		}
		p.terms = terms
		return nil
	}
	s.products[sku] = newProduct(sku, measure, terms)
	return nil
}

// setCode makes a code, or changes the offer of the one there is, also for the drafts that use it.
func (s *Shop) setCode(name string, offer Offer) error {
	for _, sku := range offer.SKUs {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	if c, ok := s.codes[name]; ok {
		c.offer = offer
		return nil
	}
	s.codes[name] = &code{name: name, offer: offer}
	return nil
}

func (s *Shop) stock() []string {
	products := slices.SortedFunc(maps.Values(s.products), func(a, b *product) int { return strings.Compare(a.sku, b.sku) })
	var answer []string
	for _, p := range products {
		answer = append(answer, p.stock(s.warehouses)...)
	}
	return answer
}

func (s *Shop) balances() []string {
	customers := slices.SortedFunc(maps.Values(s.customers), func(a, b *customer) int { return strings.Compare(a.name, b.name) })
	var answer []string
	for _, c := range customers {
		answer = append(answer, c.balance())
	}
	return answer
}

func (s *Shop) list(wanted []State) []string {
	var answer []string
	for _, o := range s.orders {
		if slices.Contains(wanted, o.state) {
			answer = append(answer, o.summary())
		}
	}
	return answer
}
