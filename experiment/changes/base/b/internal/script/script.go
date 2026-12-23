// Package script reads the commands of a shop, a line each, and writes their answers.
package script

import (
	"errors"
	"iter"
	"strings"

	"shop/internal/shop"
)

const errorPrefix = "error: "

var (
	errBadCommand = errors.New("bad command")
	errNotSaved   = errors.New("not saved")
)

// Keep is told each line that changes something, before it is run. If it gives an error, the line does not run.
type Keep func(line string) error

// Unkept is the Keep of a shop that is not saved.
func Unkept(string) error { return nil }

// isCommand says if a line is a command, good or bad, and not a blank or a comment.
func isCommand(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text != "" && !strings.HasPrefix(text, "#")
}

// Commands are the lines of a script that are commands, good or bad.
func Commands(script string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for line := range strings.SplitSeq(script, "\n") {
			if isCommand(line) && !yield(line) {
				return
			}
		}
	}
}

// Run does in a shop what a line says, and gives the lines that it answers.
func Run(s *shop.Shop, line string, keep Keep) []string {
	if !isCommand(line) {
		return nil
	}
	c, err := parse(line)
	if err != nil {
		return answerError(err)
	}
	if c.changes {
		if err := keep(line); err != nil {
			return answerError(errNotSaved)
		}
	}
	return answer(s, c)
}

func answer(s *shop.Shop, c command) []string {
	lines, err := c.do(s)
	if err != nil {
		return answerError(err)
	}
	return lines
}

// Redo does again a line that was kept. It says false, and does nothing, if it is not one that could have been.
func Redo(s *shop.Shop, line string) bool {
	c, err := parse(line)
	if err != nil || !c.changes {
		return false
	}
	// If it answers an error, it did the first time too.
	answer(s, c)
	return true
}

// OrderWaits says if a word is the number of an order that waits.
func OrderWaits(s *shop.Shop, text string) bool {
	a := &arguments{rest: []word{{text: text, quoted: false}}, bad: false}
	n := a.order()
	return a.end() == nil && s.Waits(n)
}

func answerError(err error) []string {
	return []string{errorPrefix + err.Error()}
}

// ErrorIn gives the error that an answer says, if it is one: a single line that starts as they do.
func ErrorIn(answer []string) (string, bool) {
	if len(answer) != 1 {
		return "", false
	}
	return strings.CutPrefix(answer[0], errorPrefix)
}
