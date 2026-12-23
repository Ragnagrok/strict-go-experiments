package script

import (
	"strings"

	"shop/internal/shop"
)

// Command is a line whose form is right.
type Command struct {
	Changes bool // if not, it only asks
	run     action
}

// Run does the command on a shop.
func (c Command) Run(s *shop.Shop) Answer {
	lines, err := c.run(s)
	return Answer{lines: lines, Err: err}
}

// Answer is what a command answers.
type Answer struct {
	lines []string
	Err   error // if it is not nil, there are no lines that count
}

// String is what is written of the answer, each line with its end.
func (a Answer) String() string {
	if a.Err != nil {
		return "error: " + a.Err.Error() + "\n"
	}
	if len(a.lines) == 0 {
		return ""
	}
	return strings.Join(a.lines, "\n") + "\n"
}

// action does the work of a command on a shop, and returns the lines that it
// answers. With an error, the lines have no meaning.
type action func(*shop.Shop) ([]string, error)

// silent is the action of a command that answers nothing if all goes well.
func silent(do func(*shop.Shop) error) action {
	return func(s *shop.Shop) ([]string, error) { return nil, do(s) }
}

// reader reads the arguments of a command. It does not have to look at whether
// they are right: parse does it after.
type reader func(*args) action

// changing has the commands that change something, which a journal keeps.
var changing = map[string]reader{
	"product": readProduct,
	"bulk":    readBulk,
	"code":    readCode,
	"list":    readList,
	"assign":  readAssign,

	"warehouse": readWarehouse,
	"receive":   readReceive,
	"move":      readMove,
	"minimum":   readMinimum,

	"order":  readOrder,
	"add":    readAdd,
	"remove": readRemove,
	"use":    readUse,
	"place":  readPlace,
	"ship":   readShip,
	"cancel": readCancel,
	"return": readReturn,

	"pay":   readPay,
	"limit": readLimit,

	"supplier": readSupplier,
	"buy":      readBuy,
	"arrive":   readArrive,
	"drop":     readDrop,
}

// asking has the commands that only ask.
var asking = map[string]reader{
	"stock":     readStock,
	"history":   readHistory,
	"show":      readShow,
	"orders":    readOrders,
	"balance":   readBalance,
	"customers": readCustomers,
	"purchases": readPurchases,
	"report":    readReport,
}

// Parse reads a line that has something.
func Parse(line string) (Command, error) {
	words, err := split(line)
	if err != nil {
		return Command{}, err
	}
	return parse(words)
}

// ParseWords reads a command whose words are already apart, so that a name may
// have spaces with no quotes.
func ParseWords(texts ...string) (Command, error) {
	var words []word
	for _, text := range texts {
		if text == "" || strings.ContainsAny(text, "\"\n") {
			return Command{}, errBadCommand
		}
		words = append(words, word{text: text})
	}
	return parse(words)
}

func parse(words []word) (Command, error) {
	a := &args{words: words}
	name := a.plain()
	read, changes := changing[name]
	if !changes {
		var ok bool
		if read, ok = asking[name]; !ok {
			return Command{}, errBadCommand
		}
	}
	run := read(a)
	if a.bad || a.more() {
		return Command{}, errBadCommand
	}
	return Command{Changes: changes, run: run}, nil
}

// ParseShow is the command that shows an order, and the number of that order.
func ParseShow(order string) (Command, shop.OrderNumber, error) {
	c, err := ParseWords("show", order)
	if err != nil {
		return Command{}, 0, err
	}
	a := &args{words: []word{{text: order}}}
	return c, a.order(), nil
}
