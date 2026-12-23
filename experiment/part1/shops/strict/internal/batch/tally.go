package batch

import (
	"cmp"
	"slices"
	"sync"
)

// ErrorCount is how many times an error came.
type ErrorCount struct {
	Text  string
	Count int
}

// tally counts the errors of all the scripts while they run.
type tally struct {
	mu     sync.Mutex
	counts map[string]int
}

func newTally() *tally {
	return &tally{mu: sync.Mutex{}, counts: map[string]int{}}
}

func (t *tally) add(text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.counts[text]++
}

// sorted gives the errors from the one that came the most, and by their text those that came as many times.
func (t *tally) sorted() []ErrorCount {
	t.mu.Lock()
	defer t.mu.Unlock()
	counts := make([]ErrorCount, 0, len(t.counts))
	for text, count := range t.counts {
		counts = append(counts, ErrorCount{Text: text, Count: count})
	}
	slices.SortFunc(counts, func(a, b ErrorCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Text, b.Text))
	})
	return counts
}
