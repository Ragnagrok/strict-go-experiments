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
		Offer Offer
		Sold  Measure
	}
	// SetBulk is the price of each in a line with From or more.
	SetBulk struct {
		SKU   string
		From  Quantity
		Price Money
	}
	// SetCode is for all the products if it has no SKUs.
	SetCode struct {
		Code     string
		Discount Discount
		SKUs     []string
	}
	NewWarehouse struct{ Name string }
	Receive      struct {
		SKU string
		Qty Quantity
		At  string
	}
	Move struct {
		SKU  string
		Qty  Quantity
		From string
		To   string
	}
	ListStock struct{}
	NewOrder  struct{ Customer string }
	AddLine   struct {
		Order int
		SKU   string
		Qty   Quantity
	}
	RemoveLine struct {
		Order int
		SKU   string
	}
	UseCode struct {
		Order int
		Code  string
	}
	UseNoCode struct{ Order int }
	Place     struct{ Order int }
	// Ship is from all the warehouses, and ShipFrom from one.
	Ship     struct{ Order int }
	ShipFrom struct {
		Order int
		From  string
	}
	Cancel struct{ Order int }
	Return struct {
		Order int
		SKU   string
		Qty   Quantity
		To    string
	}
	ShowOrder struct{ Order int }
	// ListOrders is for the orders that are in one of the States.
	ListOrders struct{ States []State }
	Pay        struct {
		Customer string
		Amount   Money
	}
	SetLimit struct {
		Customer string
		Most     Money
	}
	SetNoLimit    struct{ Customer string }
	ShowBalance   struct{ Customer string }
	ListCustomers struct{}
)

func (SetProduct) isCommand()    {}
func (SetBulk) isCommand()       {}
func (SetCode) isCommand()       {}
func (NewWarehouse) isCommand()  {}
func (Receive) isCommand()       {}
func (Move) isCommand()          {}
func (ListStock) isCommand()     {}
func (NewOrder) isCommand()      {}
func (AddLine) isCommand()       {}
func (RemoveLine) isCommand()    {}
func (UseCode) isCommand()       {}
func (UseNoCode) isCommand()     {}
func (Place) isCommand()         {}
func (Ship) isCommand()          {}
func (ShipFrom) isCommand()      {}
func (Cancel) isCommand()        {}
func (ShowOrder) isCommand()     {}
func (ListOrders) isCommand()    {}
func (Return) isCommand()        {}
func (Pay) isCommand()           {}
func (SetLimit) isCommand()      {}
func (SetNoLimit) isCommand()    {}
func (ShowBalance) isCommand()   {}
func (ListCustomers) isCommand() {}

// isNothing is for the blank lines and the comments.
func isNothing(line string) bool {
	text := strings.TrimLeft(line, " ")
	return text == "" || text[0] == '#'
}

// readCommand says false for a line that is not a command.
func readCommand(line string) (Command, bool) {
	words, ok := splitWords(line)
	if !ok {
		return nil, false
	}
	a := &arguments{words: words, bad: false}
	c, ok := a.command()
	if !ok || a.bad || len(a.words) > 0 {
		return nil, false
	}
	return c, true
}

// word is a part of a line, without its quotes.
type word struct {
	text   string
	quoted bool
}

// splitWords says false if there is a quote out of place.
func splitWords(line string) ([]word, bool) {
	var words []word
	for rest := strings.TrimLeft(line, " "); rest != ""; rest = strings.TrimLeft(rest, " ") {
		if after, ok := strings.CutPrefix(rest, `"`); ok {
			text, next, closed := strings.Cut(after, `"`)
			if !closed || text == "" || (next != "" && next[0] != ' ') {
				return nil, false
			}
			words, rest = append(words, word{text: text, quoted: true}), next
			continue
		}
		text, next, _ := strings.Cut(rest, " ")
		if strings.Contains(text, `"`) {
			return nil, false
		}
		words, rest = append(words, word{text: text, quoted: false}), next
	}
	return words, true
}

// arguments are the words still to be read. Each method takes the next one, and
// leaves bad set if it is missing or has another form.
type arguments struct {
	words []word
	bad   bool
}

