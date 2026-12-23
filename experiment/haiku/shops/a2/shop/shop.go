// Package shop has the products of a shop, what there is of each in its warehouses, the orders of its customers, their
// taxes and discounts. Run answers the commands on its input.
package shop

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// state is where an order is.
type state string

const (
	draft     state = "draft"
	placed    state = "placed"
	waiting   state = "waiting"
	sending   state = "sending"
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

// isState says whether a word names a state.
func isState(word string) bool {
	switch state(word) {
	case draft, placed, waiting, sending, shipped, cancelled:
		return true
	}
	return false
}

var errBad = errors.New("bad command")

// product is a product: its name, whether it is sold by the kilo, its price and tax, its bulk prices, and how many of it
// each warehouse has. Quantities (QTY) are in thousandths of a unit: 2.5 is 2500.
type product struct {
	name   string
	kilo   bool           // sold by the kilo: its quantities may have decimals
	price  int            // cents, without the tax
	tax    int            // percent
	bulk   map[int]int    // QTY → cents, from bulk
	onHand map[string]int // warehouse → QTY
}

// unitPrice is what one of the product costs in a line of qty: the bulk price of the largest QTY that qty reaches, or
// else the price.
func (p *product) unitPrice(qty int) int {
	best, price := 0, p.price
	for q, pr := range p.bulk {
		if q <= qty && q > best {
			best, price = q, pr
		}
	}
	return price
}

// line is a line of an order: a SKU, the QTY of it the order has, and where that is reserved.
type line struct {
	sku      string
	qty      int            // QTY
	reserved map[string]int // warehouse → QTY reserved there, that has not left
	returned int            // QTY that has come back
	refunded int            // cents given back for the returned ones
}

// reservedTotal is the QTY of the line that is reserved, in all the warehouses.
func (l *line) reservedTotal() int {
	n := 0
	for _, q := range l.reserved {
		n += q
	}
	return n
}

// priced is what a line costs: the name of its product, the price of one, and the tax percent.
type priced struct {
	name string
	unit int
	rate int
}

// frozen is what an order costs once it has left draft: its lines as they were priced, and the discount of its code.
type frozen struct {
	lines    map[string]priced // by SKU
	discount *discount
}

type order struct {
	customer string
	state    state
	lines    []*line // in the order they were added
	code     string  // the code it uses, "" for none
	frozen   *frozen // set when it leaves draft
	parcels  []parcel
	waitSeq  int // when it began to wait, in the order of the shop's waits; 0 when it does not wait
}

// holds says whether the order has stock reserved for it: it is placed, or sending.
func (o *order) holds() bool {
	return o.state == placed || o.state == sending
}

// release ends the reservations of the order.
func (o *order) release() {
	for _, l := range o.lines {
		l.reserved = nil
	}
}

// Shop is the state of the shop. Each command changes it, and a command that fails leaves it as it was.
type Shop struct {
	products   map[string]*product
	codes      map[string]discount
	warehouses []string       // in the order they were made; MAIN from the start
	orders     []*order       // order n is orders[n-1]
	paid       map[string]int // by customer: cents paid
	limits     map[string]int // by customer: cents they may owe at most; no entry is no limit
	waits      int            // how many times an order has begun to wait
}

// New is a shop with no products, codes or orders, and the warehouse MAIN.
func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		codes:      map[string]discount{},
		warehouses: []string{mainWarehouse},
		paid:       map[string]int{},
		limits:     map[string]int{},
	}
}

// Run answers each line of the input, and writes the answers to out.
func Run(in io.Reader, out io.Writer) error {
	shop, w, input := New(), bufio.NewWriter(out), bufio.NewReader(in)
	for {
		text, readErr := input.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return readErr
		}
		if text != "" {
			answer, err := shop.Do(strings.TrimSuffix(text, "\n"))
			if err != nil {
				answer = fmt.Sprintf("error: %v\n", err)
			}
			w.WriteString(answer)
		}
		if readErr == io.EOF {
			return w.Flush()
		}
	}
}

