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
	// SetBulk is the price of each in a line with From or more.
	SetBulk struct {
		SKU   string
		From  Qty
		Price Money
	}
	// SetCode is a discount for the SKUs, or for all products if there are none.
	SetCode struct {
		Code     string
		Discount Discount
		SKUs     []string
	}
	NewWarehouse struct{ Name string }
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
	Stock    struct{}
	NewOrder struct{ Customer string }
	Add      struct {
		Order int
		SKU   string
		Qty   Qty
	}
	Remove struct {
		Order int
		SKU   string
	}
	// Use gives the order the discount of the code, or none if it is "".
	Use struct {
		Order int
		Code  string
	}
	Place struct{ Order int }
	// Ship sends what the order has in the Warehouse, or in all of them if it is "".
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
	Pay struct {
		Customer string
		Amount   Money
	}
	// SetLimit is the most that the customer may owe, or no limit if it is nil.
	SetLimit struct {
		Customer string
		Most     *Money
	}
	Balance   struct{ Customer string }
	Customers struct{}
	Show      struct{ Order int }
	// Orders lists those in the state Only, or all of them if it is "".
	Orders struct{ Only State }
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
func (Return) isCommand()       {}
func (Pay) isCommand()          {}
func (SetLimit) isCommand()     {}
func (Balance) isCommand()      {}
func (Customers) isCommand()    {}
func (Show) isCommand()         {}
func (Orders) isCommand()       {}

// isNothing is true for blank lines and comments.
func isNothing(line string) bool {
	line = strings.TrimLeft(line, " ")
	return line == "" || line[0] == '#'
}

// readCommand says false for a line that is not a command.
func readCommand(line string) (Command, bool) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	a := &args{rest: words[1:]}
	var c Command
	switch words[0].text {
	case "product":
		c = SetProduct{SKU: a.sku(), Name: a.name(), Price: a.price(), Tax: a.tax(), Unit: a.unit()}
	case "bulk":
		c = SetBulk{SKU: a.sku(), From: a.qty(), Price: a.price()}
	case "code":
		c = SetCode{Code: a.code(), Discount: a.discount(), SKUs: a.skus()}
	case "receive":
		c = Receive{SKU: a.sku(), Qty: a.qty(), Warehouse: a.warehouseOr(firstWarehouse)}
	case "warehouse":
		c = NewWarehouse{Name: a.warehouse()}
	case "move":
		c = Move{SKU: a.sku(), Qty: a.qty(), From: a.warehouse(), To: a.warehouse()}
	case "stock":
		c = Stock{}
	case "order":
		c = NewOrder{Customer: a.name()}
	case "add":
		c = Add{Order: a.number(), SKU: a.sku(), Qty: a.qty()}
	case "remove":
		c = Remove{Order: a.number(), SKU: a.sku()}
	case "use":
		c = Use{Order: a.number(), Code: a.codeOrNone()}
	case "place":
		c = Place{Order: a.number()}
	case "ship":
		c = Ship{Order: a.number(), Warehouse: a.warehouseOr("")}
	case "cancel":
		c = Cancel{Order: a.number()}
	case "return":
		c = Return{Order: a.number(), SKU: a.sku(), Qty: a.qty(), Warehouse: a.warehouseOr(firstWarehouse)}
	case "pay":
		c = Pay{Customer: a.name(), Amount: a.price()}
	case "limit":
		c = SetLimit{Customer: a.name(), Most: a.amountOrNone()}
	case "balance":
		c = Balance{Customer: a.name()}
	case "customers":
		c = Customers{}
	case "show":
		c = Show{Order: a.number()}
	case "orders":
		if len(a.rest) == 0 {
			c = Orders{Only: ""}
		} else {
			c = Orders{Only: a.state()}
		}
	default:
		return nil, false
	}
	return c, a.done()
}

type word struct {
	text   string
	quoted bool // it was between quotes, which text does not have
}

