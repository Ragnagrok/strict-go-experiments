// Package batch runs several scripts at the same time, each in a shop of its own, and counts their errors.
//
//strict:io
package batch

import (
	"fmt"
	"os"
	"strings"

	"shop/internal/script"
	"shop/internal/shop"
)

// workers is how many scripts run at once.
const workers = 4

// Report is what came of a script.
type Report struct {
	Path     string
	Read     bool // whether the file could be read; if not, it has no commands
	Commands int
	Errors   int
}

// String is the line of the report.
func (r Report) String() string {
	if !r.Read {
		return fmt.Sprintf("%s: cannot be read", r.Path)
	}
	return fmt.Sprintf("%s: %d commands, %d errors", r.Path, r.Commands, r.Errors)
}

// Summary is what came of all the scripts, in the order in which they were given.
type Summary struct {
	Reports []Report
	Errors  []ErrorCount
}

// Lines are those that say the summary.
func (s Summary) Lines() []string {
	lines := make([]string, 0, len(s.Reports)+len(s.Errors)+1)
	commands, errors := 0, 0
	for _, r := range s.Reports {
		lines = append(lines, r.String())
		commands += r.Commands
		errors += r.Errors
	}
	for _, e := range s.Errors {
		lines = append(lines, fmt.Sprintf("%d %s", e.Count, e.Text))
	}
	return append(lines, fmt.Sprintf("total %d commands, %d errors", commands, errors))
}

// job is a script to be run, and its place among all of them.
type job struct {
	index int
	path  string
}

type result struct {
	index  int
	report Report
}

// Run runs the scripts of these files.
func Run(paths []string) Summary {
	jobs := make(chan job, len(paths))
	for i, path := range paths {
		jobs <- job{index: i, path: path}
	}
	close(jobs)

	// There is room for all the results, so that no worker waits to leave one.
	results := make(chan result, len(paths))
	errors := newTally()
	for range min(workers, len(paths)) {
		go work(jobs, results, errors)
	}

	reports := make([]Report, len(paths))
	for range paths {
		r := <-results
		reports[r.index] = r.report
	}
	return Summary{Reports: reports, Errors: errors.sorted()}
}

func work(jobs <-chan job, results chan<- result, errors *tally) {
	for j := range jobs {
		results <- result{index: j.index, report: runFile(j.path, errors)}
	}
}

func runFile(path string, errors *tally) Report {
	report := Report{Path: path, Read: false, Commands: 0, Errors: 0}
	text, err := os.ReadFile(path)
	if err != nil {
		return report
	}
	report.Read = true
	s := shop.New()
	for line := range strings.SplitSeq(string(text), "\n") {
		if !script.IsCommand(line) {
			continue
		}
		report.Commands++
		if text, ok := script.ErrorIn(script.Run(s, line)); ok {
			report.Errors++
			errors.add(text)
		}
	}
	return report
}
