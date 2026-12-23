package shop

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// command is a line of the input, already read. To add one: its type, its form in readCommand, and what it does in do.go.
type command interface {
	// do writes what the command answers, or fails and leaves the shop as it was.
	do(s *Shop) (string, error)
}

type (
	setProduct struct {
		sku   string
		unit  unit
		label label
	}
	setBulk struct {
		sku   string
		from  quantity
		price cents
	}
	setCode struct {
		code     string
		discount discount
	}
	addWarehouse struct{ name string }
	receive      struct {
		sku       string
		qty       quantity
		warehouse string
	}
	move struct {
		sku      string
		qty      quantity
		from, to string
	}
	listStock struct{}
	newOrder  struct{ customer string }
	addLine   struct {
		order int
		sku   string
		qty   quantity
	}
	removeLine struct {
		order int
		sku   string
	}
	useCode struct {
		order int
		code  string // "" for none
	}
	place struct{ order int }
	ship  struct {
		order     int
		warehouse string // "" for all
	}
	cancel      struct{ order int }
	returnGoods struct {
		order     int
		sku       string
		qty       quantity
		warehouse string
	}
	pay struct {
		customer string
		amount   cents
	}
	setLimit struct {
		customer string
		limit    limit
	}
	showBalance   struct{ customer string }
	listCustomers struct{}
	showOrder     struct{ order int }
	listOrders    struct{ in []state } // those in one of these states
)

// readCommand says false for a line that is not of the form of any command.
func readCommand(line string) (command, bool) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	a := args{rest: words[1:]}
	var c command
	switch words[0].text {
	case "product":
		c = setProduct{sku: a.sku(), label: label{name: a.name(), price: a.price(), tax: a.tax()}, unit: a.unit()}
	case "bulk":
		c = setBulk{sku: a.sku(), from: a.quantity(), price: a.price()}
	case "code":
		c = setCode{code: a.code(), discount: a.discount()}
	case "receive":
		c = receive{sku: a.sku(), qty: a.quantity(), warehouse: a.warehouseOr(mainWarehouse)}
	case "warehouse":
		c = addWarehouse{name: a.warehouse()}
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
	case "use":
		c = useCode{order: a.number(), code: a.codeOrNone()}
	case "place":
		c = place{order: a.number()}
	case "ship":
		c = ship{order: a.number(), warehouse: a.warehouseOr("")}
	case "cancel":
		c = cancel{order: a.number()}
	case "return":
		c = returnGoods{order: a.number(), sku: a.sku(), qty: a.quantity(), warehouse: a.warehouseOr(mainWarehouse)}
	case "pay":
		c = pay{customer: a.name(), amount: a.price()}
	case "limit":
		c = setLimit{customer: a.name(), limit: a.limit()}
	case "balance":
		c = showBalance{customer: a.name()}
	case "customers":
		c = listCustomers{}
	case "show":
		c = showOrder{order: a.number()}
	case "orders":
		in := states
		if len(a.rest) > 0 {
			in = []state{a.state()}
		}
		c = listOrders{in: in}
	default:
		return nil, false
	}
	return c, !a.bad && len(a.rest) == 0
}

// args takes the words of a command one by one. It turns bad, and stays so, when one is missing or is not of its form.
type args struct {
	rest []word
	bad  bool
}

func (a *args) next() word {
	if len(a.rest) == 0 {
		a.bad = true
		return word{}
	}
	w := a.rest[0]
	a.rest = a.rest[1:]
	return w
}

// name is the only one that can go between quotes.
func (a *args) name() string { return a.next().text }

func (a *args) plain(form *regexp.Regexp) string {
	w := a.next()
	if w.quoted || !form.MatchString(w.text) {
		a.bad = true
		return ""
	}
	return w.text
}

var (
	skuForm      = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	numberForm   = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	amountForm   = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm  = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
	stateForm    = regexp.MustCompile(`^[a-z]+$`)
)

func (a *args) sku() string { return a.plain(skuForm) }

// code is written as a SKU is.
func (a *args) code() string { return a.plain(skuForm) }

// warehouse is written as a SKU is.
func (a *args) warehouse() string { return a.plain(skuForm) }

// warehouseOr can be left out at the end of a command, and then it is the other.
func (a *args) warehouseOr(other string) string {
	if len(a.rest) == 0 {
		return other
	}
	return a.warehouse()
}

// nextIs says if the next word is this one, without quotes, and does not take it.
func (a *args) nextIs(text string) bool { return len(a.rest) > 0 && a.rest[0] == (word{text: text}) }

// take takes this word, if it is the next one.
func (a *args) take(text string) bool {
	if !a.nextIs(text) {
		return false
	}
	a.next()
	return true
}

// codeOrNone is "" for the word none.
func (a *args) codeOrNone() string {
	if a.take("none") {
		return ""
	}
	return a.code()
}

// limit is an amount, or the word none.
func (a *args) limit() limit {
	if a.take("none") {
		return limit{}
	}
	return limit{set: true, most: a.amount()}
}

func (a *args) number() int { return a.digits(a.plain(numberForm)) }

// quantity is above 0, and has up to three decimals.
func (a *args) quantity() quantity {
	whole, decimals, _ := strings.Cut(a.plain(quantityForm), ".")
	q := quantity(a.digits(whole + (decimals + "000")[:3]))
	if q == 0 {
		a.bad = true
	}
	return q
}

func (a *args) amount() cents {
	return cents(a.digits(strings.Replace(a.plain(amountForm), ".", "", 1)))
}

// price is an amount above 0.00.
func (a *args) price() cents {
	n := a.amount()
	if n == 0 {
		a.bad = true
	}
	return n
}

func (a *args) percent() percent {
	return percent(a.digits(strings.TrimSuffix(a.plain(percentForm), "%")))
}

// tax can be left out, at the end of a command or before the unit, and then it is 0%.
func (a *args) tax() percent {
	if len(a.rest) == 0 || a.nextIs(kiloWord) {
		return 0
	}
	return a.percent()
}

// kiloWord says in a command that a product is sold by the kilo.
const kiloWord = "kg"

// unit is the kilo if the command says so, and else the piece.
func (a *args) unit() unit {
	if a.take(kiloWord) {
		return kilo
	}
	return piece
}

// discount is a percent above 0% or an amount, and the SKUs that it is for, up to the end of the command.
func (a *args) discount() discount {
	var d discount
	if len(a.rest) > 0 && strings.HasSuffix(a.rest[0].text, "%") {
		d.percent = a.percent()
		if d.percent == 0 {
			a.bad = true
		}
	} else {
		d.amount = a.price()
	}
	for len(a.rest) > 0 {
		d.skus = append(d.skus, a.sku())
	}
	return d
}

func (a *args) digits(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		a.bad = true
	}
	return n
}

func (a *args) state() state {
	st := state(a.plain(stateForm))
	if !slices.Contains(states, st) {
		a.bad = true
	}
	return st
}

// word is a word of a line, without its quotes if it had them.
type word struct {
	text   string
	quoted bool
}

// split says false when a quote is where it cannot be. Only the space separates: a tab is one more character.
func split(line string) ([]word, bool) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		quoted := line[0] == '"'
		var text string
		if quoted {
			var closed bool
			text, line, closed = strings.Cut(line[1:], `"`)
			if !closed || text == "" || line != "" && line[0] != ' ' {
				return nil, false
			}
		} else {
			text, line, _ = strings.Cut(line, " ")
			if strings.Contains(text, `"`) {
				return nil, false
			}
		}
		words = append(words, word{text: text, quoted: quoted})
	}
}
