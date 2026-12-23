package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// Command is a line of the input, already read.
type Command interface{ isCommand() }

type (
	Product struct {
		SKU, Name string
		Price     int  // in cents, above 0
		Tax       int  // a percent, from 0 to 100
		Kg        bool // sold by the kilo, not by the unit
	}
	Warehouse struct{ Name string }
	Receive   struct {
		SKU       string
		Qty       quantity
		Warehouse string
	}
	Move struct {
		SKU, From, To string
		Qty           quantity
	}
	Bulk struct {
		SKU   string
		Qty   quantity
		Price int // in cents, above 0
	}
	Code struct {
		Name string
		Off  Off
		SKUs []string // none: the code is for all the products
	}
	Use struct {
		Order int
		Code  string // "" for none
	}
	Stock struct{}
	Open  struct{ Customer string }
	Add   struct {
		Order int
		SKU   string
		Qty   quantity
	}
	Remove struct {
		Order int
		SKU   string
	}
	Place    struct{ Order int }
	Ship     struct{ Order int }
	ShipFrom struct {
		Order     int
		Warehouse string
	}
	Cancel   struct{ Order int }
	Show     struct{ Order int }
	Orders   struct{}
	OrdersIn struct{ State state }
	Return   struct {
		Order     int
		SKU       string
		Qty       quantity
		Warehouse string
	}
	Pay struct {
		Customer string
		Amount   int
	}
	Balance   struct{ Customer string }
	Customers struct{}
	Limit     struct {
		Customer string
		None     bool
		Amount   int
	}
)

// Off is what a discount takes: a percent, or an amount in cents.
type Off struct {
	Percent bool
	Value   int
}

func (Product) isCommand()   {}
func (Warehouse) isCommand() {}
func (Receive) isCommand()   {}
func (Move) isCommand()      {}
func (Bulk) isCommand()      {}
func (Code) isCommand()      {}
func (Use) isCommand()       {}
func (Stock) isCommand()     {}
func (Open) isCommand()      {}
func (Add) isCommand()       {}
func (Remove) isCommand()    {}
func (Place) isCommand()     {}
func (Ship) isCommand()      {}
func (ShipFrom) isCommand()  {}
func (Cancel) isCommand()    {}
func (Show) isCommand()      {}
func (Orders) isCommand()    {}
func (OrdersIn) isCommand()  {}
func (Return) isCommand()    {}
func (Pay) isCommand()       {}
func (Balance) isCommand()   {}
func (Customers) isCommand() {}
func (Limit) isCommand()     {}

// word is a word of a line, and whether it was between quotes.
type word struct {
	text   string
	quoted bool
}

// isWord says whether a word is this text, and not between quotes: as the keywords none, kg and waiting are.
func isWord(w word, text string) bool {
	return !w.quoted && w.text == text
}

// words splits a line into its words. It says false when a quote is not around a whole word,
// is not closed, or goes around nothing.
func words(line string) ([]word, bool) {
	var ws []word
	rest := line
	for {
		rest = strings.TrimLeft(rest, " ")
		if rest == "" {
			return ws, true
		}
		if rest[0] == '"' {
			end := strings.IndexByte(rest[1:], '"')
			if end < 1 {
				return nil, false
			}
			after := rest[end+2:]
			if after != "" && after[0] != ' ' {
				return nil, false
			}
			ws = append(ws, word{text: rest[1 : end+1], quoted: true})
			rest = after
			continue
		}
		end := strings.IndexByte(rest, ' ')
		if end < 0 {
			end = len(rest)
		}
		token := rest[:end]
		if strings.Contains(token, `"`) {
			return nil, false
		}
		ws = append(ws, word{text: token, quoted: false})
		rest = rest[end:]
	}
}

