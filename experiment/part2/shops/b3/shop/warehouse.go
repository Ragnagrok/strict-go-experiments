package shop

import (
	"fmt"
	"slices"
	"strings"
)

// mainWarehouse is there from the start.
const mainWarehouse = "MAIN"

// shelf is what a warehouse has of a product.
type shelf struct {
	there    Quantity
	reserved Quantity // of those there
}

func (s shelf) free() Quantity { return s.there - s.reserved }

// arrive is also for what leaves, with a negative quantity.
func (p *product) arrive(warehouse string, qty Quantity) {
	s := p.shelves[warehouse]
	s.there += qty
	p.shelves[warehouse] = s
}

// reserve also ends reservations, with a negative quantity.
func (p *product) reserve(warehouse string, qty Quantity) {
	s := p.shelves[warehouse]
	s.reserved += qty
	p.shelves[warehouse] = s
}

// inAll is what the warehouses have together.
func (p *product) inAll() shelf {
	all := shelf{there: 0, reserved: 0}
	for _, s := range p.shelves {
		all.there += s.there
		all.reserved += s.reserved
	}
	return all
}

// reserve takes the whole line from the first warehouse that has it free, or
// else what each has. There has to be enough in all of them together.
func (l *line) reserve(warehouses []string) {
	whole := slices.IndexFunc(warehouses, func(w string) bool { return l.product.shelves[w].free() >= l.qty })
	if whole >= 0 {
		l.reserveIn(warehouses[whole], l.qty)
		return
	}
	left := l.qty
	for _, w := range warehouses {
		some := min(left, l.product.shelves[w].free())
		l.reserveIn(w, some)
		left -= some
	}
}

func (l *line) reserveIn(warehouse string, qty Quantity) {
	if qty > 0 {
		l.product.reserve(warehouse, qty)
		l.reserved[warehouse] = qty
	}
}

// release ends what is reserved in a warehouse, and says how much it was.
func (l *line) release(warehouse string) Quantity {
	qty := l.reserved[warehouse]
	l.product.reserve(warehouse, -qty)
	delete(l.reserved, warehouse)
	return qty
}

// releaseAll ends what is reserved, and says how much it was.
func (l *line) releaseAll() Quantity {
	sum := Quantity(0)
	for w := range l.reserved {
		sum += l.release(w)
	}
	return sum
}

// parcel is what left a warehouse for an order.
type parcel struct {
	number int // in its order
	from   string
	items  []item // in the order of the lines
}

type item struct {
	sku  string
	sold Measure
	qty  Quantity
}

func (p parcel) String() string {
	var items []string
	for _, i := range p.items {
		items = append(items, fmt.Sprintf("%s %s", i.sold.write(i.qty), i.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s", p.number, p.from, strings.Join(items, ", "))
}

func (o *order) hasReservedIn(warehouse string) bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.reserved[warehouse] > 0 })
}

// send makes a parcel of what is reserved in each of those warehouses that has
// some, and gives the new parcels.
func (o *order) send(warehouses []string) []parcel {
	before := len(o.parcels)
	for _, w := range warehouses {
		if o.hasReservedIn(w) {
			o.parcels = append(o.parcels, parcel{number: len(o.parcels) + 1, from: w, items: o.takeFrom(w)})
		}
	}
	o.state = Shipped
	if slices.ContainsFunc(o.lines, func(l *line) bool { return len(l.reserved) > 0 }) {
		o.state = Sending
	}
	return slices.Clone(o.parcels[before:])
}

func (o *order) takeFrom(warehouse string) []item {
	var items []item
	for _, l := range o.lines {
		if qty := l.release(warehouse); qty > 0 {
			l.product.arrive(warehouse, -qty)
			items = append(items, item{sku: l.product.sku, sold: l.product.sold, qty: qty})
		}
	}
	return items
}

// keepSent leaves in the order only what has left, at the prices agreed.
func (o *order) keepSent() {
	sent := map[string]Quantity{}
	for _, l := range o.lines {
		l.qty -= l.releaseAll()
		sent[l.product.sku] = l.qty
	}
	o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.qty == 0 })
	o.agreed = o.agreed.cutTo(sent)
	o.state = Shipped
}
