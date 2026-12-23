package shop

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// ErrBadCommand is the error of a line that is not a command of the page.
var ErrBadCommand = errors.New("bad command")

// Command is a line of the input, read. Its types are the commands of the page.
type Command interface{ isCommand() }

type (
	// Product defines a product, or gives another name, price and tax to it. Tax is a percent.
	Product struct {
		SKU, Name string
		Price     Money
		Tax       int
		Kilo      bool // sold by the kilo, with QTYs that may have decimals; else by the unit
	}
	// Warehouse makes a warehouse.
	Warehouse struct{ Name string }
	// Receive adds to what there is of a product in a warehouse; MAIN when none is named.
	Receive struct {
		SKU       string
		Qty       Qty
		Warehouse string
	}
	// Move takes what is free of a product in one warehouse to another.
	Move struct {
		SKU      string
		Qty      Qty
		From, To string
	}
	// Bulk gives a product a price for an order with Qty of it or more.
	Bulk struct {
		SKU   string
		Qty   Qty
		Price Money
	}
	// Code defines a discount code: a percent (Pct, when more than 0) or an amount, for the SKUs, or for
	// every product when there are none.
	Code struct {
		Name   string
		Pct    int
		Amount Money
		SKUs   []string
	}
	// Use gives an order the discount of a code; Code is "" for none.
	Use struct {
		Order int
		Code  string
	}
	// Stock lists the products.
	Stock struct{}
	// NewOrder starts an order for a customer.
	NewOrder struct{ Customer string }
	// Orders lists the orders; State is "" for all of them.
	Orders struct{ State string }
	// Add puts more of a product in a draft order.
	Add struct {
		Order int
		SKU   string
		Qty   Qty
	}
	// Remove takes a product out of a draft order.
	Remove struct {
		Order int
		SKU   string
	}
	// Place, Cancel and Show each take an order and nothing else.
	Place  struct{ Order int }
	Cancel struct{ Order int }
	Show   struct{ Order int }
	// Ship sends what an order has reserved in a warehouse, or in all of them when Warehouse is "".
	Ship struct {
		Order     int
		Warehouse string
	}
	// Return brings back qty of a product that was sent, into a warehouse; MAIN when none is named.
	Return struct {
		Order     int
		SKU       string
		Qty       Qty
		Warehouse string
	}
	// Pay is an amount that a customer paid.
	Pay struct {
		Customer string
		Amount   Money
	}
	// Balance says what a customer owes.
	Balance struct{ Customer string }
	// Customers says what each customer owes.
	Customers struct{}
	// Limit is the most that a customer may owe; None takes the limit away.
	Limit struct {
		Customer string
		Amount   Money
		None     bool
	}
)

func (Return) isCommand()    {}
func (Pay) isCommand()       {}
func (Balance) isCommand()   {}
func (Customers) isCommand() {}
func (Limit) isCommand()     {}

func (Product) isCommand()   {}
func (Warehouse) isCommand() {}
func (Receive) isCommand()   {}
func (Move) isCommand()      {}
func (Bulk) isCommand()      {}
func (Code) isCommand()      {}
func (Use) isCommand()       {}
func (Stock) isCommand()     {}
func (NewOrder) isCommand()  {}
func (Orders) isCommand()    {}
func (Add) isCommand()       {}
func (Remove) isCommand()    {}
func (Place) isCommand()     {}
func (Ship) isCommand()      {}
func (Cancel) isCommand()    {}
func (Show) isCommand()      {}

