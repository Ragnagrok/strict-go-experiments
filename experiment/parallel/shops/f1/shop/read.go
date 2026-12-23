package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// readCommand gives what a line, without its end of line, says: Nothing for one of only spaces or a comment, and errBadCommand, the
// only error, for one that is not of the form of a command. It looks only at the form: not at whether what it names is there, nor at
// whether a quantity has decimals that its product does not take. Only ' ' is a space. A word between quotes is good only as a NAME
// or a CUSTOMER.
func readCommand(line string) (Command, error) {
	text := strings.Trim(line, " ")
	if text == "" || text[0] == '#' {
		return Nothing{}, nil
	}
	name, _, _ := strings.Cut(text, " ")
	form, ok := readForms[name]
	if !ok {
		return nil, errBadCommand
	}
	words := form.words.FindStringSubmatch(text[len(name):])
	if words == nil {
		return nil, errBadCommand
	}
	return form.command(words[1:]), nil
}

// readForm is what goes after the name of a command, and what to make of its words: one for each in the form, "" if it was left out.
type readForm struct {
	words   *regexp.Regexp
	command func(w []string) Command
}

const (
	readSKU      = `([A-Z][A-Z0-9-]*)`
	readText     = `("[^"]+"|[^ "]+)`
	readPositive = `[1-9][0-9]{0,6}\.[0-9]{2}|0\.0[1-9]|0\.[1-9][0-9]`
)

// readWords has what each word of a form can be. What is between [ and ] can be left out.
var readWords = strings.NewReplacer(
	"[", "(?:", "]", ")?", " ", " +",
	"SKUS", `((?: +[A-Z][A-Z0-9-]*)*)`,
	"SKU", readSKU, "CODE", readSKU, "W", readSKU,
	"NAME", readText, "CUSTOMER", readText,
	"ORDER", `([1-9][0-9]{0,5})`,
	"QTY", `([1-9][0-9]{0,5}(?:\.[0-9]{1,3})?|0\.[1-9][0-9]{0,2}|0\.0[1-9][0-9]?|0\.00[1-9])`,
	"PRICE", `(`+readPositive+`)`,
	"LIMIT", `(`+readPositive+`|0\.00|none)`,
	"TAX", `((?:0|[1-9][0-9]?|100)%)`,
	"DISCOUNT", `((?:[1-9][0-9]?|100)%|`+readPositive+`)`,
	"STATE", `(draft|waiting|placed|sending|shipped|cancelled)`,
)

func readAs(words string, command func(w []string) Command) readForm {
	return readForm{words: regexp.MustCompile("^" + readWords.Replace(words) + "$"), command: command}
}

var readForms = map[string]readForm{
	"product": readAs(" SKU NAME PRICE[ TAX][ (kg)]", func(w []string) Command {
		return AddProduct{SKU: w[0], Name: readName(w[1]), Price: readMoney(w[2]), Tax: readPercent(w[3]), Kilo: w[4] != ""}
	}),
	"bulk": readAs(" SKU QTY PRICE", func(w []string) Command {
		return AddBulk{SKU: w[0], From: readQuantity(w[1]), Price: readMoney(w[2])}
	}),
	"code": readAs(" CODE DISCOUNTSKUS", func(w []string) Command {
		code := Code{Name: w[0], SKUs: strings.Fields(w[2])}
		if strings.HasSuffix(w[1], "%") {
			code.Percent = readPercent(w[1])
		} else {
			code.Amount = readMoney(w[1])
		}
		return AddCode{Code: code}
	}),
	"warehouse": readAs(" W", func(w []string) Command { return AddWarehouse{Warehouse: w[0]} }),
	"receive": readAs(" SKU QTY[ W]", func(w []string) Command {
		return Receive{SKU: w[0], Quantity: readQuantity(w[1]), Warehouse: readOrMain(w[2])}
	}),
	"move": readAs(" SKU QTY W W", func(w []string) Command {
		return Move{SKU: w[0], Quantity: readQuantity(w[1]), From: w[2], To: w[3]}
	}),
	"stock": readAs("", func(w []string) Command { return ListStock{} }),

	"order": readAs(" CUSTOMER", func(w []string) Command { return NewOrder{Customer: readName(w[0])} }),
	"add": readAs(" ORDER SKU QTY", func(w []string) Command {
		return AddLine{Order: readNumber(w[0]), SKU: w[1], Quantity: readQuantity(w[2])}
	}),
	"remove": readAs(" ORDER SKU", func(w []string) Command { return RemoveLine{Order: readNumber(w[0]), SKU: w[1]} }),
	"use": readAs(" ORDER (?:CODE|none)", func(w []string) Command {
		return UseCode{Order: readNumber(w[0]), Code: w[1]}
	}),
	"place":  readAs(" ORDER", func(w []string) Command { return PlaceOrder{Order: readNumber(w[0])} }),
	"ship":   readAs(" ORDER[ W]", func(w []string) Command { return ShipOrder{Order: readNumber(w[0]), Warehouse: w[1]} }),
	"cancel": readAs(" ORDER", func(w []string) Command { return CancelOrder{Order: readNumber(w[0])} }),
	"return": readAs(" ORDER SKU QTY[ W]", func(w []string) Command {
		return ReturnGoods{Order: readNumber(w[0]), SKU: w[1], Quantity: readQuantity(w[2]), Warehouse: readOrMain(w[3])}
	}),
	"show":   readAs(" ORDER", func(w []string) Command { return ShowOrder{Order: readNumber(w[0])} }),
	"orders": readAs("[ STATE]", func(w []string) Command { return ListOrders{State: State(w[0])} }),

	"pay": readAs(" CUSTOMER PRICE", func(w []string) Command {
		return Pay{Customer: readName(w[0]), Amount: readMoney(w[1])}
	}),
	"limit": readAs(" CUSTOMER LIMIT", func(w []string) Command {
		if w[1] == "none" {
			return SetLimit{Customer: readName(w[0])}
		}
		return SetLimit{Customer: readName(w[0]), Limited: true, Limit: readMoney(w[1])}
	}),
	"balance":   readAs(" CUSTOMER", func(w []string) Command { return ShowBalance{Customer: readName(w[0])} }),
	"customers": readAs("", func(w []string) Command { return ListCustomers{} }),
}

// What follows reads words that are already known to be of their form.

func readName(word string) string { return strings.Trim(word, `"`) }

func readOrMain(warehouse string) string {
	if warehouse == "" {
		return Main
	}
	return warehouse
}

// readNumber gives 0 for a word that was left out.
func readNumber(digits string) int {
	n, _ := strconv.Atoi(digits)
	return n
}

func readPercent(word string) int { return readNumber(strings.TrimSuffix(word, "%")) }

func readMoney(word string) Money { return Money(readNumber(strings.Replace(word, ".", "", 1))) }

func readQuantity(word string) Quantity {
	whole, decimals, _ := strings.Cut(word, ".")
	return Quantity(readNumber(whole + (decimals + "000")[:3]))
}
