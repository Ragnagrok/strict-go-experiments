# Writing Go in few turns

Each turn reads again all that came before it, so what a program costs is mostly its number of turns. These steps keep it in three
or four.

1. **Read in one command** the task, the change, README.md, docs/README.md and the list of the files with their sizes. Then, in another, the
   pages and the files that the change needs, looked for with `grep`: there is no need to read all of the program.
2. **Write every file in one command:** each new one with `cat > file.go <<'EOF'`, each change to an old one in a single `python3`
   script of replacements, and `gofmt -w . && strict ./... && go test ./... && go build -o NAME .` at the end. Write the tests in the
   same command.
3. **Mend in one command** all that it says.
4. **Try it once by hand,** with a script of commands through the program, and report.

The tests are the check. A test with random input is how to try many: there is no need for a model of the program in another
language, nor to measure its speed when the task does not ask for it.

## The rules

This is a strict subset of Go, and `strict` checks it: it is `go vet` and these rules. There is no comment that turns one off, and
files `_test.go` are not checked. Its messages say what to write instead: believe them.

| Rule | What it asks |
| --- | --- |
| `nil` | No nil but that of an error or a slice. The zero value of a type that has one inside is only for `return nil, err` and `return x, false`, where the error is surely not nil. |
| `fields` | A struct of this module is written with all its fields. |
| `check` | No error is dropped. What may be nil when a call fails is used only after `if err != nil { return }` or `if !ok { return }`, in the next statement. A map is read with its `ok`, but for `m[k]++`, bools and slices. A bool that says if it could is not dropped. |
| `cases` | A `switch` over a sealed interface (one with a method in small letters) or over the constants of a type has a case for each. A `default` does not stand for those left out. |
| `panic` | No `panic` but in the `default` of such a switch, and no `x.(T)` without its `ok`. |
| `any` | No `any` but in `args ...any` and constraints, no `reflect`, no `unsafe`. |
| `effects` | Files, network, clock and chance are for `package main` and for the packages that say `//strict:io` over their `package`. One that uses such a package has to say it too. |
| `globals` | A variable of a package has its value from the start, and nothing changes it. |
| `mutation` | A function changes the maps and slices given to it only if its type has a pointer. |
| `goroutine` | A goroutine gets channels, values that share nothing, and what has a lock of its own. |

## A project to copy from

It reads commands and answers them, with what such a program needs: commands read into a type, a state that each one changes,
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

### loans/command.go

```go
package loans

import (
	"regexp"
	"strconv"
	"strings"
)

// Command is a line of the input, already read.
type Command interface{ isCommand() }

type (
	AddBook struct {
		N     int
		Title string
	}
	Lend struct {
		N      int
		Person string
	}
	Return struct{ N int }
	List   struct{}
)

func (AddBook) isCommand() {}
func (Lend) isCommand()    {}
func (Return) isCommand()  {}
func (List) isCommand()    {}

// readCommand says false for a line that is not a command.
func readCommand(line string) (Command, bool) {
	words := strings.Fields(line)
	switch {
	case len(words) == 1 && words[0] == "list":
		return List{}, true
	case len(words) < 2:
		return nil, false
	}
	n, ok := number(words[1])
	if !ok {
		return nil, false
	}
	switch args := words[2:]; {
	case words[0] == "book" && len(args) == 1:
		return AddBook{N: n, Title: args[0]}, true
	case words[0] == "lend" && len(args) == 1:
		return Lend{N: n, Person: args[0]}, true
	case words[0] == "return" && len(args) == 0:
		return Return{N: n}, true
	}
	return nil, false
}

var numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)

func number(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && numberForm.MatchString(s)
}
```

### loans/loans.go

```go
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
- **Read a map of pointers with its `ok`,** also when the key is surely there: `p, ok := m[k]`, and `if !ok { return ... }` or
  `{ continue }` in the next statement.
- **Find or create is a function of its own:** `if v, ok := m[k]; ok { return v }`, and after it make the new one, keep it and
  return it. An `if !ok { v = ... }` that goes on is refused.
- **What may not be there** is a sealed interface with a variant for nothing, a bool next to a value, as `lent` above, or a second
  result. There is no generic `Option`: the zero of a `T` is refused.
- **Every field is written,** also the zeros. If a type is made in several places, give it a function that makes it.
- **Copy before sorting or appending** to a slice that a function was given: `ys := slices.Clone(xs)`, in another variable.
- **`State(i)` is refused,** since it may be none of the constants of its type: write a `switch` that gives one, or a false.
- **Any map is read with its `ok`,** and `if !ok` says what there is then. Where none is a 0, give the map a function for it:
  `func (p Paid) Of(who string) Money { m, ok := p[who]; if !ok { return 0 }; return m }`.
- **A bool that says if it could is looked at:** `if !s.reserve(o) { return ... }`. If nobody needs it, the function gives no result.
