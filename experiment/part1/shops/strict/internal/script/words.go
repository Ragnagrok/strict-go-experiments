package script

import (
	"regexp"
	"strconv"
	"strings"

	"shop/internal/amount"
	"shop/internal/shop"
)

var (
	codeForm  = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	orderForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
)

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

// arguments are the words of a command, to be read one after another. Reading one that is not there, or not of the form
// that is asked, gives a value that says nothing and makes all of them bad: end tells it.
type arguments struct {
	rest []word
	bad  bool
}

// end gives an error if some argument was bad, or if there are more than those read.
func (a *arguments) end() error {
	if a.bad || a.more() {
		return errBadCommand
	}
	return nil
}

func (a *arguments) more() bool {
	return len(a.rest) > 0
}

// take reads this word, if it is the next.
func (a *arguments) take(keyword string) bool {
	if !a.next(keyword) {
		return false
	}
	a.rest = a.rest[1:]
	return true
}

func (a *arguments) next(keyword string) bool {
	return a.more() && a.rest[0] == word{text: keyword, quoted: false}
}

// name reads a word, or a text between quotes.
func (a *arguments) name() string {
	if !a.more() {
		a.bad = true
		return ""
	}
	first := a.rest[0]
	a.rest = a.rest[1:]
	return first.text
}

// bare reads a word that may not have quotes.
func (a *arguments) bare() string {
	if a.more() && a.rest[0].quoted {
		a.bad = true
	}
	return a.name()
}

// code reads what is written as a SKU is.
func (a *arguments) code() string {
	return matching(a, codeForm.MatchString)
}

// matching reads a word of a form.
func matching(a *arguments, isGood func(string) bool) string {
	text := a.bare()
	if !isGood(text) {
		a.bad = true
	}
	return text
}

func (a *arguments) sku() shop.SKU {
	return shop.SKU(a.code())
}

func (a *arguments) warehouse() shop.Warehouse {
	return shop.Warehouse(a.code())
}

// warehouseOrMain reads a warehouse that may be left out.
func (a *arguments) warehouseOrMain() shop.Warehouse {
	if !a.more() {
		return shop.Main
	}
	return a.warehouse()
}

func (a *arguments) order() shop.OrderNumber {
	n, err := strconv.Atoi(matching(a, orderForm.MatchString))
	if err != nil {
		a.bad = true
		return 0
	}
	return shop.OrderNumber(n)
}

// parsed reads a number, or what is one inside, with a function that says if the word is good.
func parsed[T ~int | ~int64](a *arguments, parse func(string) (T, bool)) T {
	value, ok := parse(a.bare())
	if !ok {
		a.bad = true
	}
	return value
}

func (a *arguments) quantity() amount.Quantity {
	return parsed(a, amount.ParseQuantity)
}

func (a *arguments) percent() amount.Percent {
	return parsed(a, amount.ParsePercent)
}

func (a *arguments) state() shop.State {
	return parsed(a, shop.ParseState)
}

// money reads an amount, which may be 0.00.
func (a *arguments) money() amount.Money {
	return parsed(a, amount.ParseMoney)
}

// moneyAboveZero reads one that may not.
func (a *arguments) moneyAboveZero() amount.Money {
	m := a.money()
	if m == 0 {
		a.bad = true
	}
	return m
}

// measure reads the `kg` of what is sold by the kilo.
func (a *arguments) measure() shop.Measure {
	if a.take("kg") {
		return shop.ByKilo
	}
	return shop.ByUnit
}

// tax reads a percent that may be left out, also before the measure.
func (a *arguments) tax() amount.Percent {
	if !a.more() || a.next("kg") {
		return 0
	}
	return a.percent()
}

// discount reads a percent above 0%, or an amount above 0.00.
func (a *arguments) discount() shop.Discount {
	if !a.more() || !strings.HasSuffix(a.rest[0].text, "%") {
		return shop.AmountOff{Amount: a.moneyAboveZero()}
	}
	percent := a.percent()
	if percent == 0 {
		a.bad = true
	}
	return shop.PercentOff{Percent: percent}
}

// skus reads all the words that are left.
func (a *arguments) skus() []shop.SKU {
	var skus []shop.SKU
	for a.more() {
		skus = append(skus, a.sku())
	}
	return skus
}
