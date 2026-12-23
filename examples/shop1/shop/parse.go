package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// Command is what a line asks for.
type Command interface{ isCommand() }

type (
	Nothing    struct{}
	SetProduct struct {
		Sku, Name string
		Price     Money
	}
	Receive struct {
		Sku string
		Qty int
	}
	Stock    struct{}
	NewOrder struct{ Customer string }
	AddLine  struct {
		Order int
		Sku   string
		Qty   int
	}
	RemoveLine struct {
		Order int
		Sku   string
	}
	Place  struct{ Order int }
	Ship   struct{ Order int }
	Cancel struct{ Order int }
	Show   struct{ Order int }
	// Orders lists those in a state, or all of them.
	Orders struct {
		All   bool
		State State
	}
)

func (Nothing) isCommand()    {}
func (SetProduct) isCommand() {}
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

var (
	skuForm    = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	amountForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	tokenForm  = regexp.MustCompile(`^ *("[^"]+"|[^ "]+)( |$)`)
)

type word struct {
	text   string
	quoted bool
}

func words(line string) ([]word, bool) {
	var ws []word
	for strings.Trim(line, " ") != "" {
		m := tokenForm.FindStringSubmatch(line)
		if m == nil {
			return nil, false
		}
		text := strings.Trim(m[1], `"`)
		ws = append(ws, word{text: text, quoted: text != m[1]})
		line = line[len(m[0]):]
	}
	return ws, true
}

// Parse reads a line, or says false if it is of no form there is.
func Parse(line string) (Command, bool) {
	if t := strings.TrimLeft(line, " "); t == "" || t[0] == '#' {
		return Nothing{}, true
	}
	ws, ok := words(line)
	if !ok || ws[0].quoted {
		return nil, false
	}
	args := ws[1:]
	switch ws[0].text {
	case "product":
		if len(args) != 3 {
			return nil, false
		}
		sku, okSku := parseSku(args[0])
		price, okPrice := parseMoney(args[2])
		return SetProduct{Sku: sku, Name: args[1].text, Price: price}, okSku && okPrice && price > 0
	case "receive":
		if len(args) != 2 {
			return nil, false
		}
		sku, okSku := parseSku(args[0])
		qty, okQty := parseNumber(args[1])
		return Receive{Sku: sku, Qty: qty}, okSku && okQty
	case "stock":
		return Stock{}, len(args) == 0
	case "order":
		if len(args) != 1 {
			return nil, false
		}
		return NewOrder{Customer: args[0].text}, true
	case "add":
		if len(args) != 3 {
			return nil, false
		}
		id, okID := parseNumber(args[0])
		sku, okSku := parseSku(args[1])
		qty, okQty := parseNumber(args[2])
		return AddLine{Order: id, Sku: sku, Qty: qty}, okID && okSku && okQty
	case "remove":
		if len(args) != 2 {
			return nil, false
		}
		id, okID := parseNumber(args[0])
		sku, okSku := parseSku(args[1])
		return RemoveLine{Order: id, Sku: sku}, okID && okSku
	case "place", "ship", "cancel", "show":
		if len(args) != 1 {
			return nil, false
		}
		id, okID := parseNumber(args[0])
		return onOrder(ws[0].text, id), okID
	case "orders":
		if len(args) == 0 {
			return Orders{All: true, State: Draft}, true
		}
		state, okState := parseState(args[0])
		return Orders{All: false, State: state}, okState && len(args) == 1
	}
	return nil, false
}

func onOrder(name string, id int) Command {
	switch name {
	case "place":
		return Place{Order: id}
	case "ship":
		return Ship{Order: id}
	case "cancel":
		return Cancel{Order: id}
	}
	return Show{Order: id}
}

func parseSku(w word) (string, bool) { return w.text, !w.quoted && skuForm.MatchString(w.text) }

func parseNumber(w word) (int, bool) {
	if w.quoted || !numberForm.MatchString(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(w.text)
	return n, err == nil
}

func parseMoney(w word) (Money, bool) {
	if w.quoted || !amountForm.MatchString(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.Replace(w.text, ".", "", 1))
	return Money(n), err == nil
}

func parseState(w word) (State, bool) {
	for _, s := range []State{Draft, Placed, Shipped, Cancelled} {
		if !w.quoted && w.text == s.String() {
			return s, true
		}
	}
	return Draft, false
}
