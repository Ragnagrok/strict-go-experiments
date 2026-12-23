// Package tally counts the errors of many scripts, which may run at the same time.
package tally

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Tally is how many times each error came.
type Tally struct {
	mu     sync.Mutex
	counts map[string]int
}

// New is a tally with no errors.
func New() *Tally {
	return &Tally{mu: sync.Mutex{}, counts: map[string]int{}}
}

// Add counts an error once more.
func (t *Tally) Add(text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.counts[text]++
}

// Lines say each error, from the one that came the most, and by their text those that came as many times.
func (t *Tally) Lines() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	counts := maps.Clone(t.counts)
	texts := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(times(counts, b), times(counts, a)), cmp.Compare(a, b))
	})
	lines := make([]string, 0, len(texts))
	for _, text := range texts {
		lines = append(lines, fmt.Sprintf("%d %s", times(counts, text), text))
	}
	return lines
}

func times(counts map[string]int, text string) int {
	n, ok := counts[text]
	if !ok {
		return 0
	}
	return n
}
