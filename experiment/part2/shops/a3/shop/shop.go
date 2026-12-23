// Package shop reads commands and writes what they answer.
//
// words.go reads the words of a line, command.go makes a command of them, and products.go, warehouses.go, codes.go,
// orders.go, placing.go, parcels.go, returns.go and customers.go have what each command does. bill.go counts what an order
// costs, and measures.go has the quantities and how products are sold.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"strings"
)

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product  // by SKU
	warehouses []*warehouse         // in the order in which they were made
	codes      map[string]code      // by the word that names each
	orders     []*order             // the order n is at n-1
	waiting    []*order             // those in that state, from the one that began to wait first
	customers  map[string]*customer // by name
}

func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		warehouses: []*warehouse{newWarehouse(mainWarehouse)},
		codes:      map[string]code{},
		orders:     nil,
		waiting:    nil,
		customers:  map[string]*customer{},
	}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		// Not a Scanner, which has a longest line.
		line, readErr := r.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return errors.Join(readErr, w.Flush())
		}
		if _, err := w.WriteString(s.answer(strings.TrimSuffix(line, "\n"))); err != nil {
			return err
		}
		if readErr == io.EOF {
			return w.Flush()
		}
	}
}

var errCommand = errors.New("bad command")

// answer gives all that a line writes, errors included.
func (s *Shop) answer(line string) string {
	if text := strings.TrimLeft(line, " "); text == "" || text[0] == '#' {
		return ""
	}
	text, err := s.do(line)
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	return text
}

func (s *Shop) do(line string) (string, error) {
	c, ok := readCommand(line)
	if !ok {
		return "", errCommand
	}
	return c.do(s)
}

// money is in cents.
type money int64

// times gives what x costs when n costs m, rounded to the cent, and a half cent up. The product goes in 128 bits, for a
// big amount not to overflow.
func (m money) times(x, n measure) money {
	hi, lo := bits.Mul64(uint64(m), uint64(x))
	cents, rest := bits.Div64(hi, lo, uint64(n))
	if 2*rest >= uint64(n) {
		cents++
	}
	return money(cents)
}

func (m money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

type percent int64

func (p percent) String() string { return fmt.Sprintf("%d%%", int64(p)) }

// of rounds to the cent, and a half cent up. The whole hundreds go apart so that a big amount does not overflow.
func (p percent) of(m money) money { return m/100*money(p) + (m%100*money(p)+50)/100 }
