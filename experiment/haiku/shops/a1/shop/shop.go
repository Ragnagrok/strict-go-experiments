// Package shop is a shop's products, warehouses and orders. It reads one command a line and writes what each answers.
package shop

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Shop is the state of the shop: its warehouses, in the order they were made, its products and discount codes,
// and its orders, which are numbered from 1.
type Shop struct {
	warehouses []string // MAIN first
	products   map[string]*product
	codes      map[string]*discount
	orders     []*order // order n is orders[n-1]
	accounts   map[string]*account
	waiting    int // how many orders have begun to wait for stock, so far
}

// New is a shop with its warehouse MAIN, and no products, codes and orders.
func New() *Shop {
	return &Shop{warehouses: []string{MainWarehouse}, products: map[string]*product{}, codes: map[string]*discount{}, accounts: map[string]*account{}}
}

// Run reads the lines of in, and writes what each one answers on out.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			w.WriteString(s.Answer(strings.TrimSuffix(line, "\n")))
		}
		if err == io.EOF {
			return w.Flush()
		}
		if err != nil {
			w.Flush()
			return err
		}
	}
}

// Answer is what the shop writes for a line: nothing, what a command answers, or an error line.
func (s *Shop) Answer(line string) string {
	cmd, err := Parse(line)
	if err != nil {
		return errorLine(err)
	}
	if cmd == nil {
		return ""
	}
	out, err := s.Do(cmd)
	if err != nil {
		return errorLine(err)
	}
	return out
}

func errorLine(err error) string { return "error: " + err.Error() + "\n" }

// Do runs a command and gives what it answers. A command that fails changes nothing.
func (s *Shop) Do(cmd Command) (string, error) {
	switch c := cmd.(type) {
	case Product:
		return "", s.defineProduct(c.SKU, c.Name, c.Price, c.Tax, c.Kilo)
	case Warehouse:
		return "", s.newWarehouse(c.Name)
	case Receive:
		if err := s.receive(c.SKU, c.Qty, c.Warehouse); err != nil {
			return "", err
		}
		return s.placeWaiting(), nil
	case Move:
		return "", s.move(c.SKU, c.Qty, c.From, c.To)
	case Bulk:
		return "", s.defineBulk(c.SKU, c.Qty, c.Price)
	case Code:
		return "", s.defineCode(c.Name, c.Pct, c.Amount, c.SKUs)
	case Use:
		return "", s.use(c.Order, c.Code)
	case Stock:
		return s.stock(), nil
	case NewOrder:
		return s.newOrder(c.Customer), nil
	case Orders:
		return s.list(c.State), nil
	case Add:
		return "", s.add(c.Order, c.SKU, c.Qty)
	case Remove:
		return "", s.remove(c.Order, c.SKU)
	case Place:
		return s.place(c.Order)
	case Ship:
		return s.ship(c.Order, c.Warehouse)
	case Cancel:
		if err := s.cancel(c.Order); err != nil {
			return "", err
		}
		return s.placeWaiting(), nil
	case Show:
		return s.show(c.Order)
	case Return:
		out, err := s.returnLine(c.Order, c.SKU, c.Qty, c.Warehouse)
		if err != nil {
			return "", err
		}
		return out + s.placeWaiting(), nil
	case Pay:
		return "", s.pay(c.Customer, c.Amount)
	case Balance:
		return s.balance(c.Customer)
	case Customers:
		return s.customerList(), nil
	case Limit:
		return "", s.limit(c.Customer, c.Amount, c.None)
	}
	panic(fmt.Sprintf("no such command: %T", cmd))
}
