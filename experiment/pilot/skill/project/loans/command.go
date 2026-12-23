package loans

import (
	"regexp"
	"strconv"
	"strings"
)

// Command is a line of the input, already read.
type Command interface{ isCommand() }

type (
	AddBook struct {
		N     int
		Title string
	}
	Lend struct {
		N      int
		Person string
	}
	Return struct{ N int }
	List   struct{}
)

func (AddBook) isCommand() {}
func (Lend) isCommand()    {}
func (Return) isCommand()  {}
func (List) isCommand()    {}

// readCommand says false for a line that is not a command.
func readCommand(line string) (Command, bool) {
	words := strings.Fields(line)
	switch {
	case len(words) == 1 && words[0] == "list":
		return List{}, true
	case len(words) < 2:
		return nil, false
	}
	n, ok := number(words[1])
	if !ok {
		return nil, false
	}
	switch args := words[2:]; {
	case words[0] == "book" && len(args) == 1:
		return AddBook{N: n, Title: args[0]}, true
	case words[0] == "lend" && len(args) == 1:
		return Lend{N: n, Person: args[0]}, true
	case words[0] == "return" && len(args) == 0:
		return Return{N: n}, true
	}
	return nil, false
}

var numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)

func number(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && numberForm.MatchString(s)
}
