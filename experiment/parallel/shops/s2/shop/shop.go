// Package shop reads commands and writes what they answer.
//
//   - units.go: money, quantities and percents, how they are read, written and rounded.
//   - command.go: the form of each command.
//   - product.go: products, warehouses and what there is in them.
//   - order.go: orders, from draft to returns. bill.go: what an order costs.
//   - customer.go: what customers owe.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product
	warehouses []string // in the order in which they were made
	codes      map[string]*code
	orders     []*order // the number of each is its index and one
	waiting    []*order // from the one that began to wait first
	customers  map[string]*customer
}

func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		warehouses: []string{mainWarehouse},
		codes:      map[string]*code{},
		orders:     nil,
		waiting:    nil,
		customers:  map[string]*customer{},
	}
}

const longestLine = 1 << 26

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(nil, longestLine)
	for lines.Scan() {
		if _, err := w.WriteString(shop.Answer(lines.Text())); err != nil {
			return err
		}
	}
	return errors.Join(lines.Err(), w.Flush())
}

var errCommand = errors.New("bad command")

// Answer does what a line says, and gives what to write, with its ends of line.
func (s *Shop) Answer(line string) string {
	if text := strings.TrimLeft(line, " "); text == "" || text[0] == '#' {
		return ""
	}
	c, ok := readCommand(line)
	if !ok {
		return failure(errCommand)
	}
	answer, err := c.do(s)
	if err != nil {
		return failure(err)
	}
	return answer
}

func failure(err error) string { return fmt.Sprintf("error: %v\n", err) }
