// Package shop reads commands and writes what they answer.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// New is a shop with nothing but the warehouse Main, and all its maps made.
func New() *Shop {
	return &Shop{
		Products:   map[string]*Product{},
		Codes:      map[string]Discount{},
		Warehouses: []*Warehouse{{Name: Main, Shelves: map[string]Shelf{}}},
		Customers:  map[string]*Customer{},
	}
}

// Run answers each line of the input, of any length: what Do gives, or `error: ` and its error. Its own error is that of
// reading or writing.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, readErr := r.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return errors.Join(readErr, w.Flush())
		}
		answer, err := s.Do(strings.TrimSuffix(line, "\n"))
		if err != nil {
			answer = fmt.Sprintf("error: %v\n", err)
		}
		if _, err := w.WriteString(answer); err != nil {
			return err
		}
		if readErr == io.EOF {
			return w.Flush()
		}
	}
}

var errBadCommand = errors.New("bad command")

// Do reads a line, calls the method of its command, and gives what that writes: whole lines, each with its "\n", or "". After a
// Receive, a Return or a Cancel with no error, what placeWaiting gives follows. A line that is empty or a comment gives "".
// Errors: `bad command`, and those of the method.
func (s *Shop) Do(line string) (string, error) {
	if text := strings.TrimLeft(line, " "); text == "" || text[0] == '#' {
		return "", nil
	}
	command, ok := readCommand(line)
	if !ok {
		return "", errBadCommand
	}
	answer, err := s.runCommand(command)
	if err != nil {
		return "", err
	}
	switch command.(type) {
	case Receive, Return, Cancel:
		answer += s.placeWaiting()
	}
	return answer, nil
}

// runCommand calls the method of the command.
func (s *Shop) runCommand(command Command) (string, error) {
	switch c := command.(type) {
	case SetProduct:
		return s.setProduct(c)
	case SetBulk:
		return s.setBulk(c)
	case SetCode:
		return s.setCode(c)
	case AddWarehouse:
		return s.addWarehouse(c)
	case Receive:
		return s.receive(c)
	case Move:
		return s.move(c)
	case ListStock:
		return s.listStock(c)
	case NewOrder:
		return s.newOrder(c)
	case AddLine:
		return s.addLine(c)
	case RemoveLine:
		return s.removeLine(c)
	case UseCode:
		return s.useCode(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case Cancel:
		return s.cancel(c)
	case ShowOrder:
		return s.showOrder(c)
	case ListOrders:
		return s.listOrders(c)
	case Return:
		return s.returnGoods(c)
	case Pay:
		return s.pay(c)
	case ShowBalance:
		return s.showBalance(c)
	case ListCustomers:
		return s.listCustomers(c)
	case SetLimit:
		return s.setLimit(c)
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}