var (
	skuForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm  = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	amountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// plainSKU reads a SKU, which is never between quotes. A warehouse is written as a SKU is.
func plainSKU(w word) (string, bool) {
	return w.text, !w.quoted && skuForm.MatchString(w.text)
}

// plainSKUs reads SKUs, which may be none.
func plainSKUs(ws []word) ([]string, bool) {
	skus := make([]string, 0, len(ws))
	for _, w := range ws {
		sku, ok := plainSKU(w)
		if !ok {
			return nil, false
		}
		skus = append(skus, sku)
	}
	return skus, true
}

// plainNumber reads an ORDER, which is a whole number.
func plainNumber(w word) (int, bool) {
	if w.quoted || !numberForm.MatchString(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(w.text)
	return n, err == nil
}

// plainAmount reads an AMOUNT as cents: "1.50" is 150.
func plainAmount(w word) (int, bool) {
	if w.quoted || !amountForm.MatchString(w.text) {
		return 0, false
	}
	cents, err := strconv.Atoi(strings.Replace(w.text, ".", "", 1))
	return cents, err == nil
}

// plainPercent reads a whole percent from 0% to 100%, as in a TAX.
func plainPercent(w word) (int, bool) {
	if w.quoted || !percentForm.MatchString(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSuffix(w.text, "%"))
	return n, err == nil
}

// plainOff reads a DISCOUNT: a percent from 1% to 100%, or an AMOUNT above 0.00.
func plainOff(w word) (Off, bool) {
	if strings.HasSuffix(w.text, "%") {
		n, ok := plainPercent(w)
		return Off{Percent: true, Value: n}, ok && n > 0
	}
	cents, ok := plainAmount(w)
	return Off{Percent: false, Value: cents}, ok && cents > 0
}

// stateNamed reads the name of a state, as in orders draft.
func stateNamed(name string) (state, bool) {
	for _, st := range []state{draft, placed, sending, shipped, cancelled, waiting} {
		if st.String() == name {
			return st, true
		}
	}
	return draft, false
}

// readCommand reads a line that is a command, and says false for a line that is not one.
func readCommand(text string) (Command, bool) {
	ws, ok := words(text)
	if !ok || len(ws) == 0 || ws[0].quoted {
		return nil, false
	}
	return parse(ws[0].text, ws[1:])
}

// parse reads a command from its verb and its words. Each form is the one in SPEC.md and the changes.
func parse(verb string, args []word) (Command, bool) {
	switch {
	case verb == "product":
		return parseProduct(args)
	case verb == "warehouse" && len(args) == 1:
		if name, ok := plainSKU(args[0]); ok {
			return Warehouse{Name: name}, true
		}
	case verb == "receive" && (len(args) == 2 || len(args) == 3):
		sku, okSKU := plainSKU(args[0])
		qty, okQty := plainQty(args[1])
		wh, okWH := mainWarehouse, true
		if len(args) == 3 {
			wh, okWH = plainSKU(args[2])
		}
		if okSKU && okQty && okWH {
			return Receive{SKU: sku, Qty: qty, Warehouse: wh}, true
		}
	case verb == "move" && len(args) == 4:
		sku, okSKU := plainSKU(args[0])
		qty, okQty := plainQty(args[1])
		from, okFrom := plainSKU(args[2])
		to, okTo := plainSKU(args[3])
		if okSKU && okQty && okFrom && okTo {
			return Move{SKU: sku, Qty: qty, From: from, To: to}, true
		}
	case verb == "bulk" && len(args) == 3:
		sku, okSKU := plainSKU(args[0])
		qty, okQty := plainQty(args[1])
		price, okPrice := plainAmount(args[2])
		if okSKU && okQty && okPrice && price > 0 {
			return Bulk{SKU: sku, Qty: qty, Price: price}, true
		}
	case verb == "code" && len(args) >= 2:
		name, okName := plainSKU(args[0])
		off, okOff := plainOff(args[1])
		skus, okSKUs := plainSKUs(args[2:])
		if okName && okOff && okSKUs {
			return Code{Name: name, Off: off, SKUs: skus}, true
		}
	case verb == "use" && len(args) == 2:
		n, okOrder := plainNumber(args[0])
		if okOrder && isWord(args[1], "none") {
			return Use{Order: n, Code: ""}, true
		}
		code, okCode := plainSKU(args[1])
		if okOrder && okCode {
			return Use{Order: n, Code: code}, true
		}
	case verb == "stock" && len(args) == 0:
		return Stock{}, true
	case verb == "order" && len(args) == 1:
		return Open{Customer: args[0].text}, true
	case verb == "add" && len(args) == 3:
		n, okOrder := plainNumber(args[0])
		sku, okSKU := plainSKU(args[1])
		qty, okQty := plainQty(args[2])
		if okOrder && okSKU && okQty {
			return Add{Order: n, SKU: sku, Qty: qty}, true
		}
	case verb == "remove" && len(args) == 2:
		n, okOrder := plainNumber(args[0])
		sku, okSKU := plainSKU(args[1])
		if okOrder && okSKU {
			return Remove{Order: n, SKU: sku}, true
		}
	case verb == "place" && len(args) == 1:
		if n, ok := plainNumber(args[0]); ok {
			return Place{Order: n}, true
		}
	case verb == "ship" && len(args) == 1:
		if n, ok := plainNumber(args[0]); ok {
			return Ship{Order: n}, true
		}
	case verb == "ship" && len(args) == 2:
		n, okOrder := plainNumber(args[0])
		wh, okWH := plainSKU(args[1])
		if okOrder && okWH {
			return ShipFrom{Order: n, Warehouse: wh}, true
		}
	case verb == "cancel" && len(args) == 1:
		if n, ok := plainNumber(args[0]); ok {
			return Cancel{Order: n}, true
		}
	case verb == "show" && len(args) == 1:
		if n, ok := plainNumber(args[0]); ok {
			return Show{Order: n}, true
		}
	case verb == "return" && (len(args) == 3 || len(args) == 4):
		n, okOrder := plainNumber(args[0])
		sku, okSKU := plainSKU(args[1])
		qty, okQty := plainQty(args[2])
		wh, okWH := mainWarehouse, true
		if len(args) == 4 {
			wh, okWH = plainSKU(args[3])
		}
		if okOrder && okSKU && okQty && okWH {
			return Return{Order: n, SKU: sku, Qty: qty, Warehouse: wh}, true
		}
	case verb == "pay" && len(args) == 2:
		cents, ok := plainAmount(args[1])
		if ok && cents > 0 {
			return Pay{Customer: args[0].text, Amount: cents}, true
		}
	case verb == "balance" && len(args) == 1:
		return Balance{Customer: args[0].text}, true
	case verb == "customers" && len(args) == 0:
		return Customers{}, true
	case verb == "limit" && len(args) == 2:
		if isWord(args[1], "none") {
			return Limit{Customer: args[0].text, None: true, Amount: 0}, true
		}
		if cents, ok := plainAmount(args[1]); ok {
			return Limit{Customer: args[0].text, None: false, Amount: cents}, true
		}
	case verb == "orders" && len(args) == 0:
		return Orders{}, true
	case verb == "orders" && len(args) == 1 && !args[0].quoted:
		if st, ok := stateNamed(args[0].text); ok {
			return OrdersIn{State: st}, true
		}
	}
	return nil, false
}

// parseProduct reads product SKU NAME PRICE [TAX] [kg]: the TAX may be left out, and then it is 0%, and
// the kg says that the product is sold by the kilo.
func parseProduct(args []word) (Command, bool) {
	kg := len(args) > 0 && isWord(args[len(args)-1], "kg")
	if kg {
		args = args[:len(args)-1]
	}
	if len(args) != 3 && len(args) != 4 {
		return nil, false
	}
	sku, okSKU := plainSKU(args[0])
	price, okPrice := plainAmount(args[2])
	tax, okTax := 0, true
	if len(args) == 4 {
		tax, okTax = plainPercent(args[3])
	}
	if okSKU && okPrice && okTax && price > 0 {
		return Product{SKU: sku, Name: args[1].text, Price: price, Tax: tax, Kg: kg}, true
	}
	return nil, false
}
