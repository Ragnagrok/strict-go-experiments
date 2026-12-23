// Package shop has the products of a shop, the orders of its customers, and what each command answers. Its commands are in
// shop.table; quantities are in quantity.go, orders in order.go, those that wait in waiting.go, what they cost, with taxes and
// discounts, in bill.go, what there is of each product in warehouse.go, what leaves in parcel.go, what comes back in return.go,
// and what each customer owes in account.go.
package shop

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

type SKU string

// Money is in cents.
type Money int

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m/100, m%100) }

// times is m * part / all, with a half cent rounded up. None can be negative, and m * part may be more than what an int holds.
func (m Money) times(part, all int) Money {
	hi, lo := bits.Mul64(uint64(m), uint64(part))
	lo, carry := bits.Add64(lo, uint64(all/2), 0)
	cents, _ := bits.Div64(hi+carry, lo, uint64(all))
	return Money(cents)
}

// terms are what an order says of a product, and keeps when it is no longer a draft.
type terms struct {
	name  string
	price Money // of a unit or a kilo, without the tax
	tax   Percent
}

type product struct {
	sku  SKU
	unit Unit
	terms
	bulk map[Qty]Money // the price from that quantity
}

// termsFor has the bulk price of the largest quantity that qty reaches, if there is one.
func (p *product) termsFor(qty Qty) terms {
	t, reached := p.terms, Qty(0)
	for from, price := range p.bulk {
		if from <= qty && from > reached {
			t.price, reached = price, from
		}
	}
	return t
}

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[SKU]*product
	codes      map[SKU]*discountCode
	orders     []*order // the order n is at n-1
	customers  map[string]*customer
	warehouses warehouses
	waiting    []*order // from the one that began to wait first
}

func New() *Shop {
	s := &Shop{products: map[SKU]*product{}, codes: map[SKU]*discountCode{}, customers: map[string]*customer{}}
	s.warehouses.add(mainWarehouse)
	return s
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	shop, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(nil, math.MaxInt) // a line can be of any length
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

func amount(s string) (Money, bool) {
	cents, ok := number(strings.Replace(s, ".", "", 1))
	return Money(cents), ok
}

// price reads an amount above 0.00.
func price(s string) (Money, bool) {
	m, ok := amount(s)
	return m, ok && m > 0
}

// soldBy is an error if there is a product of that SKU, and it is not sold by that unit.
func (s *Shop) soldBy(sku SKU, u Unit) error {
	if p := s.products[sku]; p != nil && p.unit != u {
		return fmt.Errorf("%s is sold by the %v", sku, p.unit)
	}
	return nil
}

// setProduct adds a product, or changes the terms of the one there is.
func (s *Shop) setProduct(sku SKU, u Unit, t terms) {
	if p := s.products[sku]; p != nil {
		p.terms = t
		return
	}
	s.products[sku] = &product{sku: sku, unit: u, terms: t, bulk: map[Qty]Money{}}
}

// allProducts is an error for the first that is not a product.
func (s *Shop) allProducts(skus []SKU) error {
	for _, sku := range skus {
		if s.products[sku] == nil {
			return fmt.Errorf("no product %s", sku)
		}
	}
	return nil
}

// setCode adds a code, or changes the one there is, also for the drafts that use it.
func (s *Shop) setCode(c discountCode) {
	if old := s.codes[c.name]; old != nil {
		*old = c
		return
	}
	s.codes[c.name] = &c
}

// chosenCode is nil for "none", and false if there is no such code.
func (s *Shop) chosenCode(name SKU) (*discountCode, bool) {
	if name == "none" {
		return nil, true
	}
	c, ok := s.codes[name]
	return c, ok
}

// newOrder gives the number of the order it adds.
func (s *Shop) newOrder(customer string) int {
	c := s.customer(customer)
	o := &order{number: len(s.orders) + 1, customer: c, state: Draft}
	s.orders = append(s.orders, o)
	c.orders = append(c.orders, o)
	return o.number
}

func (s *Shop) order(n int) (*order, bool) {
	if n < 1 || n > len(s.orders) {
		return nil, false
	}
	return s.orders[n-1], true
}

func (s *Shop) stockReport() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		b.WriteString(s.warehouses.report(s.products[sku]))
	}
	return b.String()
}

// ordersReport has the orders in this state, or all of them if it is "".
func (s *Shop) ordersReport(state State) string {
	var b strings.Builder
	for _, o := range s.orders {
		if state == "" || o.state == state {
			fmt.Fprintf(&b, "%d %s %s %v\n", o.number, o.customer.name, o.state, o.bill().total)
		}
	}
	return b.String()
}
