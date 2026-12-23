package shop

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// word is a piece of a line. Only a name can be quoted, and its text is without the quotes.
type word struct {
	text   string
	quoted bool
}

// splitWords says false if there is a quote where it cannot be.
func splitWords(line string) ([]word, bool) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if quoted, ok := strings.CutPrefix(line, `"`); ok {
			text, rest, closed := strings.Cut(quoted, `"`)
			if !closed || text == "" || (rest != "" && rest[0] != ' ') {
				return nil, false
			}
			words, line = append(words, word{text: text, quoted: true}), rest
			continue
		}
		text, rest, _ := strings.Cut(line, " ")
		if strings.Contains(text, `"`) {
			return nil, false
		}
		words, line = append(words, word{text: text, quoted: false}), rest
	}
}

// args are the words of a command that are still to be read. Each method reads the next one; when one of them is not
// of its form, bad stays true, and what was read is of no use.
type args struct {
	words []word
	bad   bool
}

func (a *args) done() bool { return len(a.words) == 0 }

func (a *args) next() word {
	if a.done() {
		a.bad = true
		return word{}
	}
	w := a.words[0]
	a.words = a.words[1:]
	return w
}

// plain reads a word without quotes that has the form.
func (a *args) plain(form *regexp.Regexp) string {
	w := a.next()
	if w.quoted || !form.MatchString(w.text) {
		a.bad = true
	}
	return w.text
}

var (
	skuForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm  = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	qtyForm     = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
	anyForm     = regexp.MustCompile(``)
)

func (a *args) name() string { return a.next().text }

func (a *args) sku() string { return a.plain(skuForm) }

func (a *args) number() int { return a.whole(a.plain(numberForm)) }

// qty reads a quantity, which is above 0.
func (a *args) qty() measure {
	whole, decimals, _ := strings.Cut(a.plain(qtyForm), ".")
	m := measure(a.whole(whole + (decimals + "000")[:3]))
	if m == 0 {
		a.bad = true
	}
	return m
}

// unit reads the word kg, if it is the next one.
func (a *args) unit() unit {
	if a.literal("kg") {
		return byKilo
	}
	return byUnit
}

func (a *args) amount() money {
	return money(a.whole(strings.Replace(a.plain(amountForm), ".", "", 1)))
}

// price reads an amount above 0.00.
func (a *args) price() money {
	m := a.amount()
	if m == 0 {
		a.bad = true
	}
	return m
}

// limit reads an amount, or the word none, which is nil.
func (a *args) limit() *money {
	if a.literal("none") {
		return nil
	}
	m := a.amount()
	return &m
}

func (a *args) percent() percent {
	return percent(a.whole(strings.TrimSuffix(a.plain(percentForm), "%")))
}

// discount reads a percent or an amount, above 0 both.
func (a *args) discount() discount {
	if a.done() || !strings.HasSuffix(a.words[0].text, "%") {
		return a.price()
	}
	p := a.percent()
	if p == 0 {
		a.bad = true
	}
	return p
}

func (a *args) warehouse() string { return a.plain(skuForm) }

func (a *args) code() string { return a.plain(skuForm) }

// literal reads that word, without quotes, if it is the next one.
func (a *args) literal(text string) bool {
	if a.done() || a.words[0] != (word{text: text, quoted: false}) {
		return false
	}
	a.next()
	return true
}

// noCode is the code of an order that has none.
const noCode = ""

// codeOrNone reads a code, or the word none, which is noCode.
func (a *args) codeOrNone() string {
	if a.literal("none") {
		return noCode
	}
	return a.code()
}

func (a *args) state() state {
	s := state(a.plain(anyForm))
	if !slices.Contains(states, s) {
		a.bad = true
	}
	return s
}

func (a *args) whole(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		a.bad = true
	}
	return n
}