// Do answers one line: what it writes, or the error that says why it is wrong. A line that is nothing writes nothing.
// After a receive, a return or a cancel, the orders that wait are looked at, and what is placed is written after the rest.
func (s *Shop) Do(text string) (string, error) {
	if rest := strings.TrimLeft(text, " "); rest == "" || rest[0] == '#' {
		return "", nil
	}
	cmd, ok := parse(text)
	if !ok {
		return "", errBad
	}
	switch c := cmd.(type) {
	case Product:
		return "", s.setProduct(c)
	case Bulk:
		return "", s.setBulk(c)
	case Code:
		return "", s.setCode(c)
	case Use:
		return "", s.use(c)
	case Warehouse:
		return "", s.addWarehouse(c.Name)
	case Receive:
		if err := s.receive(c); err != nil {
			return "", err
		}
		return s.placeWaiting(), nil
	case Move:
		return "", s.move(c)
	case Stock:
		return s.stock(), nil
	case NewOrder:
		s.orders = append(s.orders, &order{customer: c.Customer, state: draft})
		return fmt.Sprintf("order %d\n", len(s.orders)), nil
	case Orders:
		return s.listOrders(c.State), nil
	case Show:
		return s.show(c.Order)
	case Add:
		return "", s.add(c)
	case Remove:
		return "", s.remove(c)
	case Place:
		return s.place(c.Order)
	case Ship:
		return s.ship(c.Order, c.Warehouse)
	case Cancel:
		if err := s.cancel(c.Order); err != nil {
			return "", err
		}
		return s.placeWaiting(), nil
	case Return:
		out, err := s.giveBack(c)
		if err != nil {
			return "", err
		}
		return out + s.placeWaiting(), nil
	case Pay:
		return "", s.pay(c)
	case Balance:
		return s.balance(c.Customer)
	case Customers:
		return s.customers(), nil
	case Limit:
		return "", s.setLimit(c)
	}
	panic(fmt.Sprintf("no such command: %T", cmd))
}

// setProduct makes a product, or gives the one there is another name, price and tax. A product keeps how it is sold.
func (s *Shop) setProduct(c Product) error {
	p, ok := s.products[c.SKU]
	if !ok {
		p = &product{onHand: map[string]int{}, kilo: c.Kilo}
		s.products[c.SKU] = p
	} else if p.kilo != c.Kilo {
		if p.kilo {
			return fmt.Errorf("%s is sold by the kilo", c.SKU)
		}
		return fmt.Errorf("%s is sold by the unit", c.SKU)
	}
	p.name, p.price, p.tax = c.Name, c.Price, c.Tax
	return nil
}

func (s *Shop) setBulk(c Bulk) error {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return err
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	if p.bulk == nil {
		p.bulk = map[int]int{}
	}
	p.bulk[c.Qty] = c.Price
	return nil
}

func (s *Shop) setCode(c Code) error {
	for _, sku := range c.SKUs {
		if _, err := s.findProduct(sku); err != nil {
			return err
		}
	}
	s.codes[c.Code] = discount{percent: c.Percent, amount: c.Amount, skus: c.SKUs}
	return nil
}

func (s *Shop) use(c Use) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	if _, ok := s.codes[c.Code]; c.Code != "" && !ok {
		return fmt.Errorf("no code %s", c.Code)
	}
	if err := inState(c.Order, o, draft); err != nil {
		return err
	}
	o.code = c.Code
	return nil
}

func (s *Shop) findProduct(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

// checkUnit is the error when a product is sold by the unit and qty is not whole. The product must be there.
func (s *Shop) checkUnit(sku string, qty int) error {
	if p := s.products[sku]; !p.kilo && qty%1000 != 0 {
		return fmt.Errorf("%s is sold by the unit", sku)
	}
	return nil
}

// qtyText writes a QTY of a product: a whole number, or with its decimals, and " kg" when it is sold by the kilo.
func (s *Shop) qtyText(sku string, qty int) string {
	text := strconv.Itoa(qty / 1000)
	if frac := qty % 1000; frac > 0 {
		text += "." + strings.TrimRight(fmt.Sprintf("%03d", frac), "0")
	}
	if s.products[sku].kilo {
		text += " kg"
	}
	return text
}

func (s *Shop) findOrder(n int) (*order, error) {
	if n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

// inState is the error for an order that is not in the state want.
func inState(n int, o *order, want state) error {
	if o.state != want {
		return fmt.Errorf("order %d is %s", n, o.state)
	}
	return nil
}

func (o *order) lineOf(sku string) int {
	return slices.IndexFunc(o.lines, func(l *line) bool { return l.sku == sku })
}

// pricing is what the lines of an order cost, and its discount: today's while it is a draft, and those of the moment it
// left draft after that. It is in the order of the lines.
func (s *Shop) pricing(o *order) ([]priced, *discount) {
	ps := make([]priced, len(o.lines))
	if o.frozen != nil {
		for i, l := range o.lines {
			ps[i] = o.frozen.lines[l.sku]
		}
		return ps, o.frozen.discount
	}
	for i, l := range o.lines {
		p := s.products[l.sku]
		ps[i] = priced{name: p.name, unit: p.unitPrice(l.qty), rate: p.tax}
	}
	var d *discount
	if o.code != "" {
		c := s.codes[o.code]
		d = &c
	}
	return ps, d
}

// leaveDraft fixes what an order costs as it is today, as it leaves draft.
func (s *Shop) leaveDraft(o *order) {
	ps, d := s.pricing(o)
	f := &frozen{lines: map[string]priced{}, discount: d}
	for i, l := range o.lines {
		f.lines[l.sku] = ps[i]
	}
	o.frozen = f
}

func (s *Shop) add(c Add) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	if _, err := s.findProduct(c.SKU); err != nil {
		return err
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	if err := inState(c.Order, o, draft); err != nil {
		return err
	}
	if i := o.lineOf(c.SKU); i >= 0 {
		o.lines[i].qty += c.Qty
	} else {
		o.lines = append(o.lines, &line{sku: c.SKU, qty: c.Qty})
	}
	return nil
}

func (s *Shop) remove(c Remove) error {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return err
	}
	if err := inState(c.Order, o, draft); err != nil {
		return err
	}
	i := o.lineOf(c.SKU)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

// allocateAll says where each line of an order would be reserved. short is the SKU of the first line that there is not
// enough of, or "" when there is enough of every line.
func (s *Shop) allocateAll(o *order) (plans []map[string]int, short string) {
	plans = make([]map[string]int, len(o.lines))
	for i, l := range o.lines {
		plan, ok := s.allocate(l.sku, l.qty)
		if !ok {
			return nil, l.sku
		}
		plans[i] = plan
	}
	return plans, ""
}

// reserve reserves an order's lines, as allocateAll said, and so places it.
func (s *Shop) reserve(o *order, plans []map[string]int) {
	for i, l := range o.lines {
		l.reserved = plans[i]
	}
	o.state, o.waitSeq = placed, 0
}

// place reserves what an order has. When there is not enough of one of its lines, it waits instead, and nothing is
// reserved for it. The limit of the customer is checked either way.
func (s *Shop) place(n int) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	if err := inState(n, o, draft); err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", n)
	}
	plans, short := s.allocateAll(o)
	if err := s.checkLimit(o); err != nil {
		return "", err
	}
	s.leaveDraft(o)
	if short != "" {
		s.waits++
		o.state, o.waitSeq = waiting, s.waits
		return fmt.Sprintf("order %d waits for %s\n", n, short), nil
	}
	s.reserve(o, plans)
	return "", nil
}

