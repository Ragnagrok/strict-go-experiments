package shop

import (
	"strconv"
	"strings"
)

// Command is a line of the input, already read: what it asks for, with its arguments checked.
type Command interface{ isCommand() }

// A QTY is written in thousandths in these commands: 2.5 is 2500. What is not sold by the kilo is whole.
type (
	Product struct {
		SKU   string
		Name  string
		Price int  // cents, above 0: a unit, or a kilo for what is sold by the kilo
		Tax   int  // percent, from 0 to 100; 0 when the line gives none
		Kg    bool // sold by the kilo: its quantities may have decimals
	}
	Bulk struct {
		SKU   string
		Qty   int // thousandths, above 0
		Price int // cents, above 0
	}
	Code struct {
		Code    string
		Percent int      // from 1 to 100, or 0 when the code takes an amount
		Amount  int      // cents, above 0, when Percent is 0
		SKUs    []string // the products it is for; none means all of them
	}
	// Use gives an order the discount of Code, or takes it away when None is set.
	Use struct {
		Order int
		Code  string
		None  bool
	}
	Receive struct {
		SKU       string
		Qty       int    // thousandths, above 0
		Warehouse string // where it arrives: mainWarehouse when the line gives none
	}
	Warehouse struct{ Name string }
	Move      struct {
		SKU  string
		Qty  int // thousandths, above 0
		From string
		To   string
	}
	// Return takes back Qty of what the order sent, into Warehouse, where it can be sold again.
	Return struct {
		Order     int
		SKU       string
		Qty       int    // thousandths, above 0
		Warehouse string // where it goes: mainWarehouse when the line gives none
	}
	// Pay is money that a customer has paid.
	Pay struct {
		Customer string
		Amount   int // cents, above 0
	}
	Balance   struct{ Customer string }
	Customers struct{}
	// Limit is the most a customer may owe, in cents, from 0; None takes the limit away.
	Limit struct {
		Customer string
		Amount   int
		None     bool
	}
	Stock    struct{}
	NewOrder struct{ Customer string }
	AddLine  struct {
		Order int
		SKU   string
		Qty   int // thousandths, above 0
	}
	RemoveLine struct {
		Order int
		SKU   string
	}
	Place struct{ Order int }
	// Ship sends what the order has reserved in Warehouse, or in all the warehouses when Warehouse is "".
	Ship struct {
		Order     int
		Warehouse string
	}
	Cancel struct{ Order int }
	Show   struct{ Order int }
	// Orders lists all the orders, or only those in State when Only is set.
	Orders struct {
		Only  bool
		State state
	}
)

func (Product) isCommand()    {}
func (Bulk) isCommand()       {}
func (Code) isCommand()       {}
func (Use) isCommand()        {}
func (Receive) isCommand()    {}
func (Stock) isCommand()      {}
func (NewOrder) isCommand()   {}
func (AddLine) isCommand()    {}
func (RemoveLine) isCommand() {}
func (Place) isCommand()      {}
func (Ship) isCommand()       {}
func (Cancel) isCommand()     {}
func (Show) isCommand()       {}
func (Orders) isCommand()     {}
func (Warehouse) isCommand()  {}
func (Move) isCommand()       {}
func (Return) isCommand()     {}
func (Pay) isCommand()        {}
func (Balance) isCommand()    {}
func (Customers) isCommand()  {}
func (Limit) isCommand()      {}