// command says false if the first word is not that of a command.
func (a *arguments) command() (Command, bool) {
	switch a.plain() {
	case "product":
		return SetProduct{SKU: a.sku(), Offer: Offer{Name: a.name(), Price: a.price(), Tax: a.tax()}, Sold: a.measure()}, true
	case "bulk":
		return SetBulk{SKU: a.sku(), From: a.quantity(), Price: a.price()}, true
	case "code":
		return SetCode{Code: a.sku(), Discount: a.discount(), SKUs: a.skus()}, true
	case "receive":
		return Receive{SKU: a.sku(), Qty: a.quantity(), At: a.warehouse()}, true
	case "warehouse":
		return NewWarehouse{Name: a.sku()}, true
	case "move":
		return Move{SKU: a.sku(), Qty: a.quantity(), From: a.sku(), To: a.sku()}, true
	case "stock":
		return ListStock{}, true
	case "order":
		return NewOrder{Customer: a.name()}, true
	case "add":
		return AddLine{Order: a.number(), SKU: a.sku(), Qty: a.quantity()}, true
	case "remove":
		return RemoveLine{Order: a.number(), SKU: a.sku()}, true
	case "use":
		return a.use(), true
	case "place":
		return Place{Order: a.number()}, true
	case "ship":
		return a.ship(), true
	case "cancel":
		return Cancel{Order: a.number()}, true
	case "show":
		return ShowOrder{Order: a.number()}, true
	case "orders":
		return ListOrders{States: a.states()}, true
	case "return":
		return Return{Order: a.number(), SKU: a.sku(), Qty: a.quantity(), To: a.warehouse()}, true
	case "pay":
		return Pay{Customer: a.name(), Amount: a.price()}, true
	case "limit":
		return a.limit(), true
	case "balance":
		return ShowBalance{Customer: a.name()}, true
	case "customers":
		return ListCustomers{}, true
	}
	return nil, false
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

// name is the only argument that can go between quotes.
func (a *arguments) name() string { return a.next().text }

func (a *arguments) plain() string {
	w := a.next()
	a.bad = a.bad || w.quoted
	return w.text
}

func (a *arguments) matching(form *regexp.Regexp) string {
	text := a.plain()
	a.bad = a.bad || !form.MatchString(text)
	return text
}

var (
	skuForm      = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm   = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	quantityForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm   = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm  = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// sku is a SKU, a CODE or a warehouse, which are written alike.
func (a *arguments) sku() string { return a.matching(skuForm) }

// skus are all the words that are left.
func (a *arguments) skus() []string {
	var skus []string
	for len(a.words) > 0 {
		skus = append(skus, a.sku())
	}
	return skus
}

// warehouse is the main one if there is nothing more.
func (a *arguments) warehouse() string {
	if len(a.words) == 0 {
		return mainWarehouse
	}
	return a.sku()
}

// ship is an order, and maybe a warehouse.
func (a *arguments) ship() Command {
	n := a.number()
	if len(a.words) == 0 {
		return Ship{Order: n}
	}
	return ShipFrom{Order: n, From: a.sku()}
}

// number is an ORDER.
func (a *arguments) number() int { return a.integer(a.matching(numberForm)) }

// quantity is a QTY, which is above 0.
func (a *arguments) quantity() Quantity {
	whole, decimals, _ := strings.Cut(a.matching(quantityForm), ".")
	q := Quantity(a.integer(whole + (decimals + "000")[:3]))
	a.bad = a.bad || q == 0
	return q
}

// amount is an AMOUNT, which may be 0.00.
func (a *arguments) amount() Money {
	return Money(a.integer(strings.Replace(a.matching(amountForm), ".", "", 1)))
}

// price is an AMOUNT above 0.00.
func (a *arguments) price() Money {
	m := a.amount()
	a.bad = a.bad || m == 0
	return m
}

func (a *arguments) percent() Percent {
	return Percent(a.integer(strings.TrimSuffix(a.matching(percentForm), "%")))
}

// byKilo is the word that ends a product that is sold by the kilo.
const byKilo = "kg"

// tax is 0% if it is left out.
func (a *arguments) tax() Percent {
	if len(a.words) == 0 || a.words[0].text == byKilo {
		return 0
	}
	return a.percent()
}

// measure is by the unit if there is nothing more.
func (a *arguments) measure() Measure {
	if a.takes(byKilo) {
		return ByKilo
	}
	return ByUnit
}

// discount is a percent or an AMOUNT, above 0 both.
func (a *arguments) discount() Discount {
	if len(a.words) > 0 && strings.HasSuffix(a.words[0].text, "%") {
		p := a.percent()
		a.bad = a.bad || p == 0
		return p
	}
	return a.price()
}

// use is an order and a code, or `none`, which no code can be called.
func (a *arguments) use() Command {
	n := a.number()
	if a.takes("none") {
		return UseNoCode{Order: n}
	}
	return UseCode{Order: n, Code: a.sku()}
}

// limit is a customer and an AMOUNT, or `none`.
func (a *arguments) limit() Command {
	customer := a.name()
	if a.takes("none") {
		return SetNoLimit{Customer: customer}
	}
	return SetLimit{Customer: customer, Most: a.amount()}
}

// takes reads the next word only if it is that one.
func (a *arguments) takes(text string) bool {
	if len(a.words) == 0 || a.words[0].text != text {
		return false
	}
	a.plain()
	return true
}

func (a *arguments) integer(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		a.bad = true
		return 0
	}
	return n
}

// states is the one that is written, or all of them if there is nothing more.
func (a *arguments) states() []State {
	if len(a.words) == 0 {
		return allStates()
	}
	text := a.plain()
	for _, s := range allStates() {
		if string(s) == text {
			return []State{s}
		}
	}
	a.bad = true
	return nil
}
