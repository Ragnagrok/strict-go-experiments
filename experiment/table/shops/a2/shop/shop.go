// Package shop has the products, what there is of each, the orders, and what each command answers.
//
// command.go reads a line into a command, do.go has what each command does, bill.go what an order costs, stock.go the warehouses
// and the parcels, quantity.go how much there is of something, customer.go what each customer owes, and this file the rest of the
// state that they change.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Run answers in out each line of in.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n') // and not a Scanner, which has a longest line
		if err != nil && err != io.EOF {
			return errors.Join(err, w.Flush())
		}
		w.WriteString(s.Do(strings.TrimSuffix(line, "\n"))) // Flush gives its error
		if err == io.EOF {
			return w.Flush()
		}
	}
}

var errCommand = errors.New("bad command")

// Do is what a line answers, with the end of each line that it writes.
func (s *Shop) Do(line string) string {
	if text := strings.TrimLeft(line, " "); text == "" || text[0] == '#' {
		return ""
	}
	c, ok := readCommand(line)
	if !ok {
		return fmt.Sprintf("error: %v\n", errCommand)
	}
	answer, err := c.do(s)
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	return answer
}

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product  // by SKU
	warehouses []*warehouse         // in the order in which they were made
	codes      map[string]discount  // by CODE
	orders     []*order             // the order n is at n-1
	queue      []*order             // those that are waiting, from the one that began first
	customers  map[string]*customer // by name
}

func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		warehouses: []*warehouse{newWarehouse(mainWarehouse)},
		codes:      map[string]discount{},
		customers:  map[string]*customer{},
	}
}

type product struct {
	sku   string
	unit  unit
	label label
	bulk  map[quantity]cents // the price of each from this quantity on
}

// mustSell fails if the product is not sold in quantities like this one.
func (p *product) mustSell(qty quantity) error {
	if !p.unit.allows(qty) {
		return p.errUnit()
	}
	return nil
}

func (p *product) errUnit() error { return fmt.Errorf("%s is sold by the %s", p.sku, p.unit) }

// priceFor is what each costs in a line of this quantity.
func (p *product) priceFor(qty quantity) cents {
	price, from := p.label.price, quantity(0)
	for q, bulkPrice := range p.bulk {
		if from < q && q <= qty {
			price, from = bulkPrice, q
		}
	}
	return price
}

// label is what an order says of a product.
type label struct {
	name  string
	price cents
	tax   percent
}

type cents int64

func (c cents) String() string { return fmt.Sprintf("%d.%02d", c/100, c%100) }

type state string

const (
	draft     state = "draft"
	waiting   state = "waiting" // to be placed, when there is enough of all that it has
	placed    state = "placed"
	sending   state = "sending" // a part has left, and a part has not
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

var states = []state{draft, waiting, placed, sending, shipped, cancelled}

type order struct {
	number   int
	customer *customer
	state    state
	lines    []line              // one for each SKU, in the order they were added
	code     string              // of its discount, or ""
	kept     bill                // only once the order is no longer a draft: Shop.bill gives it always
	reserved []parcel            // what has not left: one for each warehouse that has some, in the order in which they were made
	sent     []parcel            // what has left: the parcel n is at n-1
	returns  map[string]returned // by SKU: only those of which some came back
}

// returned is all that came back of a line, and all that was given back for it.
type returned struct {
	qty      quantity
	refunded cents
}

type line struct {
	sku  string
	unit unit // of the product
	qty  quantity
}

// with is the same line with another quantity.
func (l line) with(qty quantity) line {
	l.qty = qty
	return l
}

// quantity is how the quantity of the line is written.
func (l line) quantity() string { return l.unit.format(l.qty) }

// find is where the line of a SKU is, or -1.
func (o *order) find(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

// mustFind is where the line of a SKU is, and fails if there is none.
func (o *order) mustFind(sku string) (int, error) {
	i := o.find(sku)
	if i < 0 {
		return 0, fmt.Errorf("order %d has no %s", o.number, sku)
	}
	return i, nil
}

// quantitySent is how much of a SKU have left, also those that came back.
func (o *order) quantitySent(sku string) quantity {
	var sum quantity
	for _, p := range o.sent {
		for _, l := range p.lines {
			if l.sku == sku {
				sum += l.qty
			}
		}
	}
	return sum
}

// must fails if the order is in none of these states.
func (o *order) must(in ...state) error {
	if !slices.Contains(in, o.state) {
		return fmt.Errorf("order %d is %s", o.number, o.state)
	}
	return nil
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

// orderIn is the order n, if it is in one of these states.
func (s *Shop) orderIn(n int, in ...state) (*order, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	return o, o.must(in...)
}
