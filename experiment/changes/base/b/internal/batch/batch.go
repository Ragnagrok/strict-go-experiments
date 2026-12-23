// Package batch runs several scripts at the same time, each in a shop of its own, and counts their errors.
//
//strict:io
package batch

import (
	"fmt"
	"os"

	"shop/internal/script"
	"shop/internal/shop"
	"shop/internal/tally"
)

// workers is how many scripts run at once.
const workers = 4

// report is what came of a script.
type report struct {
	path     string
	read     bool // whether the file could be read; if not, it has no commands
	commands int
	errors   int
}

func (r report) line() string {
	if !r.read {
		return fmt.Sprintf("%s: cannot be read", r.path)
	}
	return fmt.Sprintf("%s: %d commands, %d errors", r.path, r.commands, r.errors)
}

// job is a script to be run, and its place among all of them.
type job struct {
	index int
	path  string
}

type result struct {
	index  int
	report report
}

// Run runs the scripts of these files, and gives the lines that say what came of them.
func Run(paths []string) []string {
	jobs := make(chan job, len(paths))
	for i, path := range paths {
		jobs <- job{index: i, path: path}
	}
	close(jobs)

	// There is room for all the results, so that no worker waits to leave one.
	results := make(chan result, len(paths))
	errors := tally.New()
	for range min(workers, len(paths)) {
		go work(jobs, results, errors)
	}

	reports := make([]report, len(paths))
	for range paths {
		r := <-results
		reports[r.index] = r.report
	}
	return summary(reports, errors)
}

func summary(reports []report, errors *tally.Tally) []string {
	var lines []string
	commands, failed := 0, 0
	for _, r := range reports {
		lines = append(lines, r.line())
		commands += r.commands
		failed += r.errors
	}
	lines = append(lines, errors.Lines()...)
	return append(lines, fmt.Sprintf("total %d commands, %d errors", commands, failed))
}

func work(jobs <-chan job, results chan<- result, errors *tally.Tally) {
	for j := range jobs {
		results <- result{index: j.index, report: runFile(j.path, errors)}
	}
}

func runFile(path string, errors *tally.Tally) report {
	r := report{path: path, read: false, commands: 0, errors: 0}
	text, err := os.ReadFile(path)
	if err != nil {
		return r
	}
	r.read = true
	s := shop.New()
	for line := range script.Commands(string(text)) {
		r.commands++
		if text, ok := script.ErrorIn(script.Run(s, line, script.Unkept)); ok {
			r.errors++
			errors.Add(text)
		}
	}
	return r
}
