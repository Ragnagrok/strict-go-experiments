// Package shop reads commands and writes what they answer.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Run answers each line of in, which may be of any length, on out, starting from newShop. A command that gives an error writes
// "error: " and its text, and leaves the shop as it was. Its error is that of reading or writing.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := newShop(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, readErr := r.ReadString('\n')
		if line != "" {
			var answer string
			s, answer = runLine(s, strings.TrimSuffix(line, "\n"))
			if _, err := w.WriteString(answer); err != nil {
				return err
			}
		}
		if readErr == io.EOF {
			return w.Flush()
		}
		if readErr != nil {
			return errors.Join(readErr, w.Flush())
		}
	}
}

// runLine gives the shop after the line, and what it writes, an error too.
func runLine(s Shop, line string) (Shop, string) {
	c, err := readCommand(line)
	if err != nil {
		return s, runError(err)
	}
	after, answer, err := runCommand(s, c)
	if err != nil {
		return s, runError(err)
	}
	return after, answer
}

func runError(err error) string { return fmt.Sprintf("error: %v\n", err) }

// runCommand gives the shop after the command and what it writes or, with an error, the same shop and nothing.
func runCommand(s Shop, command Command) (Shop, string, error) {
	switch c := command.(type) {
	case Nothing:
		return s, "", nil

	case AddProduct:
		return runQuiet(addProduct(s, c))
	case AddBulk:
		return runQuiet(addBulk(s, c))
	case AddCode:
		return runQuiet(addCode(s, c))
	case AddWarehouse:
		return runQuiet(addWarehouse(s, c))
	case Receive:
		after, err := receive(s, c)
		return runThenWaiting(s, after, nil, err)
	case Move:
		return runQuiet(move(s, c))
	case ListStock:
		return s, writeStock(s), nil

	case NewOrder:
		after, events := newOrder(s, c)
		return after, writeEvents(events), nil
	case AddLine:
		return runQuiet(addLine(s, c))
	case RemoveLine:
		return runQuiet(removeLine(s, c))
	case UseCode:
		return runQuiet(useCode(s, c))
	case PlaceOrder:
		return runEvents(placeOrder(s, c))
	case ShipOrder:
		return runEvents(shipOrder(s, c))
	case CancelOrder:
		after, err := cancelOrder(s, c)
		return runThenWaiting(s, after, nil, err)
	case ReturnGoods:
		after, events, err := returnGoods(s, c)
		return runThenWaiting(s, after, events, err)
	case ShowOrder:
		o, err := findOrder(s, c.Order)
		if err != nil {
			return s, "", err
		}
		o = priced(s, o)
		return s, writeOrder(c.Order, o, bill(o)), nil
	case ListOrders:
		return s, runOrders(s, c.State), nil

	case Pay:
		return runQuiet(accountPay(s, c))
	case SetLimit:
		return runQuiet(accountLimit(s, c))
	case ShowBalance:
		if err := accountCheck(s, c.Customer); err != nil {
			return s, "", err
		}
		return s, writeBalance(c.Customer, accountOwes(s, c.Customer)), nil
	case ListCustomers:
		var lines strings.Builder
		for _, b := range accountBalances(s) {
			lines.WriteString(writeBalance(b.Customer, b.Owes))
		}
		return s, lines.String(), nil

	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

// runQuiet is for a command that says nothing when it goes well.
func runQuiet(after Shop, err error) (Shop, string, error) { return after, "", err }

func runEvents(after Shop, events []Event, err error) (Shop, string, error) {
	if err != nil {
		return after, "", err
	}
	return after, writeEvents(events), nil
}

// runThenWaiting looks at the orders that wait after a command that went well, whose events go first.
func runThenWaiting(before, after Shop, events []Event, err error) (Shop, string, error) {
	if err != nil {
		return before, "", err
	}
	after, placed := placeWaiting(after)
	return after, writeEvents(events) + writeEvents(placed), nil
}

// runOrders gives the lines of the orders in that state, or of all with "".
func runOrders(s Shop, state State) string {
	var lines strings.Builder
	for i, o := range s.Orders {
		if state == "" || o.State == state {
			o = priced(s, o)
			lines.WriteString(writeOrderRow(i+1, o, bill(o).Total))
		}
	}
	return lines.String()
}
