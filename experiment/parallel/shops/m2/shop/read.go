package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// readCommand reads a line that is not nothing. It says false for a bad command.
func readCommand(line string) (Command, bool) {
	words, ok := readWords(line)
	if !ok || len(words) == 0 {
		return nil, false
	}
	r := &wordReader{words: words[1:]}
	command := r.command(words[0])
	if r.bad || r.more() {
		return nil, false
	}
	return command, true
}

// readWords splits a line by its spaces. A text between quotes is a word, which keeps them, so that only a name can be one.
// It says false if there is a quote anywhere else.
func readWords(line string) ([]string, bool) {
	var words []string
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		end := 0
		if line[0] == '"' {
			length := strings.IndexByte(line[1:], '"')
			if length < 1 {
				return nil, false
			}
			end = length + 2
			if end < len(line) && line[end] != ' ' {
				return nil, false
			}
		} else {
			end = strings.IndexByte(line, ' ')
			if end < 0 {
				end = len(line)
			}
			if strings.Contains(line[:end], `"`) {
				return nil, false
			}
		}
		words = append(words, line[:end])
		line = line[end:]
	}
}

// wordReader takes the words of a command one by one. It is bad from the first that is missing or not of its form.
type wordReader struct {
	words []string
	bad   bool
}

func (r *wordReader) command(name string) Command {
	// The fields of each are read in the order they are written.
	switch name {
	case "product":
		c := SetProduct{SKU: r.sku(), Name: r.name(), Price: r.price()}
		if r.more() && r.words[0] != "kg" {
			c.Tax = r.percent(0)
		}
		if r.more() {
			c.Kg = r.next() == "kg"
			r.check(c.Kg)
		}
		return c
	case "bulk":
		return SetBulk{SKU: r.sku(), Qty: r.qty(), Price: r.price()}
	case "code":
		c := SetCode{Code: r.sku(), Discount: r.discount()}
		for r.more() && !r.bad {
			c.Discount.skus = append(c.Discount.skus, r.sku())
		}
		return c
	case "warehouse":
		return AddWarehouse{Name: r.sku()}
	case "receive":
		return Receive{SKU: r.sku(), Qty: r.qty(), Warehouse: r.skuOr(mainWarehouse)}
	case "move":
		return Move{SKU: r.sku(), Qty: r.qty(), From: r.sku(), To: r.sku()}
	case "stock":
		return ListStock{}
	case "pay":
		return Pay{Customer: r.name(), Amount: r.price()}
	case "balance":
		return Balance{Customer: r.name()}
	case "customers":
		return ListCustomers{}
	case "limit":
		c := SetLimit{Customer: r.name()}
		if !r.none() {
			c.Limited, c.Limit = true, r.amount()
		}
		return c
	case "order":
		return AddOrder{Customer: r.name()}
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
	case "show":
		return Show{Order: r.order()}
	case "orders":
		c := ListOrders{}
		if r.more() {
			c.State = r.state()
		}
		return c
	case "place":
		return Place{Order: r.order()}
	case "ship":
		return Ship{Order: r.order(), Warehouse: r.skuOr("")}
	case "cancel":
		return Cancel{Order: r.order()}
	case "return":
		return Return{Order: r.order(), SKU: r.sku(), Qty: r.qty(), Warehouse: r.skuOr(mainWarehouse)}
	}
	r.bad = true
	return nil
}

func (r *wordReader) more() bool { return len(r.words) > 0 }

func (r *wordReader) check(ok bool) {
	if !ok {
		r.bad = true
	}
}

// next is "" if there are no more, which is of no form.
func (r *wordReader) next() string {
	if !r.more() {
		r.bad = true
		return ""
	}
	word := r.words[0]
	r.words = r.words[1:]
	return word
}

var (
	skuForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	orderForm   = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	qtyForm     = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm  = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	percentForm = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// matching is the next word, or "" if it is not of the form.
func (r *wordReader) matching(form *regexp.Regexp) string {
	word := r.next()
	if !form.MatchString(word) {
		r.bad = true
		return ""
	}
	return word
}

// digits is the number of a word that is already known to be one; "" is 0, and the reader is bad by then.
func digits(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// sku is also a CODE or a warehouse.
func (r *wordReader) sku() string { return r.matching(skuForm) }

// skuOr is what it says if there are no more words.
func (r *wordReader) skuOr(missing string) string {
	if !r.more() {
		return missing
	}
	return r.sku()
}

// name is a NAME or a CUSTOMER, without its quotes.
func (r *wordReader) name() string { return strings.Trim(r.next(), `"`) }

func (r *wordReader) order() int { return int(digits(r.matching(orderForm))) }

func (r *wordReader) qty() Qty {
	whole, decimals, _ := strings.Cut(r.matching(qtyForm), ".")
	q := Qty(digits(whole))*one + Qty(digits((decimals + "000")[:3]))
	r.check(q > 0)
	return q
}

func (r *wordReader) amount() Money {
	return Money(digits(strings.Replace(r.matching(amountForm), ".", "", 1)))
}

// price is an amount above 0.00.
func (r *wordReader) price() Money {
	m := r.amount()
	r.check(m > 0)
	return m
}

func (r *wordReader) percent(least int) int {
	n := int(digits(strings.TrimSuffix(r.matching(percentForm), "%")))
	r.check(n >= least)
	return n
}

func (r *wordReader) discount() discount {
	if r.more() && strings.HasSuffix(r.words[0], "%") {
		return discount{percent: r.percent(1)}
	}
	return discount{amount: r.price()}
}

// none takes the word `none`, if it is the next.
func (r *wordReader) none() bool {
	if !r.more() || r.words[0] != "none" {
		return false
	}
	r.next()
	return true
}

func (r *wordReader) state() state {
	switch st := state(r.next()); st {
	case draft, waiting, placed, sending, shipped, cancelled:
		return st
	}
	r.bad = true
	return ""
}
