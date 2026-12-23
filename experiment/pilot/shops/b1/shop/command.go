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
		SKU   string
		Unit  Unit
		Offer Offer
	}
	SetBulk struct {
		SKU   string
		Qty   Quantity
		Price Money
	}
	SetCode struct {
		Code  string
		Terms Terms
	}
	NewWarehouse struct{ Warehouse string }
	Receive      struct {
		SKU       string
		Qty       Quantity
		Warehouse string
	}
	Move struct {
		SKU  string
		Qty  Quantity
		From string
		To   string
	}
	Stock    struct{}
	NewOrder struct{ Customer string }
	Add      struct {
		Order int
		SKU   string
		Qty   Quantity
	}
	Remove struct {
		Order int
		SKU   string
	}
	Use struct {
		Order int
		Code  string
	}
	UseNone  struct{ Order int }
	Place    struct{ Order int }
	Ship     struct{ Order int }
	ShipFrom struct {
		Order     int
		Warehouse string
	}
	Cancel struct{ Order int }
	Return struct {
		Order     int
		SKU       string
		Qty       Quantity
		Warehouse string
	}
	Show     struct{ Order int }
	Orders   struct{}
	OrdersIn struct{ State State }
	Pay      struct {
		Customer string
		Amount   Money
	}
	Balance   struct{ Customer string }
	Customers struct{}
	SetLimit  struct {
		Customer string
		Limit    limit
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
func (UseNone) isCommand()      {}
func (Place) isCommand()        {}
func (Ship) isCommand()         {}
func (ShipFrom) isCommand()     {}
func (Cancel) isCommand()       {}
func (Return) isCommand()       {}
func (Show) isCommand()         {}
func (Orders) isCommand()       {}
func (OrdersIn) isCommand()     {}
func (Pay) isCommand()          {}
func (Balance) isCommand()      {}
func (Customers) isCommand()    {}
func (SetLimit) isCommand()     {}

// isNothing is for the lines that are not commands, nor wrong: the blank ones and the comments.
func isNothing(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text == "" || text[0] == '#'
}

// readCommand says false for a line that is not of the form of a command.
func readCommand(line string) (Command, bool) {
	words, ok := split(line)
	if !ok {
		return nil, false
	}
	a := &arguments{rest: words, ok: true}
	// The arguments are read from left to right, and a.end() after them.
	switch a.plain() {
	case "product":
		return SetProduct{SKU: a.sku(), Offer: Offer{Name: a.name(), Price: a.price(), Tax: a.tax()}, Unit: a.unit()}, a.end()
	case "bulk":
		return SetBulk{SKU: a.sku(), Qty: a.quantity(), Price: a.price()}, a.end()
	case "code":
		return SetCode{Code: a.sku(), Terms: Terms{Discount: a.discount(), SKUs: a.skus()}}, a.end()
	case "warehouse":
		return NewWarehouse{Warehouse: a.sku()}, a.end()
	case "receive":
		return Receive{SKU: a.sku(), Qty: a.quantity(), Warehouse: a.warehouse()}, a.end()
	case "move":
		return Move{SKU: a.sku(), Qty: a.quantity(), From: a.sku(), To: a.sku()}, a.end()
	case "stock":
		return Stock{}, a.end()
	case "order":
		return NewOrder{Customer: a.name()}, a.end()
	case "add":
		return Add{Order: a.number(), SKU: a.sku(), Qty: a.quantity()}, a.end()
	case "remove":
		return Remove{Order: a.number(), SKU: a.sku()}, a.end()
	case "use":
		n := a.number()
		if a.isNext("none") {
			a.next()
			return UseNone{Order: n}, a.end()
		}
		return Use{Order: n, Code: a.sku()}, a.end()
	case "place":
		return Place{Order: a.number()}, a.end()
	case "ship":
		n := a.number()
		if !a.more() {
			return Ship{Order: n}, a.end()
		}
		return ShipFrom{Order: n, Warehouse: a.sku()}, a.end()
	case "cancel":
		return Cancel{Order: a.number()}, a.end()
	case "return":
		return Return{Order: a.number(), SKU: a.sku(), Qty: a.quantity(), Warehouse: a.warehouse()}, a.end()
	case "show":
		return Show{Order: a.number()}, a.end()
	case "orders":
		if !a.more() {
			return Orders{}, a.end()
		}
		return OrdersIn{State: a.state()}, a.end()
	case "pay":
		return Pay{Customer: a.name(), Amount: a.price()}, a.end()
	case "balance":
		return Balance{Customer: a.name()}, a.end()
	case "customers":
		return Customers{}, a.end()
	case "limit":
		return SetLimit{Customer: a.name(), Limit: a.limit()}, a.end()
	}
	return nil, false
}

type word struct {
	text   string
	quoted bool // it was between quotes, which are not in text
}

// split says false if there is a quote where it cannot be. Only the space separates: a tab is a character like the others.
func split(line string) ([]word, bool) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if quoted, ok := strings.CutPrefix(line, `"`); ok {
			text, after, closed := strings.Cut(quoted, `"`)
			if !closed || text == "" || (after != "" && after[0] != ' ') {
				return nil, false
			}
			words, line = append(words, word{text: text, quoted: true}), after
			continue
		}
		text, after, _ := strings.Cut(line, " ")
		if strings.Contains(text, `"`) {
			return nil, false
		}
		words, line = append(words, word{text: text, quoted: false}), after
	}
}

