package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// word is a part of a line; its text does not have the quotes.
type word struct {
	text   string
	quoted bool
}

// isNothing says whether a line is blank or a comment.
func isNothing(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text == "" || strings.HasPrefix(text, "#")
}

// split says false for a line with a quote out of place.
func split(line string) ([]word, bool) {
	var words []word
	for rest := strings.TrimLeft(line, " "); rest != ""; rest = strings.TrimLeft(rest, " ") {
		if inside, quoted := strings.CutPrefix(rest, `"`); quoted {
			text, after, closed := strings.Cut(inside, `"`)
			if !closed || text == "" || (after != "" && !strings.HasPrefix(after, " ")) {
				return nil, false
			}
			words, rest = append(words, word{text: text, quoted: true}), after
			continue
		}
		text, after, _ := strings.Cut(rest, " ")
		if strings.Contains(text, `"`) {
			return nil, false
		}
		words, rest = append(words, word{text: text, quoted: false}), after
	}
	return words, true
}

// reader takes the words of a line one by one, each as what it has to be. After one that is not, ok is false for good.
type reader struct {
	words []word
	ok    bool
}

// done says whether every word was as it had to be, and none is left.
func (r *reader) done() bool { return r.ok && len(r.words) == 0 }

func (r *reader) next() word {
	if len(r.words) == 0 {
		r.ok = false
		return word{text: "", quoted: false}
	}
	w := r.words[0]
	r.words = r.words[1:]
	return w
}

// sees says whether the next word is this one, without quotes.
func (r *reader) sees(text string) bool {
	return len(r.words) > 0 && r.words[0] == word{text: text, quoted: false}
}

// skip takes the next word only if it is this one, without quotes, and says whether it was.
func (r *reader) skip(text string) bool {
	if !r.sees(text) {
		return false
	}
	r.words = r.words[1:]
	return true
}

// name is a word or a text between quotes.
func (r *reader) name() string { return r.next().text }

// plain is a word without quotes.
func (r *reader) plain() string {
	w := r.next()
	r.ok = r.ok && !w.quoted
	return w.text
}

var skuForm = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)

func (r *reader) sku() string {
	s := r.plain()
	r.ok = r.ok && skuForm.MatchString(s)
	return s
}

// skus are all the words that are left.
func (r *reader) skus() []string {
	var skus []string
	for len(r.words) > 0 {
		skus = append(skus, r.sku())
	}
	return skus
}

// code is written as a SKU is.
func (r *reader) code() string { return r.sku() }

// warehouse is written as a SKU is.
func (r *reader) warehouse() string { return r.sku() }

// warehouseOr is this one if no word is left.
func (r *reader) warehouseOr(other string) string {
	if len(r.words) == 0 {
		return other
	}
	return r.warehouse()
}

var numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)

// number is that of an order.
func (r *reader) number() int {
	s := r.plain()
	n, err := strconv.Atoi(s)
	r.ok = r.ok && err == nil && numberForm.MatchString(s)
	return n
}

func (r *reader) quantity() Quantity {
	q, ok := readQuantity(r.plain())
	r.ok = r.ok && ok
	return q
}

// amount may be 0.00.
func (r *reader) amount() Money {
	m, ok := readMoney(r.plain())
	r.ok = r.ok && ok
	return m
}

// price is an amount above 0.00.
func (r *reader) price() Money {
	m := r.amount()
	r.ok = r.ok && m > 0
	return m
}

const kilo = "kg"

// measure is by the unit if it is not said.
func (r *reader) measure() Measure {
	if r.skip(kilo) {
		return ByKilo
	}
	return ByUnit
}

// tax is 0% if it is left out, before the end or the measure.
func (r *reader) tax() Percent {
	if len(r.words) == 0 || r.sees(kilo) {
		return 0
	}
	p, ok := readPercent(r.plain())
	r.ok = r.ok && ok
	return p
}

func (r *reader) discount() Discount {
	s := r.plain()
	if p, ok := readPercent(s); ok {
		r.ok = r.ok && p > 0
		return p
	}
	m, ok := readMoney(s)
	r.ok = r.ok && ok && m > 0
	return m
}

func (r *reader) state() State {
	s, ok := readState(r.plain())
	r.ok = r.ok && ok
	return s
}