var (
	skuForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm  = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,2})%$`)
)

// Parse reads a line of the input. A line that is nothing gives a nil Command and no error;
// a line that is not a command of the page gives ErrBadCommand.
func Parse(line string) (Command, error) {
	if t := strings.TrimLeft(line, " "); t == "" || t[0] == '#' {
		return nil, nil
	}
	words, ok := split(line)
	if !ok || words[0].quoted {
		return nil, ErrBadCommand
	}
	cmd, ok := build(words[0].text, words[1:])
	if !ok {
		return nil, ErrBadCommand
	}
	return cmd, nil
}

// word is a word of a line. A quoted word is a NAME or a CUSTOMER between quotes; its text has no quotes.
type word struct {
	text   string
	quoted bool
}

// split cuts a line into its words. It says false when a quote is not around a whole word, or is not closed.
func split(line string) ([]word, bool) {
	var words []word
	for i := 0; i < len(line); {
		switch {
		case line[i] == ' ':
			i++
		case line[i] == '"':
			end := strings.IndexByte(line[i+1:], '"')
			if end < 0 {
				return nil, false
			}
			text := line[i+1 : i+1+end]
			i += end + 2
			if text == "" || (i < len(line) && line[i] != ' ') {
				return nil, false
			}
			words = append(words, word{text, true})
		default:
			end := i
			for end < len(line) && line[end] != ' ' {
				if line[end] == '"' {
					return nil, false
				}
				end++
			}
			words = append(words, word{line[i:end], false})
			i = end
		}
	}
	return words, true
}

// build reads the words after the command name. It says false when they are not the arguments of that command.
func build(name string, args []word) (Command, bool) {
	switch name {
	case "stock":
		return Stock{}, len(args) == 0
	case "orders":
		switch {
		case len(args) == 0:
			return Orders{}, true
		case len(args) == 1 && !args[0].quoted && isState(args[0].text):
			return Orders{State: args[0].text}, true
		}
	case "warehouse":
		if len(args) == 1 {
			w, ok := skuOf(args[0])
			return Warehouse{Name: w}, ok
		}
	case "product":
		kilo := len(args) > 0 && !args[len(args)-1].quoted && args[len(args)-1].text == "kg"
		if kilo {
			args = args[:len(args)-1]
		}
		if len(args) == 3 || len(args) == 4 {
			sku, ok1 := skuOf(args[0])
			price, ok2 := amountOf(args[2])
			tax, ok3 := 0, true
			if len(args) == 4 {
				tax, ok3 = percentWord(args[3], 0, 100)
			}
			return Product{SKU: sku, Name: args[1].text, Price: price, Tax: tax, Kilo: kilo}, ok1 && ok2 && ok3 && price > 0
		}
	case "receive":
		if len(args) == 2 || len(args) == 3 {
			sku, ok1 := skuOf(args[0])
			qty, ok2 := qtyOf(args[1])
			w, ok3 := MainWarehouse, true
			if len(args) == 3 {
				w, ok3 = skuOf(args[2])
			}
			return Receive{SKU: sku, Qty: qty, Warehouse: w}, ok1 && ok2 && ok3
		}
	case "move":
		if len(args) == 4 {
			sku, ok1 := skuOf(args[0])
			qty, ok2 := qtyOf(args[1])
			from, ok3 := skuOf(args[2])
			to, ok4 := skuOf(args[3])
			return Move{SKU: sku, Qty: qty, From: from, To: to}, ok1 && ok2 && ok3 && ok4
		}
	case "bulk":
		if len(args) == 3 {
			sku, ok1 := skuOf(args[0])
			qty, ok2 := qtyOf(args[1])
			price, ok3 := amountOf(args[2])
			return Bulk{SKU: sku, Qty: qty, Price: price}, ok1 && ok2 && ok3 && price > 0
		}
	case "code":
		if len(args) >= 2 {
			name, ok1 := skuOf(args[0])
			pct, amount, ok2 := discountWord(args[1])
			var skus []string
			ok3 := true
			for _, w := range args[2:] {
				sku, ok := skuOf(w)
				skus = append(skus, sku)
				ok3 = ok3 && ok
			}
			return Code{Name: name, Pct: pct, Amount: amount, SKUs: skus}, ok1 && ok2 && ok3
		}
	case "use":
		if len(args) == 2 {
			n, ok1 := numberOf(args[0])
			if !args[1].quoted && args[1].text == "none" {
				return Use{Order: n}, ok1
			}
			code, ok2 := skuOf(args[1])
			return Use{Order: n, Code: code}, ok1 && ok2
		}
	case "order":
		if len(args) == 1 {
			return NewOrder{Customer: args[0].text}, true
		}
	case "add":
		if len(args) == 3 {
			n, ok1 := numberOf(args[0])
			sku, ok2 := skuOf(args[1])
			qty, ok3 := qtyOf(args[2])
			return Add{Order: n, SKU: sku, Qty: qty}, ok1 && ok2 && ok3
		}
	case "remove":
		if len(args) == 2 {
			n, ok1 := numberOf(args[0])
			sku, ok2 := skuOf(args[1])
			return Remove{Order: n, SKU: sku}, ok1 && ok2
		}
	case "ship":
		if len(args) == 1 || len(args) == 2 {
			n, ok1 := numberOf(args[0])
			w, ok2 := "", true
			if len(args) == 2 {
				w, ok2 = skuOf(args[1])
			}
			return Ship{Order: n, Warehouse: w}, ok1 && ok2
		}
	case "return":
		if len(args) == 3 || len(args) == 4 {
			n, ok1 := numberOf(args[0])
			sku, ok2 := skuOf(args[1])
			qty, ok3 := qtyOf(args[2])
			w, ok4 := MainWarehouse, true
			if len(args) == 4 {
				w, ok4 = skuOf(args[3])
			}
			return Return{Order: n, SKU: sku, Qty: qty, Warehouse: w}, ok1 && ok2 && ok3 && ok4
		}
	case "pay":
		if len(args) == 2 {
			amount, ok := amountOf(args[1])
			return Pay{Customer: args[0].text, Amount: amount}, ok && amount > 0
		}
	case "balance":
		if len(args) == 1 {
			return Balance{Customer: args[0].text}, true
		}
	case "customers":
		return Customers{}, len(args) == 0
	case "limit":
		if len(args) == 2 {
			if !args[1].quoted && args[1].text == "none" {
				return Limit{Customer: args[0].text, None: true}, true
			}
			amount, ok := amountOf(args[1])
			return Limit{Customer: args[0].text, Amount: amount}, ok
		}
	case "place", "cancel", "show":
		if len(args) == 1 {
			n, ok := numberOf(args[0])
			return orderCommand(name, n), ok
		}
	}
	return nil, false
}

func orderCommand(name string, n int) Command {
	switch name {
	case "place":
		return Place{n}
	case "cancel":
		return Cancel{n}
	}
	return Show{n}
}

func skuOf(w word) (string, bool) { return w.text, !w.quoted && skuForm.MatchString(w.text) }

func numberOf(w word) (int, bool) {
	if w.quoted || !numberForm.MatchString(w.text) {
		return 0, false
	}
	n, _ := strconv.Atoi(w.text)
	return n, true
}

// qtyOf reads a QTY: a whole number or one with up to three decimals, above 0.
func qtyOf(w word) (Qty, bool) {
	if w.quoted {
		return 0, false
	}
	return ParseQty(w.text)
}

func amountOf(w word) (Money, bool) {
	if w.quoted {
		return 0, false
	}
	return ParseAmount(w.text)
}

// percentWord reads a PERCENT of the page, a whole number with a % sign, and says false when it is not from lo to hi.
func percentWord(w word, lo, hi int) (int, bool) {
	if w.quoted || !percentForm.MatchString(w.text) {
		return 0, false
	}
	n, _ := strconv.Atoi(strings.TrimSuffix(w.text, "%"))
	return n, lo <= n && n <= hi
}

// discountWord reads the DISCOUNT of a code: a percent from 1% to 100%, or an AMOUNT above 0.00.
func discountWord(w word) (int, Money, bool) {
	if strings.HasSuffix(w.text, "%") {
		pct, ok := percentWord(w, 1, 100)
		return pct, 0, ok
	}
	amount, ok := amountOf(w)
	return 0, amount, ok && amount > 0
}
