// Package shop has the products, the orders, and what each command answers. Its commands are in shop.table.
package shop

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

type SKU string

// label is what a customer sees of a product, which can change, but for its unit.
type label struct {
	name  string
	price Money // of a unit or a kilo, without the tax
	tax   Percent
	unit  Unit
}

type product struct {
	label
	bulk     map[Qty]Money // the price of each, from this quantity on
	count    amounts       // what there is, with what is reserved
	reserved amounts       // by the orders, of what has not left
}

func (p *product) free(w Warehouse) Qty { return p.count[w] - p.reserved[w] }

func (p *product) move(qty Qty, from, to Warehouse) {
	p.count[from] -= qty
	p.count[to] += qty
}

// labelFor is the label in a line of this quantity: its price is that of the largest bulk that it reaches, if any.
func (p *product) labelFor(qty Qty) label {
	l, reached := p.label, Qty(0)
	for from, price := range p.bulk {
		if from <= qty && from > reached {
			l.price, reached = price, from
		}
	}
	return l
}

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	warehouses []Warehouse // in the order they were made
	products   map[SKU]*product
	codes      map[Code]*offer     // an offer never changes: a code given again has another
	orders     []*order            // order n is at n-1
	waiting    []*order            // those in that state, from the one that began to wait first
	accounts   map[string]*account // of each customer, by their name
}

func New() *Shop {
	return &Shop{warehouses: []Warehouse{home}, products: map[SKU]*product{}, codes: map[Code]*offer{}, accounts: map[string]*account{}}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(nil, math.MaxInt) // a line may be of any length
	for lines.Scan() {
		answer, err := shop.Do(lines.Text())
		if err != nil {
			answer = fmt.Sprintf("error: %v\n", err)
		}
		fmt.Fprint(w, answer)
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return w.Flush()
}

func number(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// sellsBy is an error if there is such a product and it is sold by another unit.
func (s *Shop) sellsBy(sku SKU, unit Unit) error {
	if p := s.products[sku]; p != nil && p.unit != unit {
		return fmt.Errorf("%s is sold by the %s", sku, p.unit.name())
	}
	return nil
}

// define makes a product, or gives another label to the one there is.
func (s *Shop) define(sku SKU, l label) {
	p := s.products[sku]
	if p == nil {
		p = &product{bulk: map[Qty]Money{}, count: amounts{}, reserved: amounts{}}
		s.products[sku] = p
	}
	p.label = l
}

// haveAll is an error for the first of these products that there is not.
func (s *Shop) haveAll(skus []SKU) error {
	for _, sku := range skus {
		if s.products[sku] == nil {
			return fmt.Errorf("no product %s", sku)
		}
	}
	return nil
}

func (s *Shop) hasWarehouse(w Warehouse) bool { return slices.Contains(s.warehouses, w) }

func (s *Shop) order(n int) (*order, bool) {
	if n < 1 || n > len(s.orders) {
		return nil, false
	}
	return s.orders[n-1], true
}

// reserve takes for an order all that it has, of which there is enough free.
func (s *Shop) reserve(o *order) {
	for i := range o.lines {
		l := &o.lines[i]
		p := s.products[l.sku]
		l.held = p.split(l.qty, s.warehouses)
		p.reserved.add(l.held)
	}
}

// ship sends what an order has reserved in a warehouse, or anywhere, and has the lines of the parcels.
func (s *Shop) ship(o *order, from Warehouse) string {
	before := len(o.parcels)
	for _, w := range s.warehouses {
		if (from == anywhere || from == w) && o.holdsIn(w) {
			s.send(o, w)
		}
	}
	o.state = Shipped
	if o.holds() {
		o.state = Sending
	}
	var b strings.Builder
	o.writeParcels(&b, before)
	return b.String()
}

// cancel ends the reservations of an order. One of which a part has left stays as an order of that part.
func (s *Shop) cancel(o *order) {
	switch o.state {
	case Draft:
		s.close(o, Cancelled)
	case Sending:
		for i := range o.lines {
			o.lines[i].qty -= o.lines[i].held.total()
		}
		s.release(o)
		o.lines = slices.DeleteFunc(o.lines, func(l line) bool { return l.qty == 0 })
		if o.offer != nil {
			o.offer.apply(o.lines)
		}
		o.state = Shipped
	default:
		s.stopWaiting(o)
		s.release(o)
		o.state = Cancelled
	}
}

// release makes free what an order has reserved.
func (s *Shop) release(o *order) {
	for i := range o.lines {
		l := &o.lines[i]
		s.products[l.sku].reserved.subtract(l.held)
		l.held = nil
	}
}

// close takes an order out of draft: it keeps its offer, and its lines the labels and the discounts, of this moment.
func (s *Shop) close(o *order, state State) {
	o.lines = s.lines(o)
	o.offer = s.codes[o.code]
	o.state = state
}

// lines has those of an order with their labels and discounts: the ones of today if it is a draft, or the ones it kept.
func (s *Shop) lines(o *order) []line {
	if o.state != Draft {
		return o.lines
	}
	lines := slices.Clone(o.lines)
	for i := range lines {
		lines[i].label = s.products[lines[i].sku].labelFor(lines[i].qty)
	}
	if o.code != noCode {
		s.codes[o.code].apply(lines)
	}
	return lines
}

func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		writeStock(&b, string(sku), p.unit, p.count.total(), p.reserved.total())
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if p.count[w] > 0 {
				writeStock(&b, "  "+string(w), p.unit, p.count[w], p.reserved[w])
			}
		}
	}
	return b.String()
}

func writeStock(b *strings.Builder, of string, unit Unit, count, reserved Qty) {
	fmt.Fprintf(b, "%s %s", of, unit.text(count))
	if reserved > 0 {
		fmt.Fprintf(b, " (%s reserved)", unit.text(reserved))
	}
	b.WriteString("\n")
}

func (s *Shop) show(o *order) string {
	var b strings.Builder
	lines := s.lines(o)
	fmt.Fprintf(&b, "order %d %s: %s\n", o.number, o.customer, o.state)
	for _, l := range lines {
		fmt.Fprintf(&b, "  %s x %s %s %s = %s\n", l.unit.text(l.qty), l.sku, l.name, l.price, l.cost())
	}
	sums := billOf(lines)
	if o.code != noCode {
		fmt.Fprintf(&b, "code %s -%s\n", o.code, sums.discount)
	}
	if o.code != noCode || len(sums.taxes) > 0 {
		fmt.Fprintf(&b, "net %s\n", sums.net)
	}
	for _, t := range sums.taxes {
		fmt.Fprintf(&b, "tax %s %s\n", t.rate, t.amount)
	}
	fmt.Fprintf(&b, "total %s\n", sums.total())
	o.writeParcels(&b, 0)
	o.writeReturns(&b)
	return b.String()
}

// list has the orders in this state, or all of them if it is "".
func (s *Shop) list(state State) string {
	var b strings.Builder
	for _, o := range s.orders {
		if state == "" || o.state == state {
			fmt.Fprintf(&b, "%d %s %s %s\n", o.number, o.customer, o.state, billOf(s.lines(o)).total())
		}
	}
	return b.String()
}
