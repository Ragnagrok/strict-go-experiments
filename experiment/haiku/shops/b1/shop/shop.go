// Package shop reads commands, one a line, and writes what they answer.
//
// The files: command.go reads a line into a Command (the grammar of SPEC.md and CHANGES.md), products.go has the
// products, their tax, bulk prices and stock, warehouses.go has the warehouses and the moves between them, codes.go
// has the codes and their discounts, orders.go has the orders and what each command does to them, parcels.go has
// what an order sends, returns.go takes back what was sent, waiting.go places the orders that wait for stock,
// accounts.go has the customers, what they have paid and their limits, bill.go works out what an order costs,
// money.go writes amounts and quantities. Shop.Do runs one Command; Run and
// Shop.Line are the input and output. A command that changes nothing writes nothing.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Shop is the products, their stock in each warehouse, and the orders, as the commands so far have left them.
type Shop struct {
	products   map[string]*product
	warehouses []string // by place, in the order they were made; the first is mainWarehouse
	codes      map[string]discount
	orders     []*order           // order n is orders[n-1]: orders are numbered from 1 and never go away
	accounts   map[string]account // by customer name: a customer is a name that has an order
	waitCount  int                // how many times an order has begun to wait: the ones that wait are placed in that order
}

// New is a shop with no products and no orders, and the one warehouse there is from the start.
func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		warehouses: []string{mainWarehouse},
		codes:      map[string]discount{},
		orders:     nil,
		accounts:   map[string]account{},
		waitCount:  0,
	}
}

var errBadCommand = errors.New("bad command")

// Run answers each line of in, and writes the answers to out.
func Run(in io.Reader, out io.Writer) error {
	shop, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		text, err := r.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if text != "" {
			line := strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r")
			if _, werr := w.WriteString(shop.Line(line)); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return w.Flush()
		}
	}
}

// Line answers one line of the input: nothing for a blank line or a comment, else what the command writes,
// or "error: " and why.
func (s *Shop) Line(line string) string {
	if isNothing(line) {
		return ""
	}
	cmd, ok := parse(line)
	if !ok {
		return errorText(errBadCommand)
	}
	answer, err := s.Do(cmd)
	if err != nil {
		return errorText(err)
	}
	return answer
}

// Do runs one command, and gives what it writes. A command that fails changes nothing.
func (s *Shop) Do(cmd Command) (string, error) {
	switch c := cmd.(type) {
	case Product:
		return s.addProduct(c)
	case Bulk:
		return s.addBulk(c)
	case Code:
		return s.defineCode(c)
	case Use:
		return s.useCode(c)
	case Warehouse:
		return s.addWarehouse(c)
	case Receive:
		return s.settle(s.receive(c))
	case Move:
		return s.moveStock(c)
	case Stock:
		return s.stock()
	case NewOrder:
		return s.newOrder(c)
	case AddLine:
		return s.addLine(c)
	case RemoveLine:
		return s.removeLine(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case Cancel:
		return s.settle(s.cancel(c))
	case Show:
		return s.show(c)
	case Orders:
		return s.listOrders(c)
	case Return:
		return s.settle(s.returnLine(c))
	case Pay:
		return s.pay(c)
	case Balance:
		return s.balance(c)
	case Customers:
		return s.customerLines()
	case Limit:
		return s.setLimit(c)
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

func isNothing(line string) bool {
	t := strings.TrimLeft(line, " ")
	return t == "" || t[0] == '#'
}

func errorText(err error) string { return "error: " + err.Error() + "\n" }

// find is the order with number n, if there is one.
func (s *Shop) find(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}
