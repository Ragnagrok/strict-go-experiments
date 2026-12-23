// Package batch runs several scripts at the same time, each on a shop of its
// own, and sums up how they went.
package batch

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"

	"shop/internal/script"
	"shop/internal/shop"
	"shop/internal/tally"
)

// maxRunning is how many scripts may run at once.
const maxRunning = 4

// Run runs the scripts of the files and, when all have ended, writes a line for
// each, how many times each error came, and the total.
func Run(files []string, w io.Writer) error {
	var all tally.Tally
	summaries := make([]string, len(files)) // each worker writes only those it takes
	next := make(chan int)
	var workers sync.WaitGroup
	for range min(maxRunning, len(files)) {
		workers.Go(func() {
			for i := range next {
				summaries[i] = runFile(files[i], &all)
			}
		})
	}
	for i := range files {
		next <- i
	}
	close(next)
	workers.Wait()

	out := bufio.NewWriter(w)
	for i, summary := range summaries {
		fmt.Fprintf(out, "%s: %s\n", files[i], summary)
	}
	out.WriteString(all.Errors())
	fmt.Fprintf(out, "total %s\n", totals(&all))
	return out.Flush()
}

// runFile returns how the script of a file went, and counts its commands in all
// too. It reads the whole file before it runs anything: one that cannot be read
// to its end counts for nothing.
func runFile(name string, all *tally.Tally) string {
	const unreadable = "cannot be read"
	text, err := os.ReadFile(name)
	if err != nil {
		return unreadable
	}
	var own tally.Tally
	err = script.Runner{Shop: shop.New()}.Run(bytes.NewReader(text), func(a script.Answer) error {
		own.Add(a.Err)
		all.Add(a.Err)
		return nil
	})
	if err != nil {
		return unreadable
	}
	return totals(&own)
}

func totals(t *tally.Tally) string {
	commands, errors := t.Totals()
	return fmt.Sprintf("%d commands, %d errors", commands, errors)
}
