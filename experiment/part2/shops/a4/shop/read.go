package shop

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// isNothing says if a line is blank or a comment.
func isNothing(line string) bool {
	line = strings.TrimLeft(line, " ")
	return line == "" || line[0] == '#'
}

// readCommand says false for a line that does not have the form of a command.
func readCommand(line string) (command, bool) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	// The arguments are read from left to right, as Go evaluates the calls.
	a := &args{words: words[1:], bad: false}
	var c command
	switch words[0].text {
	case "product":
		c = setProduct{sku: a.sku(), name: a.name(), price: a.price(), tax: a.tax(), sold: a.measure()}
	case "bulk":
		c = setBulk{sku: a.sku(), qty: a.quantity(), price: a.price()}
	case "code":
		c = setCode{code: a.code(), discount: a.discount()}
	case "use":
		c = useCode{order: a.number(), code: a.codeOrNone()}
	case "receive":
		c = receive{sku: a.sku(), qty: a.quantity(), to: a.warehouseOr(mainWarehouse)}
	case "warehouse":
		c = newWarehouse{name: a.warehouse()}
	case "move":
		c = move{sku: a.sku(), qty: a.quantity(), from: a.warehouse(), to: a.warehouse()}
	case "stock":
		c = listStock{}
	case "order":
		c = newOrder{customer: a.name()}
	case "add":
		c = addLine{order: a.number(), sku: a.sku(), qty: a.quantity()}
	case "remove":
		c = removeLine{order: a.number(), sku: a.sku()}
	case "place":
		c = place{order: a.number()}
	case "ship":
		c = ship{order: a.number(), from: a.warehouseOr("")}
	case "return":
		c = returnItems{order: a.number(), sku: a.sku(), qty: a.quantity(), to: a.warehouseOr(mainWarehouse)}
	case "pay":
		c = pay{customer: a.name(), amount: a.price()}
	case "balance":
		c = balance{customer: a.name()}
	case "customers":
		c = listCustomers{}
	case "limit":
		c = setLimit{customer: a.name(), limit: a.amountOrNone()}
	case "cancel":
		c = cancel{order: a.number()}
	case "show":
		c = show{order: a.number()}
	case "orders":
		if a.more() {
			c = listOrders{states: []state{a.state()}}
		} else {
			c = listOrders{states: states}
		}
	default:
		return nil, false
	}
	return c, !a.bad && !a.more()
}

type word struct {
	text   string // without the quotes
	quoted bool
}

// split says false if there is a quote where there cannot be one.
func split(line string) ([]word, bool) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if inside, ok := strings.CutPrefix(line, `"`); ok {
			text, rest, closed := strings.Cut(inside, `"`)
			if !closed || text == "" || rest != "" && rest[0] != ' ' {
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

// args are the words after the command. Each method takes the next one, and leaves bad set if it is missing or is not of its form.
type args struct {
	words []word
	bad   bool
}

func (a *args) more() bool { return len(a.words) > 0 }

// nextIs says if there is a next word, without quotes, that is so. It does not take it.
func (a *args) nextIs(so func(text string) bool) bool {
	return a.more() && !a.words[0].quoted && so(a.words[0].text)
}

func (a *args) next() word {
	if !a.more() {
		a.bad = true
		return word{text: "", quoted: false}
	}
	w := a.words[0]
	a.words = a.words[1:]
	return w
}

// name is the only argument that can be quoted.
func (a *args) name() string { return a.next().text }

func (a *args) plain() string {
	w := a.next()
	if w.quoted {
		a.bad = true
	}
	return w.text
}

func (a *args) matching(form *regexp.Regexp) string {
	text := a.plain()
	if !form.MatchString(text) {
		a.bad = true
	}
	return text
}

var (
	skuForm    = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	// quantityForm has also 0, which is not a quantity.
	quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm   = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	// percentForm has every percent from 0% to 100%.
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

func (a *args) sku() string { return a.matching(skuForm) }

// code is written as a SKU is.
func (a *args) code() string { return a.matching(skuForm) }

// warehouse is written as a SKU is.
func (a *args) warehouse() string { return a.matching(skuForm) }

// warehouseOr is the other one if it is left out.
func (a *args) warehouseOr(other string) string {
	if !a.more() {
		return other
	}
	return a.warehouse()
}

// none takes the next word if it is none, and says if it was.
func (a *args) none() bool {
	is := a.nextIs(func(text string) bool { return text == "none" })
	if is {
		a.next()
	}
	return is
}

// codeOrNone is "" for none.
func (a *args) codeOrNone() string {
	if a.none() {
		return ""
	}
	return a.code()
}

// number is an ORDER.
func (a *args) number() int {
	n, err := strconv.Atoi(a.matching(numberForm))
	if err != nil {
		a.bad = true
	}
	return n
}

// quantity is a QTY, above 0.
func (a *args) quantity() quantity {
	whole, decimals, _ := strings.Cut(a.matching(quantityForm), ".")
	if a.bad {
		return 0
	}
	thousandths, err := strconv.ParseInt(whole+decimals+strings.Repeat("0", 3-len(decimals)), 10, 64)
	if err != nil || thousandths == 0 {
		a.bad = true
	}
	return quantity(thousandths)
}

func (a *args) amount() money {
	cents, err := strconv.ParseInt(strings.Replace(a.matching(amountForm), ".", "", 1), 10, 64)
	if err != nil {
		a.bad = true
	}
	return money(cents)
}

// amountOrNone is nil for none.
func (a *args) amountOrNone() *money {
	if a.none() {
		return nil
	}
	m := a.amount()
	return &m
}

// price is an amount above 0.00.
func (a *args) price() money {
	m := a.amount()
	if m <= 0 {
		a.bad = true
	}
	return m
}

func (a *args) percent() percent {
	n, err := strconv.Atoi(strings.TrimSuffix(a.matching(percentForm), "%"))
	if err != nil {
		a.bad = true
	}
	return percent(n)
}

// tax is 0% if it is left out.
func (a *args) tax() percent {
	if !a.more() || a.nextIs(isKg) {
		return 0
	}
	return a.percent()
}

func isKg(text string) bool { return text == "kg" }

// measure is by the unit if kg is left out.
func (a *args) measure() measure {
	if !a.nextIs(isKg) {
		return unit
	}
	a.next()
	return kilo
}

// discount is a percent or an amount, above 0, and then the SKUs that it is for, all the words that are left.
func (a *args) discount() discount {
	d := discount{percent: 0, amount: 0, skus: nil}
	if a.nextIs(func(text string) bool { return strings.HasSuffix(text, "%") }) {
		d.percent = a.percent()
		if d.percent == 0 {
			a.bad = true
		}
	} else {
		d.amount = a.price()
	}
	for a.more() {
		d.skus = append(d.skus, a.sku())
	}
	return d
}

func (a *args) state() state {
	st := state(a.plain())
	if !slices.Contains(states, st) {
		a.bad = true
	}
	return st
}
