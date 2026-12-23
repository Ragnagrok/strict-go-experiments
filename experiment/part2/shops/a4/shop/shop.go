// Package shop reads commands and writes what they answer.
//
// read.go turns a line into a command, commands.go says what each command does, order.go has the orders, warehouse.go has
// what there is in each warehouse and the parcels that leave it, waiting.go has the orders that wait until there is enough,
// bill.go counts what each order comes to, with its discount and its taxes, account.go has the customers and what they owe,
// money.go has the amounts and the percents, and quantity.go has the quantities, of units or of kilos.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// item is what a customer sees of a product.
type item struct {
	name  string
	price money // of a unit or of a kilo, without the tax
	tax   percent
	sold  measure
}

type product struct {
	item
	bulk    map[quantity]money // the price, by the quantity from which it counts
	shelves map[string]shelf   // by warehouse; one that is not here has none
}

// itemFor is the item with the price for that quantity: that of the largest quantity of bulk that it reaches, if any.
func (p *product) itemFor(qty quantity) item {
	it, reached := p.item, quantity(0)
	for from, price := range p.bulk {
		if from <= qty && from > reached {
			it.price, reached = price, from
		}
	}
	return it
}

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product // by SKU; they are never taken out
	codes      map[string]discount // by code; they are never taken out
	orders     []*order            // the order n is at n-1
	queue      []*order            // those that are waiting, from the one that began first
	warehouses []string            // in the order they were made
	accounts   map[string]*account // by the name of the customer; they are never taken out
}

func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		codes:      map[string]discount{},
		orders:     nil,
		queue:      nil,
		warehouses: []string{mainWarehouse},
		accounts:   map[string]*account{},
	}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return errors.Join(err, w.Flush())
		}
		// Nothing comes after the last end of line: an empty line, which answers nothing.
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if _, werr := w.WriteString(shop.Do(line)); werr != nil {
			return werr
		}
		if err != nil {
			return w.Flush()
		}
	}
}

// Do is what a line answers: nothing, or whole lines.
func (s *Shop) Do(line string) string {
	if isNothing(line) {
		return ""
	}
	c, ok := readCommand(line)
	if !ok {
		return "error: bad command\n"
	}
	answer, err := c.do(s)
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	return answer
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

// orderIn is the order n, which has to be in one of those states.
func (s *Shop) orderIn(n int, states ...state) (*order, error) {
	o, err := s.order(n)
	if err != nil {
		return nil, err
	}
	for _, st := range states {
		if o.state == st {
			return o, nil
		}
	}
	return nil, fmt.Errorf("order %d is %s", n, o.state)
}
