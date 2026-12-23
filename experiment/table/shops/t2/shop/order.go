package shop

import (
	"fmt"
	"slices"
	"strings"
)

type order struct {
	number   int
	customer *customer
	state    State
	lines    []*line       // in the order they were added, each of another product
	code     *discountCode // nil if it has none
	parcels  []parcel      // those that have left
}

type line struct {
	product  *product
	qty      Qty
	fixed    *terms             // nil while the order is a draft: they are then those of the product
	reserved map[*warehouse]Qty // what is still to leave from each, with no zeros
	returned Qty                // of what left
	refunded Money              // for all the returned
}

func (l *line) terms() terms {
	if l.fixed != nil {
		return *l.fixed
	}
	return l.product.termsFor(l.qty)
}

// cost is without discount nor tax, rounded to the cent.
func (l *line) cost() Money { return l.terms().price.times(int(l.qty), int(one)) }

// release ends what is reserved in a warehouse, and gives how much it was.
func (l *line) release(w *warehouse) Qty {
	qty := l.reserved[w]
	w.shelf(l.product.sku).reserved -= qty
	delete(l.reserved, w)
	return qty
}

// releaseAll does it in all the warehouses.
func (l *line) releaseAll() Qty {
	qty := Qty(0)
	for w := range l.reserved {
		qty += l.release(w)
	}
	return qty
}

// toSend is how much is still to leave.
func (l *line) toSend() Qty {
	qty := Qty(0)
	for _, n := range l.reserved {
		qty += n
	}
	return qty
}

// find is false if there is no line of that SKU.
func (o *order) find(sku SKU) (*line, bool) {
	for _, l := range o.lines {
		if l.product.sku == sku {
			return l, true
		}
	}
	return nil, false
}

func (o *order) add(p *product, qty Qty) {
	if l, ok := o.find(p.sku); ok {
		l.qty += qty
		return
	}
	o.lines = append(o.lines, &line{product: p, qty: qty})
}

// remove is false if there is no line of that SKU.
func (o *order) remove(sku SKU) bool {
	before := len(o.lines)
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.product.sku == sku })
	return len(o.lines) < before
}

// shortOf is the product of the first line of which there is not that much free, and false if there is enough of them all.
func (o *order) shortOf(ws warehouses) (SKU, bool) {
	for _, l := range o.lines {
		if l.qty > ws.total(l.product.sku).free() {
			return l.product.sku, true
		}
	}
	return "", false
}

// reserve places the order, of which there is enough and whose terms are already fixed.
func (o *order) reserve(ws warehouses) {
	for _, l := range o.lines {
		l.reserved = ws.reserve(l.product.sku, l.qty)
	}
	o.state = Placed
}

// reservedIn is whether something of the order is still to leave from one of those.
func (o *order) reservedIn(ws warehouses) bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool {
		return slices.ContainsFunc(ws, func(w *warehouse) bool { return l.reserved[w] > 0 })
	})
}

// ship sends a parcel from each of those that has something reserved, and tells which.
func (o *order) ship(ws warehouses) string {
	var b strings.Builder
	for _, w := range ws {
		if items := o.take(w); len(items) > 0 {
			p := parcel{len(o.parcels) + 1, w.name, items}
			o.parcels = append(o.parcels, p)
			b.WriteString(p.String())
		}
	}
	o.state = Shipped
	if slices.ContainsFunc(o.lines, func(l *line) bool { return l.toSend() > 0 }) {
		o.state = Sending
	}
	return b.String()
}

// take takes out of a warehouse what the order has reserved there.
func (o *order) take(w *warehouse) []item {
	var items []item
	for _, l := range o.lines {
		if qty := l.release(w); qty > 0 {
			w.shelf(l.product.sku).stock -= qty
			items = append(items, item{l.product, qty})
		}
	}
	return items
}

// cancel ends the reservations, of an order with no returns. An order of which a part has left is then of only that part.
func (o *order) cancel() {
	switch o.state {
	case Draft:
		o.fixTerms()
		o.state = Cancelled
	case Waiting, Placed:
		for _, l := range o.lines {
			l.releaseAll()
		}
		o.state = Cancelled
	case Sending:
		for _, l := range o.lines {
			l.qty -= l.releaseAll()
		}
		o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.qty == 0 })
		o.state = Shipped
	}
}

// owed is what its customer has to pay for it, less what was given back.
func (o *order) owed() Money {
	switch o.state {
	case Waiting, Placed, Sending, Shipped:
		return o.bill().total - o.refunded()
	default:
		return 0
	}
}

// fixTerms keeps the names, prices, taxes and code of today, for an order that stops being a draft.
func (o *order) fixTerms() {
	for _, l := range o.lines {
		today := l.terms()
		l.fixed = &today
	}
	if o.code != nil {
		today := *o.code
		o.code = &today
	}
}

func (o *order) show() string {
	var b strings.Builder
	fmt.Fprintf(&b, "order %d %s: %s\n", o.number, o.customer.name, o.state)
	for _, l := range o.lines {
		t := l.terms()
		fmt.Fprintf(&b, "  %s x %s %s %v = %v\n", l.product.unit.write(l.qty), l.product.sku, t.name, t.price, l.cost())
	}
	bill := o.bill()
	if o.code != nil {
		fmt.Fprintf(&b, "code %s -%v\n", o.code.name, bill.taken)
	}
	if o.code != nil || len(bill.taxes) > 0 {
		fmt.Fprintf(&b, "net %v\n", bill.net)
	}
	for _, t := range bill.taxes {
		fmt.Fprintf(&b, "tax %v %v\n", t.rate, t.amount)
	}
	fmt.Fprintf(&b, "total %v\n", bill.total)
	for _, p := range o.parcels {
		b.WriteString(p.String())
	}
	b.WriteString(o.returnsReport())
	return b.String()
}