// placeWaiting places the orders that wait, from the one that began to wait first, each one that now has enough of every
// line. It writes "order N placed" for each of them; the others go on waiting.
func (s *Shop) placeWaiting() string {
	var queue []int
	for i, o := range s.orders {
		if o.state == waiting {
			queue = append(queue, i)
		}
	}
	slices.SortFunc(queue, func(a, b int) int {
		return cmp.Compare(s.orders[a].waitSeq, s.orders[b].waitSeq)
	})
	var out strings.Builder
	for _, i := range queue {
		o := s.orders[i]
		plans, short := s.allocateAll(o)
		if short != "" {
			continue
		}
		s.reserve(o, plans)
		fmt.Fprintf(&out, "order %d placed\n", i+1)
	}
	return out.String()
}

// cancel ends an order. A draft, a waiting order or a placed order is cancelled, and its reservations end. A sending
// order is shipped, and keeps only what has left: each line is for that much, and a line that has nothing left goes.
func (s *Shop) cancel(n int) error {
	o, err := s.findOrder(n)
	if err != nil {
		return err
	}
	switch o.state {
	case draft:
		s.leaveDraft(o)
		o.state = cancelled
	case waiting:
		o.state, o.waitSeq = cancelled, 0
	case placed:
		o.release()
		o.state = cancelled
	case sending:
		if o.hasReturns() {
			return fmt.Errorf("order %d has returns", n)
		}
		for _, l := range o.lines {
			l.qty -= l.reservedTotal()
		}
		o.release()
		o.lines = slices.DeleteFunc(o.lines, func(l *line) bool { return l.qty == 0 })
		o.state = shipped
	default:
		return fmt.Errorf("order %d is %s", n, o.state)
	}
	return nil
}

func (s *Shop) show(n int) (string, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return "", err
	}
	b := s.billOf(o)
	var w strings.Builder
	fmt.Fprintf(&w, "order %d %s: %s\n", n, o.customer, o.state)
	for _, l := range b.lines {
		fmt.Fprintf(&w, "  %s x %s %s %s = %s\n", s.qtyText(l.sku, l.qty), l.sku, l.name, money(l.unit), money(l.gross))
	}
	if b.code != "" {
		fmt.Fprintf(&w, "code %s -%s\n", b.code, money(b.discount))
	}
	if b.hasNet() {
		fmt.Fprintf(&w, "net %s\n", money(b.net))
	}
	for _, t := range b.taxes {
		fmt.Fprintf(&w, "tax %d%% %s\n", t.rate, money(t.amount))
	}
	fmt.Fprintf(&w, "total %s\n", money(b.total))
	for i, p := range o.parcels {
		w.WriteString(s.formatParcel(p, i+1))
	}
	w.WriteString(s.returnedLines(o))
	return w.String(), nil
}

// listOrders has a line for each order, or for those in the state only when it is not "".
func (s *Shop) listOrders(only state) string {
	var b strings.Builder
	for i, o := range s.orders {
		if only != "" && o.state != only {
			continue
		}
		fmt.Fprintf(&b, "%d %s %s %s\n", i+1, o.customer, o.state, money(s.billOf(o).total))
	}
	return b.String()
}

// money writes cents as an AMOUNT: 1200.00, 0.05.
func money(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
