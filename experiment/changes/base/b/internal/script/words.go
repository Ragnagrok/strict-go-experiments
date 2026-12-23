package script

import "strings"

// word is one of a line, without its quotes.
type word struct {
	text   string
	quoted bool
}

// split gives the words of a line, if its quotes are where they may be.
func split(line string) ([]word, bool) {
	var words []word
	rest := strings.TrimLeft(line, " ")
	for rest != "" {
		quoted, isQuoted := strings.CutPrefix(rest, `"`)
		if !isQuoted {
			text, after, _ := strings.Cut(rest, " ")
			if strings.Contains(text, `"`) {
				return nil, false
			}
			words = append(words, word{text: text, quoted: false})
			rest = strings.TrimLeft(after, " ")
			continue
		}
		text, after, closed := strings.Cut(quoted, `"`)
		if !closed || text == "" || (after != "" && !strings.HasPrefix(after, " ")) {
			return nil, false
		}
		words = append(words, word{text: text, quoted: true})
		rest = strings.TrimLeft(after, " ")
	}
	return words, true
}

// Line is a command with one argument, which goes between quotes if it cannot go without them. If it has quotes inside,
// the command is a bad one.
func Line(command, argument string) string {
	if strings.ContainsAny(argument, ` "`) {
		argument = `"` + argument + `"`
	}
	return command + " " + argument
}
