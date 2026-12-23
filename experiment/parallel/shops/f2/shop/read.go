package shop

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var errReadCommand = errors.New("bad command")

// readWord is a word of a line, without its quotes. It has at least one character.
type readWord struct {
	text   string
	quoted bool
}

// readLine is the command of a line, which may end in "\n"; nil if the line is nothing or a comment. Error: "bad command".
func readLine(line string) (Command, error) {
	line = strings.TrimLeft(strings.TrimSuffix(line, "\n"), " ")
	if line == "" || line[0] == '#' {
		return nil, nil
	}
	words, ok := readWords(line)
	if !ok {
		return nil, errReadCommand
	}
	command, ok := readCommand(words)
	if !ok {
		return nil, errReadCommand
	}
	return command, nil
}

// readWords says false if there is a quote where it cannot be.
func readWords(line string) ([]readWord, bool) {
	var words []readWord
	for rest := strings.TrimLeft(line, " "); rest != ""; rest = strings.TrimLeft(rest, " ") {
		if rest[0] != '"' {
			text, after, _ := strings.Cut(rest, " ")
			if strings.Contains(text, `"`) {
				return nil, false
			}
			words, rest = append(words, readWord{text: text, quoted: false}), after
			continue
		}
		text, after, closed := strings.Cut(rest[1:], `"`)
		if !closed || text == "" || after != "" && after[0] != ' ' {
			return nil, false
		}
		words, rest = append(words, readWord{text: text, quoted: true}), after
	}
	return words, true
}

// readCommand is the command of those words, of which there is at least one. If it says false, the command is nothing.
func readCommand(words []readWord) (Command, bool) {
	name, args := words[0], words[1:]
	if name.quoted {
		return nil, false
	}
	switch n := len(args); name.text {
	case "product":
		return readProduct(args)
	case "bulk":
		if n == 3 {
			sku, ok1 := readSKU(args[0])
			from, ok2 := readQty(args[1])
			price, ok3 := readPrice(args[2])
			return SetBulk{SKU: sku, From: from, Price: price}, ok1 && ok2 && ok3
		}
	case "code":
		return readCode(args)
	case "warehouse":
		if n == 1 {
			w, ok := readSKU(args[0])
			return NewWarehouse{Name: w}, ok
		}
	case "receive":
		if args = readWithMain(args, 2); len(args) == 3 {
			sku, ok1 := readSKU(args[0])
			q, ok2 := readQty(args[1])
			w, ok3 := readSKU(args[2])
			return Receive{SKU: sku, Qty: q, Warehouse: w}, ok1 && ok2 && ok3
		}
	case "move":
		if n == 4 {
			sku, ok1 := readSKU(args[0])
			q, ok2 := readQty(args[1])
			from, ok3 := readSKU(args[2])
			to, ok4 := readSKU(args[3])
			return Move{SKU: sku, Qty: q, From: from, To: to}, ok1 && ok2 && ok3 && ok4
		}
	case "stock":
		return ListStock{}, n == 0
	case "pay":
		if n == 2 {
			amount, ok := readPrice(args[1])
			return Pay{Customer: args[0].text, Amount: amount}, ok
		}
	case "balance":
		if n == 1 {
			return Balance{Customer: args[0].text}, true
		}
	case "customers":
		return ListCustomers{}, n == 0
	case "limit":
		if n == 2 {
			if args[1].is("none") {
				return SetLimit{Customer: args[0].text, Limited: false, Limit: 0}, true
			}
			limit, ok := readAmount(args[1])
			return SetLimit{Customer: args[0].text, Limited: true, Limit: limit}, ok
		}
	case "order":
		if n == 1 {
			return NewOrder{Customer: args[0].text}, true
		}
	case "add":
		if n == 3 {
			order, ok1 := readOrder(args[0])
			sku, ok2 := readSKU(args[1])
			q, ok3 := readQty(args[2])
			return Add{Order: order, SKU: sku, Qty: q}, ok1 && ok2 && ok3
		}
	case "remove":
		if n == 2 {
			order, ok1 := readOrder(args[0])
			sku, ok2 := readSKU(args[1])
			return Remove{Order: order, SKU: sku}, ok1 && ok2
		}
	case "use":
		if n == 2 {
			order, ok1 := readOrder(args[0])
			if args[1].is("none") {
				return Use{Order: order, Code: ""}, ok1
			}
			code, ok2 := readSKU(args[1])
			return Use{Order: order, Code: code}, ok1 && ok2
		}
	case "show":
		if n == 1 {
			order, ok := readOrder(args[0])
			return Show{Order: order}, ok
		}
	case "orders":
		switch n {
		case 0:
			return ListOrders{State: ""}, true
		case 1:
			state, ok := readState(args[0])
			return ListOrders{State: state}, ok
		}
	case "place":
		if n == 1 {
			order, ok := readOrder(args[0])
			return PlaceOrder{Order: order}, ok
		}
	case "ship":
		switch n {
		case 1:
			order, ok := readOrder(args[0])
			return Ship{Order: order, Warehouse: ""}, ok
		case 2:
			order, ok1 := readOrder(args[0])
			w, ok2 := readSKU(args[1])
			return Ship{Order: order, Warehouse: w}, ok1 && ok2
		}
	case "cancel":
		if n == 1 {
			order, ok := readOrder(args[0])
			return Cancel{Order: order}, ok
		}
	case "return":
		if args = readWithMain(args, 3); len(args) == 4 {
			order, ok1 := readOrder(args[0])
			sku, ok2 := readSKU(args[1])
			q, ok3 := readQty(args[2])
			w, ok4 := readSKU(args[3])
			return Return{Order: order, SKU: sku, Qty: q, Warehouse: w}, ok1 && ok2 && ok3 && ok4
		}
	}
	return nil, false
}

