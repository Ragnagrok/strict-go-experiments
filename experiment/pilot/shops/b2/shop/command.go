package shop

import (
	"regexp"
	"strconv"
)

// Command is a line of the input, already read: its form is right, but what it names may not exist.
type Command interface{ isCommand() }

type (
	SetProduct struct {
		SKU    string
		Name   string
		Price  Money
		Tax    Percent
		SoldBy Measure
	}
	SetBulk struct {
		SKU   string
		Qty   Quantity
		Price Money
	}
	SetCode struct {
		Code     string
		Discount Discount
		SKUs     []string // none for all the products
	}
	AddWarehouse struct{ Name string }
	Receive      struct {
		SKU       string
		Qty       Quantity
		Warehouse string
	}
	Move struct {
		SKU      string
		Qty      Quantity
		From, To string
	}
	ListStock struct{}
	NewOrder  struct{ Customer string }
	AddLine   struct {
		Order int
		SKU   string
		Qty   Quantity
	}
	RemoveLine struct {
		Order int
		SKU   string
	}
	UseCode struct {
		Order int
		Code  string
	}
	UseNoCode struct{ Order int }
	Place     struct{ Order int }
	Ship      struct{ Order int }
	ShipFrom  struct {
		Order     int
		Warehouse string
	}
	Return struct {
		Order     int
		SKU       string
		Qty       Quantity
		Warehouse string
	}
	Cancel       struct{ Order int }
	ShowOrder    struct{ Order int }
	ListOrders   struct{}
	ListOrdersIn struct{ State State }
	Pay          struct {
		Customer string
		Amount   Money
	}
	SetLimit struct {
		Customer string
		Limit    Limit
	}
	ShowBalance   struct{ Customer string }
	ListCustomers struct{}
)

func (SetProduct) isCommand()    {}
func (SetBulk) isCommand()       {}
func (SetCode) isCommand()       {}
func (AddWarehouse) isCommand()  {}
func (Receive) isCommand()       {}
func (Move) isCommand()          {}
func (ListStock) isCommand()     {}
func (NewOrder) isCommand()      {}
func (AddLine) isCommand()       {}
func (RemoveLine) isCommand()    {}
func (UseCode) isCommand()       {}
func (UseNoCode) isCommand()     {}
func (Place) isCommand()         {}
func (Ship) isCommand()          {}
func (ShipFrom) isCommand()      {}
func (Return) isCommand()        {}
func (Cancel) isCommand()        {}
func (ShowOrder) isCommand()     {}
func (ListOrders) isCommand()    {}
func (ListOrdersIn) isCommand()  {}
func (Pay) isCommand()           {}
func (SetLimit) isCommand()      {}
func (ShowBalance) isCommand()   {}
func (ListCustomers) isCommand() {}

// readCommand says false for a line that is not of the form of a command.
func readCommand(line string) (Command, bool) {
	words, ok := splitWords(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, false
	}
	args := words[1:]
	switch name := words[0].text; {
	case name == "product" && len(args) >= 3:
		return readSetProduct(args[0], args[1], args[2], args[3:])
	case name == "bulk" && len(args) == 3:
		sku, okSKU := readSKU(args[0])
		qty, okQty := readQty(args[1])
		price, okPrice := readPrice(args[2])
		return SetBulk{SKU: sku, Qty: qty, Price: price}, okSKU && okQty && okPrice
	case name == "code" && len(args) >= 2:
		return readSetCode(args[0], args[1], args[2:])
	case name == "warehouse" && len(args) == 1:
		warehouse, ok := readSKU(args[0])
		return AddWarehouse{Name: warehouse}, ok
	case name == "receive" && len(args) == 2:
		sku, okSKU := readSKU(args[0])
		qty, okQty := readQty(args[1])
		return Receive{SKU: sku, Qty: qty, Warehouse: mainWarehouse}, okSKU && okQty
	case name == "receive" && len(args) == 3:
		sku, okSKU := readSKU(args[0])
		qty, okQty := readQty(args[1])
		warehouse, okWarehouse := readSKU(args[2])
		return Receive{SKU: sku, Qty: qty, Warehouse: warehouse}, okSKU && okQty && okWarehouse
	case name == "move" && len(args) == 4:
		sku, okSKU := readSKU(args[0])
		qty, okQty := readQty(args[1])
		from, okFrom := readSKU(args[2])
		to, okTo := readSKU(args[3])
		return Move{SKU: sku, Qty: qty, From: from, To: to}, okSKU && okQty && okFrom && okTo
	case name == "stock" && len(args) == 0:
		return ListStock{}, true
	case name == "order" && len(args) == 1:
		return NewOrder{Customer: args[0].text}, true
	case name == "add" && len(args) == 3:
		order, okOrder := readNumber(args[0])
		sku, okSKU := readSKU(args[1])
		qty, okQty := readQty(args[2])
		return AddLine{Order: order, SKU: sku, Qty: qty}, okOrder && okSKU && okQty
	case name == "remove" && len(args) == 2:
		order, okOrder := readNumber(args[0])
		sku, okSKU := readSKU(args[1])
		return RemoveLine{Order: order, SKU: sku}, okOrder && okSKU
	case name == "use" && len(args) == 2 && args[1] == word{text: "none", quoted: false}:
		order, ok := readNumber(args[0])
		return UseNoCode{Order: order}, ok
	case name == "use" && len(args) == 2:
		order, okOrder := readNumber(args[0])
		code, okCode := readSKU(args[1])
		return UseCode{Order: order, Code: code}, okOrder && okCode
	case name == "place" && len(args) == 1:
		order, ok := readNumber(args[0])
		return Place{Order: order}, ok
	case name == "ship" && len(args) == 1:
		order, ok := readNumber(args[0])
		return Ship{Order: order}, ok
	case name == "ship" && len(args) == 2:
		order, okOrder := readNumber(args[0])
		warehouse, okWarehouse := readSKU(args[1])
		return ShipFrom{Order: order, Warehouse: warehouse}, okOrder && okWarehouse
	case name == "return" && len(args) == 3:
		order, okOrder := readNumber(args[0])
		sku, okSKU := readSKU(args[1])
		qty, okQty := readQty(args[2])
		return Return{Order: order, SKU: sku, Qty: qty, Warehouse: mainWarehouse}, okOrder && okSKU && okQty
	case name == "return" && len(args) == 4:
		order, okOrder := readNumber(args[0])
		sku, okSKU := readSKU(args[1])
		qty, okQty := readQty(args[2])
		warehouse, okWarehouse := readSKU(args[3])
		return Return{Order: order, SKU: sku, Qty: qty, Warehouse: warehouse}, okOrder && okSKU && okQty && okWarehouse
	case name == "cancel" && len(args) == 1:
		order, ok := readNumber(args[0])
		return Cancel{Order: order}, ok
	case name == "show" && len(args) == 1:
		order, ok := readNumber(args[0])
		return ShowOrder{Order: order}, ok
	case name == "orders" && len(args) == 0:
		return ListOrders{}, true
	case name == "orders" && len(args) == 1:
		state, ok := readState(args[0])
		return ListOrdersIn{State: state}, ok
	case name == "pay" && len(args) == 2:
		amount, ok := readPrice(args[1])
		return Pay{Customer: args[0].text, Amount: amount}, ok
	case name == "limit" && len(args) == 2:
		limit, ok := readLimit(args[1])
		if !ok {
			return nil, false
		}
		return SetLimit{Customer: args[0].text, Limit: limit}, true
	case name == "balance" && len(args) == 1:
		return ShowBalance{Customer: args[0].text}, true
	case name == "customers" && len(args) == 0:
		return ListCustomers{}, true
	}
	return nil, false
}

