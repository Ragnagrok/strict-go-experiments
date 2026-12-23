// Package script reads the commands of a shop, a line each, and writes their answers.
package script

import (
	"strings"

	"shop/internal/shop"
)

const errorPrefix = "error: "

// IsCommand says if a line is a command, good or bad, and not a blank or a comment.
func IsCommand(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text != "" && !strings.HasPrefix(text, "#")
}

// Run does in a shop what a line says, and gives the lines that it answers.
func Run(s *shop.Shop, line string) []string {
	if !IsCommand(line) {
		return nil
	}
	c, err := parse(line)
	if err != nil {
		return answerError(err)
	}
	answer, err := c.run(s)
	if err != nil {
		return answerError(err)
	}
	return answer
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
