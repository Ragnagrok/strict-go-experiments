package shop

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// action is a command already read: it answers, or fails and changes nothing.
type action func(*Shop) (string, error)

// commands says, for each command, what words it has and what it does.
// A new command is a line here and a method of Shop.
var commands = map[string]func(*args) action{
	"product": func(a *args) action {
		sku, name, price := a.sku(), a.name(), a.price()
		tax, _ := optional(a, parsePercent)
		measure := byUnit
		if a.literal("kg") {
			measure = byKilo
		}
		return func(s *Shop) (string, error) { return s.setProduct(sku, name, price, tax, measure) }
	},
	"bulk": func(a *args) action {
		sku, from, price := a.sku(), a.quantity(), a.price()
		return func(s *Shop) (string, error) { return s.setBulk(sku, from, price) }
	},
	"code": func(a *args) action {
		c := &code{name: a.sku(), discount: required(a, parseDiscount)}
		for len(a.words) > 0 && !a.bad {
			c.skus = append(c.skus, a.sku())
		}
		return func(s *Shop) (string, error) { return s.setCode(c) }
	},
	"warehouse": func(a *args) action {
		w := a.sku()
		return func(s *Shop) (string, error) { return s.addWarehouse(w) }
	},
	"receive": func(a *args) action {
		sku, q, w := a.sku(), a.quantity(), a.warehouseOrMain()
		return func(s *Shop) (string, error) { return s.receive(sku, q, w) }
	},
	"move": func(a *args) action {
		sku, q, from, to := a.sku(), a.quantity(), a.sku(), a.sku()
		return func(s *Shop) (string, error) { return s.move(sku, q, from, to) }
	},
	"stock": func(*args) action {
		return func(s *Shop) (string, error) { return s.showStock(), nil }
	},
	"order": func(a *args) action {
		customer := a.name()
		return func(s *Shop) (string, error) { return s.newOrder(customer), nil }
	},
	"add": func(a *args) action {
		n, sku, q := a.order(), a.sku(), a.quantity()
		return func(s *Shop) (string, error) { return s.add(n, sku, q) }
	},
	"remove": func(a *args) action {
		n, sku := a.order(), a.sku()
		return func(s *Shop) (string, error) { return s.remove(n, sku) }
	},
	"use": func(a *args) action {
		n := a.order()
		if a.literal("none") {
			return func(s *Shop) (string, error) { return s.useNoCode(n) }
		}
		name := a.sku()
		return func(s *Shop) (string, error) { return s.useCode(n, name) }
	},
	"place": func(a *args) action {
		n := a.order()
		return func(s *Shop) (string, error) { return s.place(n) }
	},
	"ship": func(a *args) action {
		n := a.order()
		if w, ok := optional(a, parseSKU); ok {
			return func(s *Shop) (string, error) { return s.shipFrom(n, w) }
		}
		return func(s *Shop) (string, error) { return s.shipAll(n) }
	},
	"cancel": func(a *args) action {
		n := a.order()
		return func(s *Shop) (string, error) { return s.cancel(n) }
	},
	"return": func(a *args) action {
		n, sku, q, w := a.order(), a.sku(), a.quantity(), a.warehouseOrMain()
		return func(s *Shop) (string, error) { return s.takeBack(n, sku, q, w) }
	},
	"show": func(a *args) action {
		n := a.order()
		return func(s *Shop) (string, error) { return s.showOrder(n) }
	},
	"orders": func(a *args) action {
		shown := states
		if st, ok := optional(a, parseState); ok {
			shown = []state{st}
		}
		return func(s *Shop) (string, error) { return s.showOrders(shown), nil }
	},
	"pay": func(a *args) action {
		name, amount := a.name(), a.price()
		return func(s *Shop) (string, error) { return s.pay(name, amount) }
	},
	"balance": func(a *args) action {
		name := a.name()
		return func(s *Shop) (string, error) { return s.showBalance(name) }
	},
	"customers": func(*args) action {
		return func(s *Shop) (string, error) { return s.showCustomers(), nil }
	},
	"limit": func(a *args) action {
		name := a.name()
		if a.literal("none") {
			return func(s *Shop) (string, error) { return s.setLimit(name, nil) }
		}
		limit := required(a, parseMoney)
		return func(s *Shop) (string, error) { return s.setLimit(name, &limit) }
	},
}

// readCommand says false for a line that is not of the form of a command.
func readCommand(line string) (action, bool) {
	words, ok := splitWords(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	read, ok := commands[words[0].text]
	if !ok {
		return nil, false
	}
	a := &args{words: words[1:]}
	do := read(a)
	return do, !a.bad && len(a.words) == 0
}

type word struct {
	text   string
	quoted bool
}

// splitWords says false if there is a quote where it cannot be.
func splitWords(line string) ([]word, bool) {
	var words []word
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if quoted, ok := strings.CutPrefix(line, `"`); ok {
			text, rest, closed := strings.Cut(quoted, `"`)
			if !closed || text == "" || (rest != "" && rest[0] != ' ') {
				return nil, false
			}
			words, line = append(words, word{text, true}), rest
			continue
		}
		text, rest, _ := strings.Cut(line, " ")
		if strings.Contains(text, `"`) {
			return nil, false
		}
		words, line = append(words, word{text, false}), rest
	}
}

// args are the words of a command that are still to be read. It is bad once
// one is missing or is not of its form.
type args struct {
	words []word
	bad   bool
}

// optional reads the next word if it is of that form, and leaves it if not.
func optional[T any](a *args, parse func(string) (T, bool)) (T, bool) {
	var none T
	if len(a.words) == 0 || a.words[0].quoted {
		return none, false
	}
	v, ok := parse(a.words[0].text)
	if !ok {
		return none, false
	}
	a.words = a.words[1:]
	return v, true
}

func required[T any](a *args, parse func(string) (T, bool)) T {
	v, ok := optional(a, parse)
	if !ok {
		a.bad = true
	}
	return v
}

func (a *args) literal(text string) bool {
	_, ok := optional(a, func(s string) (string, bool) { return s, s == text })
	return ok
}

// name is the only one that may be quoted.
func (a *args) name() string {
	if len(a.words) == 0 {
		a.bad = true
		return ""
	}
	name := a.words[0].text
	a.words = a.words[1:]
	return name
}

func (a *args) sku() string        { return required(a, parseSKU) }
func (a *args) order() int         { return required(a, parseOrderNumber) }
func (a *args) quantity() Quantity { return required(a, parseQuantity) }
func (a *args) price() Money       { return required(a, parsePositiveMoney) }

func (a *args) warehouseOrMain() string {
	if w, ok := optional(a, parseSKU); ok {
		return w
	}
	return mainWarehouse
}

var (
	skuForm   = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	orderForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
)

// parseSKU reads what is written as a SKU is: codes and warehouses too.
func parseSKU(s string) (string, bool) { return s, skuForm.MatchString(s) }

func parseOrderNumber(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && orderForm.MatchString(s)
}

func parseState(s string) (state, bool) { return state(s), slices.Contains(states, state(s)) }

func parseDiscount(s string) (discount, bool) {
	if p, ok := parsePercent(s); ok {
		return discount{percent: p}, p > 0
	}
	m, ok := parsePositiveMoney(s)
	return discount{amount: m}, ok
}