// readSetProduct has in rest what may be left out: the tax, and then kg.
func readSetProduct(sku, name, price word, rest []word) (Command, bool) {
	c := SetProduct{SKU: "", Name: name.text, Price: 0, Tax: 0, SoldBy: ByUnit}
	var ok bool
	if c.SKU, ok = readSKU(sku); !ok {
		return nil, false
	}
	if c.Price, ok = readPrice(price); !ok {
		return nil, false
	}
	if last := len(rest) - 1; last >= 0 && rest[last] == (word{text: "kg", quoted: false}) {
		c.SoldBy, rest = ByKilo, rest[:last]
	}
	switch len(rest) {
	case 0:
		return c, true
	case 1:
		c.Tax, ok = readTax(rest[0])
		return c, ok
	}
	return nil, false
}

func readSetCode(name, discount word, products []word) (Command, bool) {
	code, ok := readSKU(name)
	if !ok {
		return nil, false
	}
	d, ok := readDiscount(discount)
	if !ok {
		return nil, false
	}
	var skus []string
	for _, w := range products {
		sku, ok := readSKU(w)
		if !ok {
			return nil, false
		}
		skus = append(skus, sku)
	}
	return SetCode{Code: code, Discount: d, SKUs: skus}, true
}

var (
	skuForm    = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
)

// These read an argument that cannot go between quotes.

// readSKU is also for a CODE and for a warehouse, which are written the same.
func readSKU(w word) (string, bool) { return w.text, !w.quoted && skuForm.MatchString(w.text) }

func readNumber(w word) (int, bool) {
	n, err := strconv.Atoi(w.text)
	return n, err == nil && !w.quoted && numberForm.MatchString(w.text)
}

func readQty(w word) (Quantity, bool) {
	qty, ok := readQuantity(w.text)
	return qty, ok && !w.quoted
}

// readPrice reads an amount above 0.00, of a price or of a payment.
func readPrice(w word) (Money, bool) {
	price, ok := readMoney(w.text)
	return price, ok && !w.quoted && price > 0
}

func readTax(w word) (Percent, bool) {
	tax, ok := readPercent(w.text)
	return tax, ok && !w.quoted
}

// readDiscount reads a percent or an amount, and neither can be 0.
func readDiscount(w word) (Discount, bool) {
	if percent, ok := readPercent(w.text); ok {
		return PercentOff{Percent: percent}, !w.quoted && percent > 0
	}
	amount, ok := readPrice(w)
	return AmountOff{Amount: amount}, ok
}

// readLimit reads an amount, which can be 0.00, or none.
func readLimit(w word) (Limit, bool) {
	if w == (word{text: "none", quoted: false}) {
		return NoLimit{}, true
	}
	amount, ok := readMoney(w.text)
	return LimitOf{Amount: amount}, ok && !w.quoted
}

func readState(w word) (State, bool) {
	for _, state := range states {
		if string(state) == w.text && !w.quoted {
			return state, true
		}
	}
	return Draft, false
}
