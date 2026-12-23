// Package shop only computes.
package shop

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var ErrEmpty = errors.New("empty")
var word = regexp.MustCompile(`^[a-z]+$`)
func units() int { return 12 }

type Problem struct{ What string }

func (p Problem) Error() string { return p.What }

func missing(what string) error { return fmt.Errorf("no %s", what) }

type State int

const (
	Draft State = iota
	Placed
)

func (s State) String() string {
	switch s {
	case Draft:
		return "draft"
	case Placed:
		return "placed"
	default:
		panic("no such state")
	}
}

type Command interface{ isCommand() }
type Add struct {
	Sku string
	N   int
}
type Show struct{}

func (Add) isCommand()  {}
func (Show) isCommand() {}

type Product struct {
	Sku  string
	N    int
	Tags []string
}

type Shop struct {
	products map[string]*Product
	since    time.Time
}

func New(now time.Time) *Shop { return &Shop{products: map[string]*Product{}, since: now} }

func Parse(line string) (Command, error) {
	words := strings.Fields(line)
	if len(words) == 0 {
		return nil, ErrEmpty
	}
	switch words[0] {
	case "show":
		return Show{}, nil
	case "add":
		if len(words) != 3 || !word.MatchString(words[1]) {
			return nil, Problem{What: "bad add"}
		}
		n, err := strconv.Atoi(words[2])
		if err != nil || n < 1 {
			return nil, missing("number")
		}
		return Add{Sku: words[1], N: n * units()}, nil
	}
	return nil, missing("command")
}

func (s *Shop) find(sku string) (*Product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, missing(sku)
	}
	return p, nil
}

func (s *Shop) Run(c Command) (string, error) {
	switch c := c.(type) {
	case Add:
		p, err := s.find(c.Sku)
		if err != nil {
			return "", err
		}
		p.N += c.N
		p.Tags = append(p.Tags, "added")
		return "", nil
	case Show:
		var b strings.Builder
		for _, k := range slices.Sorted(maps.Keys(s.products)) {
			if p, ok := s.products[k]; ok && p.N > 0 {
				fmt.Fprintf(&b, "%s %d\n", p.Sku, p.N)
			}
		}
		return b.String(), nil
	default:
		panic("no such command")
	}
}

func Largest(ps []Product) (Product, bool) {
	if len(ps) == 0 {
		return Product{}, false
	}
	sorted := slices.Clone(ps)
	slices.SortFunc(sorted, func(a, b Product) int { return cmp.Compare(b.N, a.N) })
	return sorted[0], true
}

func First[T any](xs []T, f func(T) bool) (T, bool) {
	for _, x := range xs {
		if f(x) {
			return x, true
		}
	}
	var zero T
	return zero, false
}

func Must(r *strings.Reader) (string, error) {
	b := make([]byte, 4)
	n, err := r.Read(b)
	if err != nil {
		return "", err
	}
	return string(b[:n]), nil
}

func counted(words []string, seen map[string]bool, by map[string][]int) int {
	n := map[string]int{}
	for i, w := range words {
		n[w]++
		n[w] += i
		if seen[w] {
			n[w] += len(by[w])
		}
	}
	most := 0
	for w := range n {
		most = max(most, n[w])
	}
	return most
}
