// Package tally counts the commands that ran, and the errors they answered.
package tally

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Tally counts commands, and errors by their text. Its zero value is empty, and
// it is safe for concurrent use.
type Tally struct {
	mu       sync.Mutex
	commands int            // guarded by mu
	errors   int            // guarded by mu
	texts    map[string]int // guarded by mu; how many times each error came
}

// Add counts a command, and its error if it is not nil.
func (t *Tally) Add(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.commands++
	if err == nil {
		return
	}
	t.errors++
	if t.texts == nil {
		t.texts = map[string]int{}
	}
	t.texts[err.Error()]++
}

// Totals returns how many commands and errors there were.
func (t *Tally) Totals() (commands, errors int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.commands, t.errors
}

// Errors writes a line for each different error, with how many times it came:
// from the most to the fewest, and then by text.
func (t *Tally) Errors() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	type count struct {
		text  string
		times int
	}
	var all []count
	for text, times := range t.texts {
		all = append(all, count{text, times})
	}
	slices.SortFunc(all, func(a, b count) int {
		return cmp.Or(cmp.Compare(b.times, a.times), strings.Compare(a.text, b.text))
	})
	var lines strings.Builder
	for _, c := range all {
		fmt.Fprintf(&lines, "%d %s\n", c.times, c.text)
	}
	return lines.String()
}