// split says false if there is a quote where it cannot be.
func split(line string) ([]word, bool) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if line[0] == '"' {
			text, rest, closed := strings.Cut(line[1:], `"`)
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

// args reads the words after the command one by one. Once one is missing or has another form, bad is true, and what is
// read is of no use.
type args struct {
	rest []word
	bad  bool
}

// done is true if every word was read and had its form.
func (a *args) done() bool { return !a.bad && len(a.rest) == 0 }

func (a *args) next() word {
	if len(a.rest) == 0 {
		a.bad = true
		return word{text: "", quoted: false}
	}
	w := a.rest[0]
	a.rest = a.rest[1:]
	return w
}

func (a *args) name() string { return a.next().text }

// is says if the next word is one without quotes that has the form, and does not read it.
func (a *args) is(form *regexp.Regexp) bool {
	return len(a.rest) > 0 && !a.rest[0].quoted && form.MatchString(a.rest[0].text)
}

// plain is a word without quotes that has the form.
func (a *args) plain(form *regexp.Regexp) string {
	if !a.is(form) {
		a.bad = true
	}
	return a.next().text
}

var (
	skuForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	qtyForm     = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	kiloForm    = regexp.MustCompile(`^kg$`)
	numberForm  = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	amountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
	noneForm    = regexp.MustCompile(`^none$`)
	stateForm   = regexp.MustCompile(`^(draft|waiting|placed|sending|shipped|cancelled)$`)
)

func (a *args) sku() string { return a.plain(skuForm) }

// skus are all the words that are left.
func (a *args) skus() []string {
	var skus []string
	for len(a.rest) > 0 {
		skus = append(skus, a.sku())
	}
	return skus
}

// warehouse is written as a SKU is.
func (a *args) warehouse() string { return a.plain(skuForm) }

// warehouseOr is the other if it is left out.
func (a *args) warehouseOr(other string) string {
	if len(a.rest) == 0 {
		return other
	}
	return a.warehouse()
}

// code is written as a SKU is.
func (a *args) code() string { return a.plain(skuForm) }

// codeOrNone is "" for none.
func (a *args) codeOrNone() string {
	if a.is(noneForm) {
		a.next()
		return ""
	}
	return a.code()
}

func (a *args) state() State { return State(a.plain(stateForm)) }

// qty is above 0, and may have decimals: those that a product may have are for the shop to say.
func (a *args) qty() Qty {
	whole, decimals, _ := strings.Cut(a.plain(qtyForm), ".")
	n, err := strconv.ParseInt(whole+(decimals + "000")[:3], 10, 64)
	if err != nil || n == 0 {
		a.bad = true
	}
	return Qty(n)
}

// unit is the kilo if it says kg, and the unit if it is left out.
func (a *args) unit() Unit {
	if a.is(kiloForm) {
		a.next()
		return ByKilo
	}
	return ByUnit
}

func (a *args) number() int {
	n, err := strconv.Atoi(a.plain(numberForm))
	if err != nil {
		a.bad = true
	}
	return n
}

func (a *args) amount() Money {
	cents, err := strconv.ParseInt(strings.Replace(a.plain(amountForm), ".", "", 1), 10, 64)
	if err != nil {
		a.bad = true
	}
	return Money(cents)
}

// amountOrNone is nil for none.
func (a *args) amountOrNone() *Money {
	if a.is(noneForm) {
		a.next()
		return nil
	}
	return new(a.amount())
}

// price is an amount above 0.00.
func (a *args) price() Money {
	m := a.amount()
	if m == 0 {
		a.bad = true
	}
	return m
}

func (a *args) percent() Percent {
	n, err := strconv.ParseInt(strings.TrimSuffix(a.plain(percentForm), "%"), 10, 64)
	if err != nil {
		a.bad = true
	}
	return Percent(n)
}

// tax is 0% if it is left out.
func (a *args) tax() Percent {
	if len(a.rest) == 0 || a.is(kiloForm) {
		return 0
	}
	return a.percent()
}

// discount is a percent or an amount, above 0.
func (a *args) discount() Discount {
	if !a.is(percentForm) {
		return a.price()
	}
	p := a.percent()
	if p == 0 {
		a.bad = true
	}
	return p
}