// readProduct reads SKU NAME PRICE [TAX] [kg].
func readProduct(args []readWord) (Command, bool) {
	if len(args) < 3 {
		return nil, false
	}
	sku, ok1 := readSKU(args[0])
	price, ok2 := readPrice(args[2])
	rest := args[3:]
	kilo := len(rest) > 0 && rest[len(rest)-1].is("kg")
	if kilo {
		rest = rest[:len(rest)-1]
	}
	tax, ok3 := 0, true
	if len(rest) > 0 {
		tax, ok3 = readPercent(rest[0])
	}
	return SetProduct{SKU: sku, Name: args[1].text, Price: price, Tax: tax, Kilo: kilo}, ok1 && ok2 && ok3 && len(rest) <= 1
}

// readCode reads CODE DISCOUNT SKU...
func readCode(args []readWord) (Command, bool) {
	if len(args) < 2 {
		return nil, false
	}
	name, ok := readSKU(args[0])
	if !ok {
		return nil, false
	}
	percent, isPercent := readPercent(args[1])
	amount, isAmount := readPrice(args[1])
	if !isAmount && (!isPercent || percent == 0) {
		return nil, false
	}
	var skus []string
	for _, arg := range args[2:] {
		sku, ok := readSKU(arg)
		if !ok {
			return nil, false
		}
		skus = append(skus, sku)
	}
	return SetCode{Code: Code{Name: name, Percent: percent, Amount: amount, SKUs: skus}}, true
}

// readWithMain adds mainWarehouse to the words if there are only n, those that there are when the warehouse is left out.
func readWithMain(args []readWord, n int) []readWord {
	if len(args) != n {
		return args
	}
	return slices.Concat(args, []readWord{{text: mainWarehouse, quoted: false}})
}

// is says if it is that word, without quotes.
func (w readWord) is(text string) bool { return !w.quoted && w.text == text }

// matches says if it has that form, without quotes.
func (w readWord) matches(form *regexp.Regexp) bool { return !w.quoted && form.MatchString(w.text) }

var (
	readSKUForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	readOrderForm   = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	readQtyForm     = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	readAmountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	readPercentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// readSKU reads a SKU, or the name of a warehouse or of a code, which are written the same.
func readSKU(w readWord) (string, bool) {
	if !w.matches(readSKUForm) {
		return "", false
	}
	return w.text, true
}

func readOrder(w readWord) (int, bool) {
	if !w.matches(readOrderForm) {
		return 0, false
	}
	n, err := strconv.Atoi(w.text)
	return n, err == nil
}

// readQty reads a QTY, which is above 0.
func readQty(w readWord) (Qty, bool) {
	if !w.matches(readQtyForm) {
		return 0, false
	}
	whole, decimals, _ := strings.Cut(w.text, ".")
	n, err := strconv.ParseInt(whole+(decimals + "000")[:3], 10, 64)
	return Qty(n), err == nil && n > 0
}

// readAmount reads an AMOUNT, which may be 0.00.
func readAmount(w readWord) (Money, bool) {
	if !w.matches(readAmountForm) {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.Replace(w.text, ".", "", 1), 10, 64)
	return Money(n), err == nil
}

// readPrice reads an AMOUNT above 0.00.
func readPrice(w readWord) (Money, bool) {
	m, ok := readAmount(w)
	return m, ok && m > 0
}

// readPercent reads from 0% to 100%.
func readPercent(w readWord) (int, bool) {
	if !w.matches(readPercentForm) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSuffix(w.text, "%"))
	return n, err == nil
}

func readState(w readWord) (State, bool) {
	state := State(w.text)
	return state, !w.quoted && slices.Contains([]State{Draft, Waiting, Placed, Sending, Shipped, Cancelled}, state)
}
