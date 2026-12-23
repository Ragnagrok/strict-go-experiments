// Package shop reads commands and writes what they answer.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Run answers each line of the input, with a new shop: what Do gives, or `error: ` and its error, in a line. Lines that are
// nothing (spaces, or a comment) are skipped. A line may be of any length. The error is one of reading or writing.
func Run(in io.Reader, out io.Writer) error { return runLines(in, out, New().Do) }

// runLines is Run, with what answers each line.
func runLines(in io.Reader, out io.Writer, do func(line string) (string, error)) error {
	r, w := bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, readErr := r.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return errors.Join(readErr, w.Flush())
		}
		line = strings.TrimSuffix(line, "\n")
		if start := strings.TrimLeft(line, " "); start != "" && start[0] != '#' {
			answer, err := do(line)
			if err != nil {
				answer = fmt.Sprintf("error: %v\n", err)
			}
			if _, err := w.WriteString(answer); err != nil {
				return err
			}
		}
		if readErr == io.EOF {
			return w.Flush()
		}
	}
}

var errCommand = errors.New("bad command")

// Do does the command of a line that is not nothing, by calling the method of its type. It gives what the command writes,
// each line with its "\n", or "" if it writes nothing. The error is `bad command`, or that of the method, without `error: `.
func (s *Shop) Do(line string) (string, error) {
	command, ok := readCommand(line)
	if !ok {
		return "", errCommand
	}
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
		return s.listStock()
	case Pay:
		return s.pay(c)
	case Balance:
		return s.balance(c)
	case ListCustomers:
		return s.listCustomers()
	case SetLimit:
		return s.setLimit(c)
	case AddOrder:
		return s.addOrder(c)
	case AddLine:
		return s.addLine(c)
	case RemoveLine:
		return s.removeLine(c)
	case UseCode:
		return s.useCode(c)
	case Show:
		return s.show(c)
	case ListOrders:
		return s.listOrders(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case Cancel:
		return s.cancel(c)
	case Return:
		return s.returnLine(c)
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}
