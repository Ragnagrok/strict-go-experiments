package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// readCommand reads a line that is neither empty nor a comment. It says false if it is a bad command.
func readCommand(line string) (Command, bool) {
	words, ok := readWords(line)
	if !ok {
		return nil, false
	}
	r := &readArgs{words: words}
	command := r.command()
	if r.bad || r.more() {
		return nil, false
	}
	return command, true
}

// readWord is a word of a line, without its quotes if it had them.
type readWord struct {
	text   string
	quoted bool
}

// readWords says false if there is a quote where it cannot be.
func readWords(line string) ([]readWord, bool) {
	var words []readWord
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if line[0] == '"' {
			text, rest, closed := strings.Cut(line[1:], `"`)
			if !closed || text == "" || rest != "" && rest[0] != ' ' {
				return nil, false
			}
			words, line = append(words, readWord{text, true}), rest
			continue
		}
		text, rest, _ := strings.Cut(line, " ")
		if strings.Contains(text, `"`) {
			return nil, false
		}
		words, line = append(words, readWord{text, false}), rest
	}
}

// readArgs takes the words of a line one by one. Once one is missing or is not of its form, it is bad, and what it gives
// means nothing.
type readArgs struct {
	words []readWord
	bad   bool
}

func (r *readArgs) command() Command {
	switch r.plain() {
	case "product":
		c := SetProduct{SKU: r.sku(), Name: r.name(), Price: r.price()}
		if r.more() && r.words[0].text != "kg" {
			c.Tax = r.percent()
		}
		if r.more() {
			c.Kilo = r.plain() == "kg"
			r.check(c.Kilo)
		}
		return c
	case "bulk":
		return SetBulk{SKU: r.sku(), From: r.qty(), Price: r.price()}
	case "code":
		c := SetCode{Code: r.sku(), Discount: r.discount()}
		for r.more() && !r.bad {
			c.Discount.SKUs = append(c.Discount.SKUs, r.sku())
		}
		return c
	case "warehouse":
		return AddWarehouse{Name: r.sku()}
	case "receive":
		return Receive{SKU: r.sku(), Qty: r.qty(), Warehouse: r.skuOr(Main)}
	case "move":
		return Move{SKU: r.sku(), Qty: r.qty(), From: r.sku(), To: r.sku()}
	case "stock":
		return ListStock{}
	case "order":
		return NewOrder{Customer: r.name()}
	case "add":
		return AddLine{Order: r.order(), SKU: r.sku(), Qty: r.qty()}
	case "remove":
		return RemoveLine{Order: r.order(), SKU: r.sku()}
	case "use":
		c := UseCode{Order: r.order()}
		if !r.none() {
			c.Code = r.sku()
		}
		return c
	case "place":
		return Place{Order: r.order()}
	case "ship":
		return Ship{Order: r.order(), Warehouse: r.skuOr("")}
	case "cancel":
		return Cancel{Order: r.order()}
	case "show":
		return ShowOrder{Order: r.order()}
	case "orders":
		c := ListOrders{}
		if r.more() {
			c.State = r.state()
		}
		return c
	case "return":
		return Return{Order: r.order(), SKU: r.sku(), Qty: r.qty(), Warehouse: r.skuOr(Main)}
	case "pay":
		return Pay{Customer: r.name(), Amount: r.price()}
	case "balance":
		return ShowBalance{Customer: r.name()}
	case "customers":
		return ListCustomers{}
	case "limit":
		c := SetLimit{Customer: r.name()}
		if !r.none() {
			limit := r.amount()
			c.Limit = &limit
		}
		return c
	}
	r.bad = true
	return nil
}

func (r *readArgs) more() bool { return len(r.words) > 0 }

func (r *readArgs) check(ok bool) {
	if !ok {
		r.bad = true
	}
}

func (r *readArgs) next() readWord {
	if !r.more() {
		r.bad = true
		return readWord{}
	}
	w := r.words[0]
	r.words = r.words[1:]
	return w
}

// name is a NAME or a CUSTOMER, the only ones that may have quotes.
func (r *readArgs) name() string { return r.next().text }

// plain is a word without quotes.
func (r *readArgs) plain() string {
	w := r.next()
	r.check(!w.quoted)
	return w.text
}

// none takes the next word if it is `none`, and says if it was.
func (r *readArgs) none() bool {
	if !r.more() || r.words[0] != (readWord{"none", false}) {
		return false
	}
	r.next()
	return true
}

var (
	readSKUForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	readOrderForm   = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	readQtyForm     = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	readAmountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	readPercentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// form is a plain word of that form.
func (r *readArgs) form(form *regexp.Regexp) string {
	text := r.plain()
	r.check(form.MatchString(text))
	return text
}

// number is that of some digits, which have been checked before if r is not bad.
func (r *readArgs) number(digits string) int64 {
	n, err := strconv.ParseInt(digits, 10, 64)
	r.check(err == nil)
	return n
}

// sku is a SKU, a CODE or a W, which are written the same.
func (r *readArgs) sku() string { return r.form(readSKUForm) }

func (r *readArgs) skuOr(missing string) string {
	if !r.more() {
		return missing
	}
	return r.sku()
}

func (r *readArgs) order() int { return int(r.number(r.form(readOrderForm))) }

func (r *readArgs) qty() Qty {
	whole, decimals, _ := strings.Cut(r.form(readQtyForm), ".")
	if r.bad {
		return 0
	}
	q := r.number(whole + decimals + strings.Repeat("0", 3-len(decimals)))
	r.check(q > 0)
	return Qty(q)
}

func (r *readArgs) amount() Cents {
	return Cents(r.number(strings.Replace(r.form(readAmountForm), ".", "", 1)))
}

// price is an AMOUNT above 0.00.
func (r *readArgs) price() Cents {
	c := r.amount()
	r.check(c > 0)
	return c
}

func (r *readArgs) percent() int {
	return int(r.number(strings.TrimSuffix(r.form(readPercentForm), "%")))
}

// discount is a percent or an AMOUNT, above 0.
func (r *readArgs) discount() Discount {
	if r.more() && strings.HasSuffix(r.words[0].text, "%") {
		p := r.percent()
		r.check(p > 0)
		return Discount{Percent: p}
	}
	return Discount{Amount: r.price()}
}

func (r *readArgs) state() State {
	state := State(r.plain())
	switch state {
	case Draft, Waiting, Placed, Sending, Shipped, Cancelled:
	default:
		r.bad = true
	}
	return state
}
