// Package shop reads commands and writes what they answer.
package shop

import (
	"bufio"
	"errors"
	"io"
)

// Run does each line of in on the shop that the one before left, from newShop, and writes to out what it answers: what the command
// writes, or "error: " and the error. A line of nothing or a comment is passed over; one that is not a command is "error: bad command".
// Its error is only of reading or writing. A line may be of any length.
func Run(in io.Reader, out io.Writer) error {
	s, lines, w := newShop(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, readErr := lines.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return errors.Join(readErr, w.Flush())
		}
		after, answer := readAndDo(s, line)
		s = after
		if _, err := w.WriteString(answer); err != nil {
			return err
		}
		if readErr == io.EOF {
			return w.Flush()
		}
	}
}

// readAndDo gives the shop after the line, which may end in "\n", and all that is written for it.
func readAndDo(s Shop, line string) (after Shop, answer string) {
	command, err := readLine(line)
	if err != nil {
		return s, readErrorText(err)
	}
	if command == nil {
		return s, ""
	}
	after, answer, err = command.do(s)
	if err != nil {
		return s, readErrorText(err)
	}
	return after, answer
}

func readErrorText(err error) string { return "error: " + err.Error() + "\n" }

// newShop has nothing but mainWarehouse. Its maps are made.
func newShop() Shop {
	return Shop{
		Products:   map[string]Product{},
		Warehouses: []string{mainWarehouse},
		Stock:      Stock{},
		Codes:      map[string]Code{},
		Orders:     nil,
		Waiting:    nil,
		Accounts:   map[string]Account{},
	}
}
