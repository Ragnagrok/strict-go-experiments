package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// Command is a line of the input, already read.
type Command interface{ isCommand() }

type (
	SetProduct struct {
		SKU, Name string
		Price     Money
		Tax       Percent
		Unit      Unit
	}
	SetBulk struct {
		SKU   string
		Qty   Qty
		Price Money
	}
	// SetCode is for all the products if it has no SKUs.
	SetCode struct {
		Code     string
		Discount Discount
		SKUs     []string
	}
	// UseCode leaves the order without a code if Code is empty.
	UseCode struct {
		Order int
		Code  string
	}
	AddWarehouse struct{ Name string }
	Receive      struct {
		SKU       string
		Qty       Qty
		Warehouse string
	}
	Move struct {
		SKU      string
		Qty      Qty
		From, To string
	}
	Stock     struct{}
	OpenOrder struct{ Customer string }
	AddLine   struct {
		Order int
		SKU   string
		Qty   Qty
	}
	RemoveLine struct {
		Order int
		SKU   string
	}
	Place struct{ Order int }
	// Ship is from all the warehouses if Warehouse is empty.
	Ship struct {
		Order     int
		Warehouse string
	}
	Cancel struct{ Order int }
	Return struct {
		Order     int
		SKU       string
		Qty       Qty
		Warehouse string
	}
	Show struct{ Order int }
	// Orders lists the orders in one of States.
	Orders struct{ States []State }
	Pay    struct {
		Customer string
		Amount   Money
	}
	// SetLimit leaves the customer without a limit if Limit is nil.
	SetLimit struct {
		Customer string
		Limit    *Money
	}
	Balance   struct{ Customer string }
	Customers struct{}
)

func (SetProduct) isCommand()   {}
func (SetBulk) isCommand()      {}
func (SetCode) isCommand()      {}
func (UseCode) isCommand()      {}
func (AddWarehouse) isCommand() {}
func (Receive) isCommand()      {}
func (Move) isCommand()         {}
func (Stock) isCommand()        {}
func (OpenOrder) isCommand()    {}
func (AddLine) isCommand()      {}
func (RemoveLine) isCommand()   {}
func (Place) isCommand()        {}
func (Ship) isCommand()         {}
func (Cancel) isCommand()       {}
func (Show) isCommand()         {}
func (Orders) isCommand()       {}
func (Return) isCommand()       {}
func (Pay) isCommand()          {}
func (SetLimit) isCommand()     {}
func (Balance) isCommand()      {}
func (Customers) isCommand()    {}

// isNothing says whether a line is blank or a comment.
func isNothing(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text == "" || text[0] == '#'
}

// readCommand says false for a line that is not a command.
func readCommand(line string) (Command, bool) {
	words, ok := split(line)
	if !ok {
		return nil, false
	}
	a := &args{words: words, bad: false}
	var c Command
	switch a.plain() {
	case "product":
		c = SetProduct{SKU: a.sku(), Name: a.name(), Price: a.price(), Tax: a.taxIfAny(), Unit: a.unitIfAny()}
	case "bulk":
		c = SetBulk{SKU: a.sku(), Qty: a.quantity(), Price: a.price()}
	case "code":
		c = SetCode{Code: a.code(), Discount: a.discount(), SKUs: a.skus()}
	case "use":
		c = UseCode{Order: a.number(), Code: a.codeOrNone()}
	case "receive":
		c = Receive{SKU: a.sku(), Qty: a.quantity(), Warehouse: a.warehouseOr(mainWarehouse)}
	case "warehouse":
		c = AddWarehouse{Name: a.warehouse()}
	case "move":
		c = Move{SKU: a.sku(), Qty: a.quantity(), From: a.warehouse(), To: a.warehouse()}
	case "stock":
		c = Stock{}
	case "order":
		c = OpenOrder{Customer: a.name()}
	case "add":
		c = AddLine{Order: a.number(), SKU: a.sku(), Qty: a.quantity()}
	case "remove":
		c = RemoveLine{Order: a.number(), SKU: a.sku()}
	case "place":
		c = Place{Order: a.number()}
	case "ship":
		c = Ship{Order: a.number(), Warehouse: a.warehouseOr("")}
	case "cancel":
		c = Cancel{Order: a.number()}
	case "return":
		c = Return{Order: a.number(), SKU: a.sku(), Qty: a.quantity(), Warehouse: a.warehouseOr(mainWarehouse)}
	case "pay":
		c = Pay{Customer: a.name(), Amount: a.price()}
	case "limit":
		c = SetLimit{Customer: a.name(), Limit: a.amountOrNone()}
	case "balance":
		c = Balance{Customer: a.name()}
	case "customers":
		c = Customers{}
	case "show":
		c = Show{Order: a.number()}
	case "orders":
		if a.atEnd() {
			c = Orders{States: allStates}
		} else {
			c = Orders{States: []State{a.state()}}
		}
	default:
		return nil, false
	}
	return c, !a.bad && a.atEnd()
}

