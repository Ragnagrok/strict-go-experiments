// Package shop reads commands and writes what they answer.
//
// command.go has the form of each command; stock.go, the products and the
// warehouses; orders.go, the life of an order; bill.go, how it is counted;
// customers.go, what is owed; amounts.go, money and quantities.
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
	codes      map[string]*code
	warehouses []string // in the order they were made
	orders     []*order // the order n is at n-1
	waiting    []*order // from the one that began to wait first
	customers  map[string]*customer
}

func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		codes:      map[string]*code{},
		warehouses: []string{mainWarehouse},
		customers:  map[string]*customer{},
	}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n')
		if err != nil && err != io.EOF {
			return errors.Join(err, w.Flush())
		}
		if _, werr := w.WriteString(s.Do(strings.TrimRight(line, "\r\n"))); werr != nil {
			return werr
		}
		if err == io.EOF {
			return w.Flush()
		}
	}
}

// Do is what a line answers, with its line ends.
func (s *Shop) Do(line string) string {
	if text := strings.TrimLeft(line, " "); text == "" || text[0] == '#' {
		return ""
	}
	do, ok := readCommand(line)
	if !ok {
		return "error: bad command\n"
	}
	answer, err := do(s)
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	return answer
}
