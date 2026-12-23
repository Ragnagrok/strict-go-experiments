// Package loans has the books, who has each, and what each command answers.
package loans

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type book struct {
	title  string
	lent   bool
	lentTo string // if it is lent
}

// Library changes with each command, and one that fails leaves it as it was.
type Library struct{ books map[int]*book }

func New() *Library { return &Library{books: map[int]*book{}} }

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	library, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	for lines.Scan() {
		if strings.TrimSpace(lines.Text()) == "" {
			continue
		}
		answer, err := library.Do(lines.Text())
		if err != nil {
			answer = fmt.Sprintf("error: %v\n", err)
		}
		fmt.Fprint(w, answer)
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return w.Flush()
}

var errCommand = errors.New("bad command")

func (l *Library) Do(line string) (string, error) {
	command, ok := readCommand(line)
	if !ok {
		return "", errCommand
	}
	switch c := command.(type) {
	case AddBook:
		if _, ok := l.books[c.N]; ok {
			return "", fmt.Errorf("book %d exists", c.N)
		}
		l.books[c.N] = &book{title: c.Title, lent: false, lentTo: ""}
		return "", nil
	case Lend:
		b, err := l.find(c.N)
		if err != nil {
			return "", err
		}
		if b.lent {
			return "", fmt.Errorf("book %d is lent", c.N)
		}
		b.lent, b.lentTo = true, c.Person
		return "", nil
	case Return:
		b, err := l.find(c.N)
		if err != nil {
			return "", err
		}
		if !b.lent {
			return "", fmt.Errorf("book %d is not lent", c.N)
		}
		b.lent, b.lentTo = false, ""
		return "", nil
	case List:
		return l.list(), nil
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

func (l *Library) find(n int) (*book, error) {
	b, ok := l.books[n]
	if !ok {
		return nil, fmt.Errorf("no book %d", n)
	}
	return b, nil
}

func (l *Library) list() string {
	var s strings.Builder
	for _, n := range slices.Sorted(maps.Keys(l.books)) {
		b, ok := l.books[n]
		if !ok {
			continue
		}
		fmt.Fprintf(&s, "%d %s", n, b.title)
		if b.lent {
			fmt.Fprintf(&s, " lent to %s", b.lentTo)
		}
		s.WriteString("\n")
	}
	return s.String()
}
