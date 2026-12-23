# Writing Go and its table in few turns

Each turn reads again all that came before it, so what a program costs is mostly its number of turns. These steps keep it in three
or four.

1. **Read everything in one command:** the task, the spec, README.md and every file of the program and of its tests.
2. **Write every file in one command:** each new one with `cat > file.go <<'EOF'`, each change to an old one in a single `python3`
   script of replacements, and `.tool/table shop/shop.table && gofmt -w . && go vet ./... && go test ./... && go build -o NAME .` at the end. Write the tests in the
   same command.
3. **Mend in one command** all that it says.
4. **Try it once by hand,** with a script of commands through the program, and report.

The tests are the check. A test with random input is how to try many: there is no need for a model of the program in another
language, nor to measure its speed when the task does not ask for it.

## The table

`shop/shop.table` says what the commands are, the form of their arguments, their errors in order, and what each one does. `.tool/table shop/shop.table`
writes `shop/shop_table.go` from it, which nobody reads nor edits: it has the reading of lines (blank ones, comments, words, and texts between
quotes), a function for each command, and `func (s *T) Do(line string) (string, error)`. What is not a line of a table, such as sums and
reports, is in Go files next to it, and the table calls it.

| | |
| --- | --- |
| `on *Shop` | The type of `s` in what follows. |
| `form SKU SKU /[A-Z]+/` | A form of word: its name, its type in Go, and what all of the word has to match. A word between quotes never does. |
| `form QTY Qty /[0-9]+/ quantity` | The same, read with `func quantity(string) (Qty, bool)`; false is a bad command. |
| `form NAME string text` | Any word, or a text between quotes. |
| `states State = draft placed` | `type State string`, with `Draft` and `Placed`, and the form `STATE`. |
| `command add ORDER SKU QTY` | A command and its arguments: variables `order`, `sku` and `qty`. |
| `from:W` `[W = home]` `[KG]` `SKU...` | With another name; may be missing, and is then this Go or its zero; the same; all that are left, a slice. A word that is not of the form of one that may be missing is tried with the next argument. |

What is not of the form of its command is `bad command`. The steps of a command go under it with two spaces, and run in order. What is
after ` : ` is a text of the error, with Go between `{}`:

| | |
| --- | --- |
| `let o = s.orders[order] : no order {order}` | Go that gives a value and a bool: a map, or a call. |
| `let o = s.find(order)` | With no text, Go that gives a value and an error. |
| `need o.state in draft, waiting : order {order} is {o.state}` | One of these states. |
| `need len(o.lines) > 0 : order {order} is empty` | Any condition. |
| `need s.mayOwe(o)` | With no text, Go that gives an error or nil. |
| `do o.state = Placed` | Go, a statement. |
| `say order {n}` | A line of the answer. |
| `answer s.show(o)` | Go that gives text for the answer, with its ends of line. |

An error leaves out what was said before. A mistake in the Go of a table is told with its line of the table.
`args`, `out`, `ok` and `s` are taken as names.

## A project to copy from

It reads commands and answers them, with what such a program needs: a table of commands, a state that each one changes,
errors as values, and tests by example and with random input. It passes as it is.

### main.go

```go
package main

import (
	"fmt"
	"os"

	"loans/loans"
)

func main() {
	if err := loans.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

### loans/loans.table

```
on *Library

form N      int    /[1-9][0-9]{0,5}/  number
form TITLE  string text
form PERSON string text
states State = free lent

command book N TITLE
  need s.books[n] == nil     : book {n} exists
  do   s.books[n] = &book{title: title, state: Free, lentTo: ""}

command lend N PERSON
  let  b = s.books[n]        : no book {n}
  need b.state in free       : book {n} is {b.state}
  do   b.state, b.lentTo = Lent, person

command return N
  let  b = s.books[n]        : no book {n}
  need b.state in lent       : book {n} is not lent
  do   b.state, b.lentTo = Free, ""

command list [STATE]
  answer s.list(state)
```

### loans/loans.go

```go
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
```

### loans/loans_test.go

```go
package loans

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example", "book 1 Dune\nbook 2 Emma\n\nlend 1 Ana\nlist\n", "1 Dune lent to Ana\n2 Emma\n"},
		{"what is wrong", "lend 1 Ana\nbook 1 Dune\nbook 1 Emma\nreturn 1\nlend 0 Ana\nshelve 1\n",
			"error: no book 1\nerror: book 1 exists\nerror: book 1 is not lent\nerror: bad command\nerror: bad command\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// With random books, list has one line for each different one.
func TestListsWhatIsAdded(t *testing.T) {
	for range 100 {
		var input strings.Builder
		different := map[int]bool{}
		for range rand.Intn(20) {
			n := 1 + rand.Intn(10)
			different[n] = true
			fmt.Fprintf(&input, "book %d T\n", n)
		}
		listed := 0
		for l := range strings.Lines(answers(t, input.String()+"list\n")) {
			if !strings.HasPrefix(l, "error") {
				listed++
			}
		}
		if listed != len(different) {
			t.Fatalf("%d listed, of %d:\n%s", listed, len(different), input.String())
		}
	}
}
```

## What costs a turn

- **An import or a variable that is not used does not compile.** Look at the imports of each file when a change takes code out.
- **`slices`, `maps` and `cmp` are in the standard library:** `slices.Sorted(maps.Keys(m))`, `slices.SortFunc(xs, func(a, b T) int {
  return cmp.Compare(a.N, b.N) })`, `slices.IndexFunc`, `slices.Clone`. `for i := range 10` goes from 0 to 9.
- **The order of a map is another each time:** go through its sorted keys, or keep a slice next to it.
- **Money and quantities are whole numbers** of the smallest unit, not `float64`.
- **`/` and `%` of a negative number go towards zero.** To round a half up, `(2*a + b) / (2*b)` with nothing negative.
