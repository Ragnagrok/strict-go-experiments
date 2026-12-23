package shop

import "strings"

// command is a line of the input, already read. To have a new one: its type here, its form in readCommand, and its do.
type command interface {
	// do changes the shop and says what to write. With an error, the shop is as it was.
	do(*Shop) (string, error)
}

type (
	setProduct struct {
		sku, name string
		price     Money
		tax       Percent
		byKilo    bool
	}
	setBulk struct {
		sku   string
		from  Qty
		price Money
	}
	setCode      struct{ code code }
	addWarehouse struct{ name string }
	receive      struct {
		sku       string
		qty       Qty
		warehouse string
	}
	move struct {
		sku      string
		qty      Qty
		from, to string
	}
	listStock struct{}

	newOrder struct{ customer string }
	addLine  struct {
		order int
		sku   string
		qty   Qty
	}
	removeLine struct {
		order int
		sku   string
	}
	useCode struct {
		order int
		code  string // empty for none
	}
	placeOrder struct{ order int }
	shipOrder  struct {
		order     int
		warehouse string // empty for all
	}
	cancelOrder struct{ order int }
	returnGoods struct {
		order     int
		sku       string
		qty       Qty
		warehouse string
	}
	showOrder  struct{ order int }
	listOrders struct{ state state } // empty for all

	pay struct {
		customer string
		amount   Money
	}
	setLimit struct {
		customer string
		limit    *Money // nil for none
	}
	balance       struct{ customer string }
	listCustomers struct{}
)

// readCommand says false for a line that is not of the form of a command.
func readCommand(line string) (command, bool) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	a := &args{words: words[1:], bad: false}
	c := a.command(words[0].text)
	return c, c != nil && !a.bad && len(a.words) == 0
}

// command takes the arguments in the order in which they are written, which is that of the calls.
func (a *args) command(verb string) command {
	switch verb {
	case "product":
		c := setProduct{sku: take(a, readSymbol), name: a.name(), price: take(a, readPositiveAmount), tax: 0, byKilo: false}
		if a.more() && !a.nextIs("kg") {
			c.tax = take(a, readTax)
		}
		c.byKilo = a.skip("kg")
		return c
	case "bulk":
		return setBulk{sku: take(a, readSymbol), from: take(a, readQty), price: take(a, readPositiveAmount)}
	case "code":
		c := code{name: take(a, readSymbol), percent: 0, amount: 0, skus: nil}
		if a.more() && strings.HasSuffix(a.words[0].text, "%") {
			c.percent = take(a, readTax)
			a.bad = a.bad || c.percent == 0
		} else {
			c.amount = take(a, readPositiveAmount)
		}
		for a.more() {
			c.skus = append(c.skus, take(a, readSymbol))
		}
		return setCode{code: c}
	case "warehouse":
		return addWarehouse{name: take(a, readSymbol)}
	case "receive":
		return receive{sku: take(a, readSymbol), qty: take(a, readQty), warehouse: a.warehouseOr(mainWarehouse)}
	case "move":
		return move{sku: take(a, readSymbol), qty: take(a, readQty), from: take(a, readSymbol), to: take(a, readSymbol)}
	case "stock":
		return listStock{}
	case "order":
		return newOrder{customer: a.name()}
	case "add":
		return addLine{order: take(a, readNumber), sku: take(a, readSymbol), qty: take(a, readQty)}
	case "remove":
		return removeLine{order: take(a, readNumber), sku: take(a, readSymbol)}
	case "use":
		c := useCode{order: take(a, readNumber), code: ""}
		if !a.skip("none") {
			c.code = take(a, readSymbol)
		}
		return c
	case "place":
		return placeOrder{order: take(a, readNumber)}
	case "ship":
		return shipOrder{order: take(a, readNumber), warehouse: a.warehouseOr("")}
	case "cancel":
		return cancelOrder{order: take(a, readNumber)}
	case "return":
		return returnGoods{order: take(a, readNumber), sku: take(a, readSymbol), qty: take(a, readQty),
			warehouse: a.warehouseOr(mainWarehouse)}
	case "show":
		return showOrder{order: take(a, readNumber)}
	case "orders":
		c := listOrders{state: ""}
		if a.more() {
			c.state = take(a, readState)
		}
		return c
	case "pay":
		return pay{customer: a.name(), amount: take(a, readPositiveAmount)}
	case "limit":
		c := setLimit{customer: a.name(), limit: nil}
		if !a.skip("none") {
			limit := take(a, readAmount)
			c.limit = &limit
		}
		return c
	case "balance":
		return balance{customer: a.name()}
	case "customers":
		return listCustomers{}
	}
	return nil
}

// args are the words not taken yet. It is bad once one that was asked for is missing or is not of its form.
type args struct {
	words []word
	bad   bool
}

func (a *args) more() bool { return !a.bad && len(a.words) > 0 }

func (a *args) nextIs(text string) bool {
	return a.more() && a.words[0] == word{text: text, quoted: false}
}

// skip takes the next word if it is this one.
func (a *args) skip(text string) bool {
	is := a.nextIs(text)
	if is {
		a.words = a.words[1:]
	}
	return is
}

func (a *args) next() word {
	if !a.more() {
		a.bad = true
		return word{text: "", quoted: false}
	}
	w := a.words[0]
	a.words = a.words[1:]
	return w
}

// name takes a NAME or a CUSTOMER, the only ones that may have quotes.
func (a *args) name() string { return a.next().text }

func (a *args) warehouseOr(absent string) string {
	if !a.more() {
		return absent
	}
	return take(a, readSymbol)
}

func take[T any](a *args, read func(string) (T, bool)) T {
	w := a.next()
	v, ok := read(w.text)
	if !ok || w.quoted {
		a.bad = true
	}
	return v
}

type word struct {
	text   string // without the quotes
	quoted bool
}

// split says false if a quote is not where it can be.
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
