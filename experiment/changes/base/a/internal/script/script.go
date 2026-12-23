// Package script runs scripts of commands on a shop: it reads the lines, and
// writes in words what the shop answers.
//
// Each page of docs/ with commands has its file here, with how each of them is
// read and how its answer is written.
package script

import (
	"bufio"
	"errors"
	"io"
	"strings"

	"shop/internal/shop"
)

// Runner runs scripts on a shop.
type Runner struct {
	Shop *shop.Shop
	// Save, if there is one, is given each line that changes something, before
	// it runs. If it fails, the line does not run.
	Save func(line string) error
}

var errNotSaved = errors.New("not saved")

// Run runs the commands of a script, in order, and calls handle with the answer
// of each. It stops at the first error of handle, or of reading.
func (r Runner) Run(script io.Reader, handle func(Answer) error) error {
	in := bufio.NewReader(script)
	for {
		line, readErr := in.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}
		if line = strings.TrimSuffix(line, "\n"); !isNothing(line) {
			if err := handle(r.runLine(line)); err != nil {
				return err
			}
		}
		if readErr != nil {
			return nil
		}
	}
}

func isNothing(line string) bool {
	line = strings.TrimLeft(line, " ")
	return line == "" || line[0] == '#'
}

func (r Runner) runLine(line string) Answer {
	c, err := Parse(line)
	if err != nil {
		return Answer{Err: err}
	}
	if c.Changes && r.Save != nil {
		if err := r.Save(line); err != nil {
			return Answer{Err: errNotSaved}
		}
	}
	return c.Run(r.Shop)
}

// Print runs a script on a new shop, and writes each answer as it comes.
func Print(script io.Reader, w io.Writer) error {
	return Runner{Shop: shop.New()}.Run(script, func(a Answer) error {
		_, err := io.WriteString(w, a.String())
		return err
	})
}
