// Package script runs scripts of commands on a shop: it reads the lines, and
// writes in words what the shop answers.
package script

import (
	"bufio"
	"errors"
	"io"
	"strings"

	"shop/internal/shop"
)

// Run runs the commands of a script, in order, on a new shop. It calls handle
// after each with the lines that it answers or, if it went wrong, with why.
// Run stops at the first error of handle, or of reading.
func Run(r io.Reader, handle func(answer []string, err error) error) error {
	s := shop.New()
	in := bufio.NewReader(r)
	for {
		line, readErr := in.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}
		if line = strings.TrimSuffix(line, "\n"); !isNothing(line) {
			if err := handle(execute(s, line)); err != nil {
				return err
			}
		}
		if readErr != nil {
			return nil
		}
	}
}

// Print runs a script and writes what its commands answer, as they do.
func Print(r io.Reader, w io.Writer) error {
	return Run(r, func(answer []string, err error) error {
		if err != nil {
			answer = []string{"error: " + err.Error()}
		}
		if len(answer) == 0 {
			return nil
		}
		_, err = io.WriteString(w, strings.Join(answer, "\n")+"\n")
		return err
	})
}

func isNothing(line string) bool {
	line = strings.TrimLeft(line, " ")
	return line == "" || line[0] == '#'
}

func execute(s *shop.Shop, line string) ([]string, error) {
	run, err := parse(line)
	if err != nil {
		return nil, err
	}
	return run(s)
}