// arguments gives the words of a line one by one. When one is missing or has another form, ok is false from then on.
type arguments struct {
	rest []word
	ok   bool
}

func (a *arguments) next() word {
	if len(a.rest) == 0 {
		a.ok = false
		return word{text: "", quoted: false}
	}
	w := a.rest[0]
	a.rest = a.rest[1:]
	return w
}

func (a *arguments) more() bool { return len(a.rest) > 0 }

// isNext says if the next word is this one, without quotes.
func (a *arguments) isNext(text string) bool {
	return a.more() && a.rest[0] == word{text: text, quoted: false}
}

// end says if all the words were right, and there are no more.
func (a *arguments) end() bool { return a.ok && len(a.rest) == 0 }

func (a *arguments) require(ok bool) { a.ok = a.ok && ok }

// name is the only argument that can go between quotes.
func (a *arguments) name() string { return a.next().text }

func (a *arguments) plain() string {
	w := a.next()
	a.require(!w.quoted)
	return w.text
}

var (
	skuForm    = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
)

func (a *arguments) sku() string {
	s := a.plain()
	a.require(skuForm.MatchString(s))
	return s
}

// skus is all the words that are left.
func (a *arguments) skus() []string {
	var skus []string
	for a.more() {
		skus = append(skus, a.sku())
	}
	return skus
}

// warehouse is the main one if there are no more words.
func (a *arguments) warehouse() string {
	if !a.more() {
		return mainWarehouse
	}
	return a.sku()
}

func (a *arguments) number() int {
	s := a.plain()
	n, err := strconv.Atoi(s)
	a.require(err == nil && numberForm.MatchString(s))
	return n
}

func (a *arguments) quantity() Quantity {
	q, ok := readQuantity(a.plain())
	a.require(ok)
	return q
}

func (a *arguments) money() Money {
	m, ok := readMoney(a.plain())
	a.require(ok)
	return m
}

// price is any money above 0.00.
func (a *arguments) price() Money {
	m := a.money()
	a.require(m > 0)
	return m
}

func (a *arguments) limit() limit {
	if a.isNext("none") {
		a.next()
		return noLimit{}
	}
	return upTo{most: a.money()}
}

// tax is 0% if it is left out.
func (a *arguments) tax() Percent {
	if !a.more() || a.isNext(kilos) {
		return 0
	}
	p, ok := readPercent(a.plain())
	a.require(ok)
	return p
}

// kilos is the word for a product that is sold by the kilo.
const kilos = "kg"

// unit is ByUnit if there are no more words.
func (a *arguments) unit() Unit {
	if !a.more() {
		return ByUnit
	}
	a.require(a.isNext(kilos))
	a.next()
	return ByKilo
}

func (a *arguments) discount() Discount {
	text := a.plain()
	if p, ok := readPercent(text); ok {
		a.require(p > 0)
		return PercentOff{Percent: p}
	}
	m, ok := readMoney(text)
	a.require(ok && m > 0)
	return AmountOff{Amount: m}
}

func (a *arguments) state() State {
	s, ok := readState(a.plain())
	a.require(ok)
	return s
}