// parse reads a line that is not blank or a comment. It says false for a line that is not one of the forms
// that SPEC.md, CHANGES.md and the rest of their sections give.
func parse(line string) (Command, bool) {
	ws, ok := words(line)
	if !ok || len(ws) == 0 || ws[0].quoted {
		return nil, false
	}
	args := ws[1:]
	switch ws[0].text {
	case "product":
		if len(args) < 3 || len(args) > 5 {
			return nil, false
		}
		sku, okSKU := skuArg(args[0])
		price, okPrice := amountArg(args[2])
		if !okSKU || !okPrice || price == 0 {
			return nil, false
		}
		// [TAX] [kg], each left out when not given; TAX is 0% then.
		rest := args[3:]
		taxPercent := 0
		if len(rest) > 0 && !isWord(rest[0], "kg") {
			t, okTax := percentArg(rest[0], 0)
			if !okTax {
				return nil, false
			}
			taxPercent, rest = t, rest[1:]
		}
		kg := false
		if len(rest) > 0 {
			if !isWord(rest[0], "kg") {
				return nil, false
			}
			kg, rest = true, rest[1:]
		}
		if len(rest) != 0 {
			return nil, false
		}
		return Product{SKU: sku, Name: args[1].text, Price: price, Tax: taxPercent, Kg: kg}, true
	case "bulk":
		if len(args) != 3 {
			return nil, false
		}
		sku, okSKU := skuArg(args[0])
		qty, okQty := qtyArg(args[1])
		price, okPrice := amountArg(args[2])
		if !okSKU || !okQty || !okPrice || price == 0 {
			return nil, false
		}
		return Bulk{SKU: sku, Qty: qty, Price: price}, true
	case "code":
		if len(args) < 2 {
			return nil, false
		}
		code, okCode := skuArg(args[0])
		percent, amount, okDiscount := discountArg(args[1])
		if !okCode || !okDiscount {
			return nil, false
		}
		var skus []string
		for _, a := range args[2:] {
			sku, okSKU := skuArg(a)
			if !okSKU {
				return nil, false
			}
			skus = append(skus, sku)
		}
		return Code{Code: code, Percent: percent, Amount: amount, SKUs: skus}, true
	case "use":
		if len(args) != 2 {
			return nil, false
		}
		n, okN := numberArg(args[0])
		if !okN {
			return nil, false
		}
		if isWord(args[1], "none") {
			return Use{Order: n, Code: "", None: true}, true
		}
		code, okCode := skuArg(args[1])
		if !okCode {
			return nil, false
		}
		return Use{Order: n, Code: code, None: false}, true
	case "receive":
		if len(args) != 2 && len(args) != 3 {
			return nil, false
		}
		sku, okSKU := skuArg(args[0])
		qty, okQty := qtyArg(args[1])
		where, okWhere := mainWarehouse, true
		if len(args) == 3 {
			where, okWhere = skuArg(args[2])
		}
		if !okSKU || !okQty || !okWhere {
			return nil, false
		}
		return Receive{SKU: sku, Qty: qty, Warehouse: where}, true
	case "warehouse":
		if len(args) != 1 {
			return nil, false
		}
		name, okName := skuArg(args[0])
		if !okName {
			return nil, false
		}
		return Warehouse{Name: name}, true
	case "move":
		if len(args) != 4 {
			return nil, false
		}
		sku, okSKU := skuArg(args[0])
		qty, okQty := qtyArg(args[1])
		from, okFrom := skuArg(args[2])
		to, okTo := skuArg(args[3])
		if !okSKU || !okQty || !okFrom || !okTo {
			return nil, false
		}
		return Move{SKU: sku, Qty: qty, From: from, To: to}, true
	case "stock":
		if len(args) != 0 {
			return nil, false
		}
		return Stock{}, true
	case "order":
		if len(args) != 1 {
			return nil, false
		}
		return NewOrder{Customer: args[0].text}, true
	case "add":
		if len(args) != 3 {
			return nil, false
		}
		n, okN := numberArg(args[0])
		sku, okSKU := skuArg(args[1])
		qty, okQty := qtyArg(args[2])
		if !okN || !okSKU || !okQty {
			return nil, false
		}
		return AddLine{Order: n, SKU: sku, Qty: qty}, true
	case "remove":
		if len(args) != 2 {
			return nil, false
		}
		n, okN := numberArg(args[0])
		sku, okSKU := skuArg(args[1])
		if !okN || !okSKU {
			return nil, false
		}
		return RemoveLine{Order: n, SKU: sku}, true
	case "ship":
		if len(args) != 1 && len(args) != 2 {
			return nil, false
		}
		n, okN := numberArg(args[0])
		where, okWhere := "", true
		if len(args) == 2 {
			where, okWhere = skuArg(args[1])
		}
		if !okN || !okWhere {
			return nil, false
		}
		return Ship{Order: n, Warehouse: where}, true
	case "place", "cancel", "show":
		if len(args) != 1 {
			return nil, false
		}
		n, ok := numberArg(args[0])
		if !ok {
			return nil, false
		}
		switch ws[0].text {
		case "place":
			return Place{Order: n}, true
		case "cancel":
			return Cancel{Order: n}, true
		default:
			return Show{Order: n}, true
		}
	case "return":
		if len(args) != 3 && len(args) != 4 {
			return nil, false
		}
		n, okN := numberArg(args[0])
		sku, okSKU := skuArg(args[1])
		qty, okQty := qtyArg(args[2])
		where, okWhere := mainWarehouse, true
		if len(args) == 4 {
			where, okWhere = skuArg(args[3])
		}
		if !okN || !okSKU || !okQty || !okWhere {
			return nil, false
		}
		return Return{Order: n, SKU: sku, Qty: qty, Warehouse: where}, true
	case "pay":
		if len(args) != 2 {
			return nil, false
		}
		amount, okAmount := amountArg(args[1])
		if !okAmount || amount == 0 {
			return nil, false
		}
		return Pay{Customer: args[0].text, Amount: amount}, true
	case "balance":
		if len(args) != 1 {
			return nil, false
		}
		return Balance{Customer: args[0].text}, true
	case "customers":
		if len(args) != 0 {
			return nil, false
		}
		return Customers{}, true
	case "limit":
		if len(args) != 2 {
			return nil, false
		}
		if isWord(args[1], "none") {
			return Limit{Customer: args[0].text, Amount: 0, None: true}, true
		}
		amount, okAmount := amountArg(args[1])
		if !okAmount {
			return nil, false
		}
		return Limit{Customer: args[0].text, Amount: amount, None: false}, true
	case "orders":
		switch len(args) {
		case 0:
			return Orders{Only: false, State: draft}, true
		case 1:
			st, ok := stateArg(args[0])
			if !ok {
				return nil, false
			}
			return Orders{Only: true, State: st}, true
		}
	}
	return nil, false
}

