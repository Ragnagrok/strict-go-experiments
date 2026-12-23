// Package loans has the books, who has each, and what each command answers. Its commands are in loans.table.
package loans

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type book struct {
	title  string
	state  State
	lentTo string // if it is lent
}

// Library changes with each command, and one that fails leaves it as it was.
type Library struct{ books map[int]*book }

func New() *Library { return &Library{books: map[int]*book{}} }

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	library, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	for lines.Scan() {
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

func number(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// list has the books in this state, or all of them if it is "".
func (l *Library) list(state State) string {
	var s strings.Builder
	for _, n := range slices.Sorted(maps.Keys(l.books)) {
		b := l.books[n]
		if state != "" && b.state != state {
			continue
		}
		fmt.Fprintf(&s, "%d %s", n, b.title)
		if b.state == Lent {
			fmt.Fprintf(&s, " lent to %s", b.lentTo)
		}
		s.WriteString("\n")
	}
	return s.String()
}