type word struct {
	text   string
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
		if quoted, ok := strings.CutPrefix(line, `"`); ok {
			text, rest, closed := strings.Cut(quoted, `"`)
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

// args takes the words of a command one by one. One that is missing, or not of the form asked for, makes it bad.
type args struct {
	words []word
	bad   bool
}

func (a *args) atEnd() bool { return len(a.words) == 0 }

// peek is the next word, or an empty one if there are no more.
func (a *args) peek() word {
	if a.atEnd() {
		return word{text: "", quoted: false}
	}
	return a.words[0]
}

func (a *args) next() word {
	w := a.peek()
	if a.atEnd() {
		a.bad = true
		return w
	}
	a.words = a.words[1:]
	return w
}

// name is the only one that can be between quotes.
func (a *args) name() string { return a.next().text }

func (a *args) plain() string {
	w := a.next()
	if w.quoted {
		a.bad = true
	}
	return w.text
}

func (a *args) match(form *regexp.Regexp) string {
	text := a.plain()
	if !form.MatchString(text) {
		a.bad = true
	}
	return text
}

var (
	skuForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm  = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	qtyForm     = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

func (a *args) sku() string { return a.match(skuForm) }

// skus takes all the words that are left.
func (a *args) skus() []string {
	var skus []string
	for !a.atEnd() {
		skus = append(skus, a.sku())
	}
	return skus
}

// code is written as a SKU is.
func (a *args) code() string { return a.match(skuForm) }

// codeOrNone is empty for none.
func (a *args) codeOrNone() string {
	if a.peek().text == "none" {
		a.plain()
		return ""
	}
	return a.code()
}

// warehouse is written as a SKU is.
func (a *args) warehouse() string { return a.match(skuForm) }

// warehouseOr is this other one if there are no more words.
func (a *args) warehouseOr(other string) string {
	if a.atEnd() {
		return other
	}
	return a.warehouse()
}

func (a *args) number() int { return a.whole(a.match(numberForm)) }

// quantity is above 0, and may have decimals.
func (a *args) quantity() Qty {
	units, decimals, _ := strings.Cut(a.match(qtyForm), ".")
	qty := Qty(a.whole(units + (decimals + "000")[:3]))
	if qty == 0 {
		a.bad = true
	}
	return qty
}

func (a *args) amount() Money {
	return Money(a.whole(strings.Replace(a.match(amountForm), ".", "", 1)))
}

// price is an amount above 0.00.
func (a *args) price() Money {
	amount := a.amount()
	if amount == 0 {
		a.bad = true
	}
	return amount
}

// amountOrNone is nil for none.
func (a *args) amountOrNone() *Money {
	if a.peek().text == "none" {
		a.plain()
		return nil
	}
	amount := a.amount()
	return &amount
}

func (a *args) percent() Percent {
	return Percent(a.whole(strings.TrimSuffix(a.match(percentForm), "%")))
}

// kiloWord says that a product is sold by the kilo.
const kiloWord = "kg"

// taxIfAny is 0% if there is none before the unit or the end.
func (a *args) taxIfAny() Percent {
	if a.atEnd() || a.peek().text == kiloWord {
		return 0
	}
	return a.percent()
}

// unitIfAny is Each if there are no more words.
func (a *args) unitIfAny() Unit {
	if a.atEnd() {
		return Each
	}
	if a.plain() != kiloWord {
		a.bad = true
	}
	return Kilo
}

// discount is a percent or an amount, above 0.
func (a *args) discount() Discount {
	if !strings.HasSuffix(a.peek().text, "%") {
		return AmountOff{Amount: a.price()}
	}
	percent := a.percent()
	if percent == 0 {
		a.bad = true
	}
	return PercentOff{Percent: percent}
}

func (a *args) whole(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		a.bad = true
	}
	return n
}

func (a *args) state() State {
	text := a.plain()
	for _, s := range allStates {
		if s.String() == text {
			return s
		}
	}
	a.bad = true
	return Draft
}