// word is a word of a line: its text, and whether it was between quotes.
type word struct {
	text   string
	quoted bool
}

// words splits a line at its spaces. A word that starts with a quote is the text between two quotes, and it is
// the whole word; a quote anywhere else makes the line not a command (ok is false).
func words(line string) (ws []word, ok bool) {
	for i := 0; i < len(line); {
		switch {
		case line[i] == ' ':
			i++
		case line[i] == '"':
			end := strings.IndexByte(line[i+1:], '"')
			if end <= 0 { // unterminated, or empty
				return nil, false
			}
			i += end + 2
			if i < len(line) && line[i] != ' ' {
				return nil, false
			}
			ws = append(ws, word{text: line[i-end-1 : i-1], quoted: true})
		default:
			j := i
			for j < len(line) && line[j] != ' ' {
				if line[j] == '"' {
					return nil, false
				}
				j++
			}
			ws = append(ws, word{text: line[i:j], quoted: false})
			i = j
		}
	}
	return ws, true
}

// isWord says whether w is the unquoted word s.
func isWord(w word, s string) bool { return !w.quoted && w.text == s }

// skuArg is a capital letter, then capital letters, digits and '-'. Not quoted. (SKU, and CODE, which is written so.)
func skuArg(w word) (string, bool) {
	if w.quoted || w.text == "" {
		return "", false
	}
	for i := 0; i < len(w.text); i++ {
		c := w.text[i]
		upper := 'A' <= c && c <= 'Z'
		if i == 0 && !upper {
			return "", false
		}
		if !upper && !isDigit(c) && c != '-' {
			return "", false
		}
	}
	return w.text, true
}

