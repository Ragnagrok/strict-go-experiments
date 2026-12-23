package shop

// command is a line of the input, already read. To add one: its type, its form in forms, and its do.
type command interface {
	// do answers the command. If it gives an error, it has changed nothing.
	do(s *Shop) (string, error)
}

type (
	setProduct struct {
		sku string
		label
	}
	addWarehouse struct{ name string }
	receive      struct {
		sku string
		qty measure
		to  string
	}
	move struct {
		sku      string
		qty      measure
		from, to string
	}
	showStock struct{}
	setBulk   struct {
		sku   string
		qty   measure
		price money
	}

	setCode struct {
		name string
		code
	}
	useCode struct {
		order int
		code  string // noCode to leave it with none
	}

	newOrder struct{ customer string }
	addLine  struct {
		order int
		sku   string
		qty   measure
	}
	removeLine struct {
		order int
		sku   string
	}
	placeOrder struct{ order int }
	shipOrder  struct{ order int } // all that is left to send
	shipFrom   struct {
		order int
		from  string
	}
	cancelOrder struct{ order int }
	bringBack   struct {
		order int
		sku   string
		qty   measure
		to    string
	}
	showOrder  struct{ order int }
	listOrders struct{ only state } // all of them, if it is ""

	pay struct {
		customer string
		amount   money
	}
	setLimit struct {
		customer string
		limit    *money // nil to leave them with none
	}
	showBalance   struct{ customer string }
	listCustomers struct{}
)

// forms has how to read what goes after the first word of each command.
var forms = map[string]func(a *args) command{
	"product": func(a *args) command {
		sku, name, price, tax, unit := a.sku(), a.name(), a.price(), percent(0), a.unit()
		if unit == byUnit && !a.done() {
			tax, unit = a.percent(), a.unit()
		}
		return setProduct{sku: sku, label: label{name: name, price: price, tax: tax, unit: unit}}
	},
	"receive": func(a *args) command {
		sku, qty, to := a.sku(), a.qty(), mainWarehouse
		if !a.done() {
			to = a.warehouse()
		}
		return receive{sku: sku, qty: qty, to: to}
	},
	"warehouse": func(a *args) command { return addWarehouse{name: a.warehouse()} },
	"move": func(a *args) command {
		sku, qty, from, to := a.sku(), a.qty(), a.warehouse(), a.warehouse()
		return move{sku: sku, qty: qty, from: from, to: to}
	},
	"stock": func(a *args) command { return showStock{} },
	"bulk": func(a *args) command {
		sku, qty, price := a.sku(), a.qty(), a.price()
		return setBulk{sku: sku, qty: qty, price: price}
	},
	"code": func(a *args) command {
		name, discount := a.code(), a.discount()
		var skus []string
		for !a.done() {
			skus = append(skus, a.sku())
		}
		return setCode{name: name, code: code{discount: discount, skus: skus}}
	},
	"use": func(a *args) command {
		order, code := a.number(), a.codeOrNone()
		return useCode{order: order, code: code}
	},
	"order": func(a *args) command { return newOrder{customer: a.name()} },
	"add": func(a *args) command {
		order, sku, qty := a.number(), a.sku(), a.qty()
		return addLine{order: order, sku: sku, qty: qty}
	},
	"remove": func(a *args) command {
		order, sku := a.number(), a.sku()
		return removeLine{order: order, sku: sku}
	},
	"place": func(a *args) command { return placeOrder{order: a.number()} },
	"ship": func(a *args) command {
		order := a.number()
		if a.done() {
			return shipOrder{order: order}
		}
		return shipFrom{order: order, from: a.warehouse()}
	},
	"return": func(a *args) command {
		order, sku, qty, to := a.number(), a.sku(), a.qty(), mainWarehouse
		if !a.done() {
			to = a.warehouse()
		}
		return bringBack{order: order, sku: sku, qty: qty, to: to}
	},
	"cancel": func(a *args) command { return cancelOrder{order: a.number()} },
	"show":   func(a *args) command { return showOrder{order: a.number()} },
	"orders": func(a *args) command {
		if a.done() {
			return listOrders{only: ""}
		}
		return listOrders{only: a.state()}
	},
	"pay": func(a *args) command {
		customer, amount := a.name(), a.price()
		return pay{customer: customer, amount: amount}
	},
	"limit": func(a *args) command {
		customer, limit := a.name(), a.limit()
		return setLimit{customer: customer, limit: limit}
	},
	"balance":   func(a *args) command { return showBalance{customer: a.name()} },
	"customers": func(a *args) command { return listCustomers{} },
}

// readCommand says false for a line that is not of the form of any command.
func readCommand(line string) (command, bool) {
	words, ok := splitWords(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	form, ok := forms[words[0].text]
	if !ok {
		return nil, false
	}
	a := &args{words: words[1:], bad: false}
	c := form(a)
	return c, !a.bad && a.done()
}
