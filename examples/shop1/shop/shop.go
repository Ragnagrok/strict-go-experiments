// Package shop has the products, the stock and the orders of a shop.
package shop

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Money is in cents.
type Money int

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

type State int

const (
	Draft State = iota
	Placed
	Shipped
	Cancelled
)

func (s State) String() string {
	switch s {
	case Draft:
		return "draft"
	case Placed:
		return "placed"
	case Shipped:
		return "shipped"
	case Cancelled:
		return "cancelled"
	default:
		panic("no such state")
	}
}

type product struct {
	name     string
	price    Money
	stock    int
	reserved int
}

type line struct {
	sku   string
	qty   int
	name  string // since it is not a draft
	price Money
}

type order struct {
	id       int
	customer string
	state    State
	lines    []line
}

type Shop struct {
	products map[string]*product
	orders   []*order
}

func New() *Shop { return &Shop{products: map[string]*product{}, orders: []*order{}} }

var errForm = errors.New("bad command")

func noProduct(sku string) error { return fmt.Errorf("no product %s", sku) }
func isIn(o *order) error        { return fmt.Errorf("order %d is %s", o.id, o.state) }

// Line runs a line of a script, and gives what it writes.
func (s *Shop) Line(text string) string {
	c, ok := Parse(text)
	if !ok {
		return "error: " + errForm.Error() + "\n"
	}
	out, err := s.Run(c)
	if err != nil {
		return "error: " + err.Error() + "\n"
	}
	return out
}

func (s *Shop) Run(c Command) (string, error) {
	switch c := c.(type) {
	case Nothing:
		return "", nil
	case SetProduct:
		if p, ok := s.products[c.Sku]; ok {
			p.name, p.price = c.Name, c.Price
			return "", nil
		}
		s.products[c.Sku] = &product{name: c.Name, price: c.Price, stock: 0, reserved: 0}
		return "", nil
	case Receive:
		p, err := s.product(c.Sku)
		if err != nil {
			return "", err
		}
		p.stock += c.Qty
		return "", nil
	case Stock:
		return s.stock(), nil
	case NewOrder:
		o := &order{id: len(s.orders) + 1, customer: c.Customer, state: Draft, lines: nil}
		s.orders = append(s.orders, o)
		return fmt.Sprintf("order %d\n", o.id), nil
	case AddLine:
		return "", s.add(c)
	case RemoveLine:
		return "", s.remove(c)
	case Place:
		return "", s.place(c.Order)
	case Ship:
		return "", s.ship(c.Order)
	case Cancel:
		return "", s.cancel(c.Order)
	case Show:
		return s.show(c.Order)
	case Orders:
		return s.list(c)
	default:
		panic("no such command")
	}
}

func (s *Shop) product(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, noProduct(sku)
	}
	return p, nil
}

func (s *Shop) order(id int) (*order, error) {
	if id > len(s.orders) {
		return nil, fmt.Errorf("no order %d", id)
	}
	return s.orders[id-1], nil
}

func (s *Shop) orderIn(id int, state State) (*order, error) {
	o, err := s.order(id)
	if err != nil {
		return nil, err
	}
	if o.state != state {
		return nil, isIn(o)
	}
	return o, nil
}

func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p, ok := s.products[sku]
		if !ok {
			continue
		}
		fmt.Fprintf(&b, "%s %d", sku, p.stock)
		if p.reserved > 0 {
			fmt.Fprintf(&b, " (%d reserved)", p.reserved)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (o *order) find(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

func (s *Shop) add(c AddLine) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if _, err := s.product(c.Sku); err != nil {
		return err
	}
	if o.state != Draft {
		return isIn(o)
	}
	if i := o.find(c.Sku); i >= 0 {
		o.lines[i].qty += c.Qty
		return nil
	}
	o.lines = append(o.lines, line{sku: c.Sku, qty: c.Qty, name: "", price: 0})
	return nil
}

func (s *Shop) remove(c RemoveLine) error {
	o, err := s.orderIn(c.Order, Draft)
	if err != nil {
		return err
	}
	i := o.find(c.Sku)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", o.id, c.Sku)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

func (s *Shop) place(id int) error {
	o, err := s.orderIn(id, Draft)
	if err != nil {
		return err
	}
	if len(o.lines) == 0 {
		return fmt.Errorf("order %d is empty", id)
	}
	for _, l := range o.lines {
		p, err := s.product(l.sku)
		if err != nil {
			return err
		}
		if p.stock-p.reserved < l.qty {
			return fmt.Errorf("not enough %s", l.sku)
		}
	}
	if err := s.freeze(o); err != nil {
		return err
	}
	o.state = Placed
	return s.reserve(o, 1)
}

// freeze keeps the names and prices of today in an order.
func (s *Shop) freeze(o *order) error {
	lines, err := s.lines(o)
	if err != nil {
		return err
	}
	o.lines = lines
	return nil
}

func (s *Shop) lines(o *order) ([]line, error) {
	lines := slices.Clone(o.lines)
	if o.state != Draft {
		return lines, nil
	}
	for i, l := range lines {
		p, err := s.product(l.sku)
		if err != nil {
			return nil, err
		}
		lines[i].name, lines[i].price = p.name, p.price
	}
	return lines, nil
}

func (s *Shop) reserve(o *order, times int) error {
	for _, l := range o.lines {
		p, err := s.product(l.sku)
		if err != nil {
			return err
		}
		p.reserved += times * l.qty
	}
	return nil
}

func (s *Shop) ship(id int) error {
	o, err := s.orderIn(id, Placed)
	if err != nil {
		return err
	}
	for _, l := range o.lines {
		p, err := s.product(l.sku)
		if err != nil {
			return err
		}
		p.stock -= l.qty
		p.reserved -= l.qty
	}
	o.state = Shipped
	return nil
}

func (s *Shop) cancel(id int) error {
	o, err := s.order(id)
	if err != nil {
		return err
	}
	switch o.state {
	case Draft:
		if err := s.freeze(o); err != nil {
			return err
		}
	case Placed:
		if err := s.reserve(o, -1); err != nil {
			return err
		}
	case Shipped, Cancelled:
		return isIn(o)
	}
	o.state = Cancelled
	return nil
}

func total(lines []line) Money {
	sum := Money(0)
	for _, l := range lines {
		sum += Money(l.qty) * l.price
	}
	return sum
}

func (s *Shop) show(id int) (string, error) {
	o, err := s.order(id)
	if err != nil {
		return "", err
	}
	lines, err := s.lines(o)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "order %d %s: %s\n", o.id, o.customer, o.state)
	for _, l := range lines {
		fmt.Fprintf(&b, "  %d x %s %s %s = %s\n", l.qty, l.sku, l.name, l.price, Money(l.qty)*l.price)
	}
	fmt.Fprintf(&b, "total %s\n", total(lines))
	return b.String(), nil
}

func (s *Shop) list(c Orders) (string, error) {
	var b strings.Builder
	for _, o := range s.orders {
		if !c.All && o.state != c.State {
			continue
		}
		lines, err := s.lines(o)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "%d %s %s %s\n", o.id, o.customer, o.state, total(lines))
	}
	return b.String(), nil
}
