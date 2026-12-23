package script

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"shop/internal/shop"
)

// args reads the arguments of a command, one after another. When one is missing
// or is not of the form asked for, args is bad from then on, and what its
// methods return has no meaning.
type args struct {
	words []word
	bad   bool
}

// more tells if there are arguments left.
func (a *args) more() bool { return len(a.words) > 0 }

func (a *args) next() word {
	if !a.more() {
		a.bad = true
		return word{}
	}
	w := a.words[0]
	a.words = a.words[1:]
	return w
}

// skip takes the next argument if it is that word.
func (a *args) skip(text string) bool {
	if !a.more() || a.words[0] != (word{text: text}) {
		return false
	}
	a.next()
	return true
}

// name reads a NAME, a CUSTOMER or a SUPPLIER, the only ones that may have
// quotes.
func (a *args) name() string { return a.next().text }

// plain reads an argument without quotes.
func (a *args) plain() string {
	w := a.next()
	if w.quoted {
		a.bad = true
	}
	return w.text
}

var (
	idForm     = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	qtyForm    = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(?:\.([0-9]{1,3}))?$`)
	amountForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.([0-9]{2})$`)
	rateForm   = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
)

// match reads an argument of some form, and returns the groups of the form. If
// it is not of that form, they are all empty.
func (a *args) match(form *regexp.Regexp) []string {
	groups := form.FindStringSubmatch(a.plain())
	if groups == nil {
		a.bad = true
		return make([]string, form.NumSubexp()+1)
	}
	return groups
}

// number is that of some digits which a form has already checked; when the
// arguments are bad there may be none, and it is 0.
func number(digits string) int64 {
	n, _ := strconv.ParseInt(digits, 10, 64)
	return n
}

func (a *args) id() string                    { return a.match(idForm)[0] }
func (a *args) sku() shop.SKU                 { return shop.SKU(a.id()) }
func (a *args) code() shop.CodeName           { return shop.CodeName(a.id()) }
func (a *args) list() shop.ListName           { return shop.ListName(a.id()) }
func (a *args) warehouse() shop.WarehouseName { return shop.WarehouseName(a.id()) }

// warehouseOrMain reads a warehouse that may be left out.
func (a *args) warehouseOrMain() shop.WarehouseName {
	if !a.more() {
		return shop.Main
	}
	return a.warehouse()
}

func (a *args) number() int64 { return number(a.match(numberForm)[0]) }

func (a *args) order() shop.OrderNumber       { return shop.OrderNumber(a.number()) }
func (a *args) purchase() shop.PurchaseNumber { return shop.PurchaseNumber(a.number()) }

func (a *args) qty() shop.Qty {
	groups := a.match(qtyForm)
	decimals := (groups[2] + "000")[:3]
	return positive(a, shop.Qty(number(groups[1]))*shop.One+shop.Qty(number(decimals)))
}

// amount reads an AMOUNT, which may be 0.00.
func (a *args) amount() shop.Money {
	groups := a.match(amountForm)
	return shop.Money(number(groups[1])*100 + number(groups[2]))
}

// price reads an AMOUNT above 0.00.
func (a *args) price() shop.Money { return positive(a, a.amount()) }

func (a *args) percent() shop.Percent {
	return shop.Percent(number(a.match(rateForm)[1]))
}

func (a *args) discount() shop.Discount {
	if a.more() && strings.HasSuffix(a.words[0].text, "%") {
		return positive(a, a.percent())
	}
	return a.price()
}

// stateOrAny reads one of some states, which may be left out: it is then "".
func stateOrAny[S ~string](a *args, states []S) S {
	if !a.more() {
		return ""
	}
	state := S(a.plain())
	if !slices.Contains(states, state) {
		a.bad = true
	}
	return state
}

// positive makes the arguments bad if n is not above zero.
func positive[N ~int | ~int64](a *args, n N) N {
	if n <= 0 {
		a.bad = true
	}
	return n
}