// numberArg is a whole number of one to six digits that does not start with 0 (ORDER). Not quoted.
func numberArg(w word) (int, bool) {
	if w.quoted || len(w.text) == 0 || len(w.text) > 6 || w.text[0] == '0' || !onlyDigits(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(w.text)
	return n, err == nil
}

// qtyArg is a QTY: a whole number of one to six digits that does not start with 0 unless it is just a 0, and then, if
// it has them, a point and one to three decimals; above 0. It gives thousandths. Not quoted.
func qtyArg(w word) (int, bool) {
	if w.quoted {
		return 0, false
	}
	whole, frac := w.text, ""
	if point := strings.IndexByte(w.text, '.'); point >= 0 {
		whole, frac = w.text[:point], w.text[point+1:]
		if len(frac) < 1 || len(frac) > 3 || !onlyDigits(frac) {
			return 0, false
		}
	}
	if len(whole) == 0 || len(whole) > 6 || !onlyDigits(whole) || (whole[0] == '0' && whole != "0") {
		return 0, false
	}
	n, err := strconv.Atoi(whole)
	if err != nil {
		return 0, false
	}
	decimals, err := strconv.Atoi(frac + strings.Repeat("0", 3-len(frac)))
	if err != nil {
		return 0, false
	}
	qty := n*1000 + decimals
	return qty, qty > 0
}

// amountArg is money: one to seven digits before the point, which do not start with 0 unless they are just a 0,
// then a point and two digits. It gives cents. Not quoted.
func amountArg(w word) (int, bool) {
	if w.quoted {
		return 0, false
	}
	point := strings.IndexByte(w.text, '.')
	if point < 0 {
		return 0, false
	}
	whole, frac := w.text[:point], w.text[point+1:]
	if len(whole) == 0 || len(whole) > 7 || !onlyDigits(whole) || (whole[0] == '0' && whole != "0") {
		return 0, false
	}
	if len(frac) != 2 || !onlyDigits(frac) {
		return 0, false
	}
	pounds, err := strconv.Atoi(whole)
	if err != nil {
		return 0, false
	}
	cents, err := strconv.Atoi(frac)
	if err != nil {
		return 0, false
	}
	return pounds*100 + cents, true
}

// percentArg is a percent: a whole number from least to 100, with no 0 at the start but for 0%, and a % after it.
// It gives the number. Not quoted.
func percentArg(w word, least int) (int, bool) {
	if w.quoted || len(w.text) < 2 || w.text[len(w.text)-1] != '%' {
		return 0, false
	}
	digits := w.text[:len(w.text)-1]
	if len(digits) > 3 || !onlyDigits(digits) || (digits[0] == '0' && digits != "0") {
		return 0, false
	}
	n, err := strconv.Atoi(digits)
	if err != nil || n < least || n > 100 {
		return 0, false
	}
	return n, true
}

// discountArg is a DISCOUNT: a percent from 1% to 100%, or else an AMOUNT above 0.00. It gives the percent (and 0
// as the amount), or else 0 as the percent and the amount in cents. Not quoted.
func discountArg(w word) (percent, amount int, ok bool) {
	if !w.quoted && strings.HasSuffix(w.text, "%") {
		p, okPercent := percentArg(w, 1)
		return p, 0, okPercent
	}
	a, okAmount := amountArg(w)
	if !okAmount || a == 0 {
		return 0, 0, false
	}
	return 0, a, true
}

// stateArg is one of the words that name a state, for orders. Not quoted.
func stateArg(w word) (state, bool) {
	if w.quoted {
		return 0, false
	}
	for _, st := range allStates() {
		if st.String() == w.text {
			return st, true
		}
	}
	return 0, false
}

func onlyDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }
