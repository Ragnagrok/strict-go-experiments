package shop

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// SKU is the code of a product.
type SKU string

// Code is the code of a discount.
type Code string

// noCode is that of an order without a discount.
const noCode Code = ""

// Warehouse is the code of a place where the shop keeps its products.
type Warehouse string

// mainWarehouse is the one that there is from the start.
const mainWarehouse Warehouse = "MAIN"

// anyWarehouse is that of a command that names none.
const anyWarehouse Warehouse = ""

// Command is a line of the input, already read: its form is right, though what it names may not exist.
type Command interface{ isCommand() }

type (
	SetProduct struct {
		SKU   SKU
		Name  string
		Price Money
		Tax   Percent
		Unit  Unit
	}
	// SetBulk is the price of each in an order with Qty or more.
	SetBulk struct {
		SKU   SKU
		Qty   Qty
		Price Money
	}
	// SetCode is for all the products if there are no SKUs.
	SetCode struct {
		Code     Code
		Discount Discount
		SKUs     []SKU
	}
	NewWarehouse struct{ Warehouse Warehouse }
	Receive      struct {
		SKU SKU
		Qty Qty
		To  Warehouse
	}
	Move struct {
		SKU      SKU
		Qty      Qty
		From, To Warehouse
	}
	Stock    struct{}
	NewOrder struct{ Customer string }
	Add      struct {
		Order int
		SKU   SKU
		Qty   Qty
	}
	Remove struct {
		Order int
		SKU   SKU
	}
	// Use has noCode to leave the order without one.
	Use struct {
		Order int
		Code  Code
	}
	Place struct{ Order int }
	// Ship has anyWarehouse to send from all of them.
	Ship struct {
		Order int
		From  Warehouse
	}
	Cancel struct{ Order int }
	Return struct {
		Order int
		SKU   SKU
		Qty   Qty
		To    Warehouse
	}
	Show struct{ Order int }
	// Orders lists those in any of States.
	Orders struct{ States []State }
	Pay    struct {
		Customer string
		Amount   Money
	}
	Balance   struct{ Customer string }
	Customers struct{}
	// SetLimit has noLimit to take the limit away.
	SetLimit struct {
		Customer string
		Limit    Money
	}
)

func (SetProduct) isCommand()   {}
func (SetBulk) isCommand()      {}
func (SetCode) isCommand()      {}
func (NewWarehouse) isCommand() {}
func (Receive) isCommand()      {}
func (Move) isCommand()         {}
func (Stock) isCommand()        {}
func (NewOrder) isCommand()     {}
func (Add) isCommand()          {}
func (Remove) isCommand()       {}
func (Use) isCommand()          {}
func (Place) isCommand()        {}
func (Ship) isCommand()         {}
func (Cancel) isCommand()       {}
func (Show) isCommand()         {}
func (Orders) isCommand()       {}
func (Return) isCommand()       {}
func (Pay) isCommand()          {}
func (Balance) isCommand()      {}
func (Customers) isCommand()    {}
func (SetLimit) isCommand()     {}

// commands has how to read the arguments of each command.
var commands = map[string]func(*arguments) Command{
	"product": func(a *arguments) Command {
		return SetProduct{SKU: a.sku(), Name: a.name(), Price: a.price(), Tax: a.tax(), Unit: a.unit()}
	},
	"bulk": func(a *arguments) Command { return SetBulk{SKU: a.sku(), Qty: a.qty(), Price: a.price()} },
	"code": func(a *arguments) Command {
		return SetCode{Code: a.code(), Discount: a.discount(), SKUs: a.skus()}
	},
	"warehouse": func(a *arguments) Command { return NewWarehouse{Warehouse: a.warehouse()} },
	"receive": func(a *arguments) Command {
		return Receive{SKU: a.sku(), Qty: a.qty(), To: a.warehouseOr(mainWarehouse)}
	},
	"move": func(a *arguments) Command {
		return Move{SKU: a.sku(), Qty: a.qty(), From: a.warehouse(), To: a.warehouse()}
	},
	"stock":  func(*arguments) Command { return Stock{} },
	"order":  func(a *arguments) Command { return NewOrder{Customer: a.name()} },
	"add":    func(a *arguments) Command { return Add{Order: a.number(), SKU: a.sku(), Qty: a.qty()} },
	"remove": func(a *arguments) Command { return Remove{Order: a.number(), SKU: a.sku()} },
	"use":    func(a *arguments) Command { return Use{Order: a.number(), Code: a.codeOrNone()} },
	"place":  func(a *arguments) Command { return Place{Order: a.number()} },
	"ship":   func(a *arguments) Command { return Ship{Order: a.number(), From: a.warehouseOr(anyWarehouse)} },
	"cancel": func(a *arguments) Command { return Cancel{Order: a.number()} },
	"return": func(a *arguments) Command {
		return Return{Order: a.number(), SKU: a.sku(), Qty: a.qty(), To: a.warehouseOr(mainWarehouse)}
	},
	"pay":       func(a *arguments) Command { return Pay{Customer: a.name(), Amount: a.price()} },
	"balance":   func(a *arguments) Command { return Balance{Customer: a.name()} },
	"customers": func(*arguments) Command { return Customers{} },
	"limit":     func(a *arguments) Command { return SetLimit{Customer: a.name(), Limit: a.amountOrNone()} },
	"show":      func(a *arguments) Command { return Show{Order: a.number()} },
	"orders": func(a *arguments) Command {
		if len(a.words) == 0 {
			return Orders{States: states}
		}
		return Orders{States: []State{a.state()}}
	},
}

// isNothing is true of a line that is blank or a comment.
func isNothing(line string) bool {
	line = strings.TrimLeft(line, " ")
	return line == "" || line[0] == '#'
}

// readCommand says false for a line that is not of the form of a command.
func readCommand(line string) (Command, bool) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	read, ok := commands[words[0].text]
	if !ok {
		return nil, false
	}
	a := &arguments{words: words[1:], bad: false}
	c := read(a)
	return c, !a.bad && len(a.words) == 0
}

type word struct {
	text   string // without the quotes
	quoted bool
}

// split says false if there is a quote where it cannot be.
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

// arguments are the words that are still to read. Each method takes the next one; when it is missing or is not of
// its form, bad is true from then on.
type arguments struct {
	words []word
	bad   bool
}

// nextIs says if the text of the next word has this form, and does not take it.
func (a *arguments) nextIs(form *regexp.Regexp) bool {
	return len(a.words) > 0 && form.MatchString(a.words[0].text)
}

func (a *arguments) next() word {
	if len(a.words) == 0 {
		a.bad = true
		return word{text: "", quoted: false}
	}
	w := a.words[0]
	a.words = a.words[1:]
	return w
}

// plain is the next word, which has no quotes and is of this form.
func (a *arguments) plain(form *regexp.Regexp) string {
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
	kiloForm    = regexp.MustCompile(`^kg$`)
	amountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,2})%$`)
	noneForm    = regexp.MustCompile(`^none$`)
	stateForm   = regexp.MustCompile(`^[a-z]+$`)
)

func (a *arguments) name() string { return a.next().text }

func (a *arguments) sku() SKU { return SKU(a.plain(skuForm)) }

// skus are all the words that are left, which may be none.
func (a *arguments) skus() []SKU {
	var skus []SKU
	for len(a.words) > 0 {
		skus = append(skus, a.sku())
	}
	return skus
}

// code is written as a SKU is.
func (a *arguments) code() Code { return Code(a.plain(skuForm)) }

func (a *arguments) codeOrNone() Code {
	if a.nextIs(noneForm) {
		a.plain(noneForm)
		return noCode
	}
	return a.code()
}

// warehouse is written as a SKU is.
func (a *arguments) warehouse() Warehouse { return Warehouse(a.plain(skuForm)) }

// warehouseOr is the last argument, which may be left out.
func (a *arguments) warehouseOr(missing Warehouse) Warehouse {
	if len(a.words) == 0 {
		return missing
	}
	return a.warehouse()
}

func (a *arguments) percent() Percent {
	p := Percent(a.digits(strings.TrimSuffix(a.plain(percentForm), "%")))
	if p > 100 {
		a.bad = true
	}
	return p
}

// tax may be left out, and then it is 0%.
func (a *arguments) tax() Percent {
	if len(a.words) == 0 || a.nextIs(kiloForm) {
		return 0
	}
	return a.percent()
}

// unit is the last argument, which is left out in what is sold by the unit.
func (a *arguments) unit() Unit {
	if len(a.words) == 0 {
		return ByUnit
	}
	a.plain(kiloForm)
	return ByKilo
}

// discount is a percent or an amount, above 0.
func (a *arguments) discount() Discount {
	if !a.nextIs(percentForm) {
		return AmountOff(a.price())
	}
	p := a.percent()
	if p == 0 {
		a.bad = true
	}
	return PercentOff(p)
}

func (a *arguments) number() int { return a.digits(a.plain(numberForm)) }

// qty is above 0, and may have decimals: only a product says if it can have them.
func (a *arguments) qty() Qty {
	whole, decimals, _ := strings.Cut(a.plain(qtyForm), ".")
	q := Qty(a.digits(whole))*one + Qty(a.digits((decimals + "000")[:3]))
	if q == 0 {
		a.bad = true
	}
	return q
}

func (a *arguments) amount() Money {
	return Money(a.digits(strings.Replace(a.plain(amountForm), ".", "", 1)))
}

// amountOrNone is noLimit for none.
func (a *arguments) amountOrNone() Money {
	if a.nextIs(noneForm) {
		a.plain(noneForm)
		return noLimit
	}
	return a.amount()
}

// price is an amount above 0.00.
func (a *arguments) price() Money {
	m := a.amount()
	if m == 0 {
		a.bad = true
	}
	return m
}

func (a *arguments) state() State {
	s := State(a.plain(stateForm))
	if !slices.Contains(states, s) {
		a.bad = true
	}
	return s
}

func (a *arguments) digits(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		a.bad = true
	}
	return n
}
