package shop

import "strings"

// word is a piece of a line: what is between spaces, or between quotes, which are not in its text.
type word struct {
	text   string
	quoted bool
}

// splitWords says false when a quote is where it cannot be.
func splitWords(line string) ([]word, bool) {
	var words []word
	rest := strings.TrimLeft(line, " ")
	for rest != "" {
		var w word
		if inside, ok := strings.CutPrefix(rest, `"`); ok {
			text, after, closed := strings.Cut(inside, `"`)
			if !closed || text == "" || (after != "" && after[0] != ' ') {
				return nil, false
			}
			w, rest = word{text: text, quoted: true}, after
		} else {
			text, after, _ := strings.Cut(rest, " ")
			if strings.Contains(text, `"`) {
				return nil, false
			}
			w, rest = word{text: text, quoted: false}, after
		}
		words = append(words, w)
		rest = strings.TrimLeft(rest, " ")
	}
	return words, true
}
