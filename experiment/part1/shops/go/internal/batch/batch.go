// Package batch runs several scripts at the same time, each on a shop of its
// own, and sums up how they went.
package batch

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"

	"shop/internal/script"
)

// maxRunning is how many scripts may run at once.
const maxRunning = 4

// Run runs the scripts of the files and, when all have ended, writes a line for
// each, how many times each error came, and the total.
func Run(files []string, w io.Writer) error {
	results, errorCounts := runAll(files)
	out := bufio.NewWriter(w)
	var commands, failed int
	for i, r := range results {
		if r.unreadable {
			fmt.Fprintf(out, "%s: cannot be read\n", files[i])
			continue
		}
		fmt.Fprintf(out, "%s: %d commands, %d errors\n", files[i], r.commands, r.errors)
		commands += r.commands
		failed += r.errors
	}
	for _, e := range errorCounts {
		fmt.Fprintf(out, "%d %s\n", e.count, e.text)
	}
	fmt.Fprintf(out, "total %d commands, %d errors\n", commands, failed)
	return out.Flush()
}

// result is how the script of a file went.
type result struct {
	unreadable       bool // and then the rest is 0
	commands, errors int
}

// runAll returns the result of each file, in their order, and the errors of all
// of them, counted.
func runAll(files []string) ([]result, []errorCount) {
	results := make([]result, len(files)) // each worker writes only those it takes
	var errs tally
	next := make(chan int)
	var workers sync.WaitGroup
	for range min(maxRunning, len(files)) {
		workers.Go(func() {
			for i := range next {
				results[i] = runFile(files[i], &errs)
			}
		})
	}
	for i := range files {
		next <- i
	}
	close(next)
	workers.Wait()
	return results, errs.sorted()
}

// runFile reads the whole file before it runs anything: one that cannot be read
// to its end counts for nothing.
func runFile(name string, errs *tally) result {
	text, err := os.ReadFile(name)
	if err != nil {
		return result{unreadable: true}
	}
	var r result
	err = script.Run(bytes.NewReader(text), func(_ []string, err error) error {
		r.commands++
		if err != nil {
			r.errors++
			errs.add(err.Error())
		}
		return nil
	})
	if err != nil {
		return result{unreadable: true}
	}
	return r
}

// tally counts errors by their text. Its zero value is empty, and it is safe
// for concurrent use.
type tally struct {
	mu     sync.Mutex
	counts map[string]int // guarded by mu
}

type errorCount struct {
	text  string
	count int
}

func (t *tally) add(text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.counts == nil {
		t.counts = map[string]int{}
	}
	t.counts[text]++
}

// sorted returns the errors from the most to the fewest, and by text.
func (t *tally) sorted() []errorCount {
	t.mu.Lock()
	defer t.mu.Unlock()
	all := make([]errorCount, 0, len(t.counts))
	for text, count := range t.counts {
		all = append(all, errorCount{text, count})
	}
	slices.SortFunc(all, func(a, b errorCount) int {
		return cmp.Or(cmp.Compare(b.count, a.count), strings.Compare(a.text, b.text))
	})
	return all
}
