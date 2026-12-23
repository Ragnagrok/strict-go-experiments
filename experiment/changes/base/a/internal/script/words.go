package script

import (
	"errors"
	"strings"
)

var errBadCommand = errors.New("bad command")

type word struct {
	text   string
	quoted bool
}

// split cuts a line in words. It fails if there is a quote out of place.
func split(line string) ([]word, error) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, nil
		}
		var w word
		if quoted, ok := strings.CutPrefix(line, `"`); ok {
			text, rest, closed := strings.Cut(quoted, `"`)
			if !closed || text == "" || (rest != "" && rest[0] != ' ') {
				return nil, errBadCommand
			}
			w, line = word{text, true}, rest
		} else {
			text, rest, _ := strings.Cut(line, " ")
			if strings.Contains(text, `"`) {
				return nil, errBadCommand
			}
			w, line = word{text, false}, rest
		}
		words = append(words, w)
	}
}
