// Package shop has the products, the orders, and what each command answers.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type product struct {
	name  string
	price Money // of a unit or of a kilo
	tax   Percent
	unit  Unit          // never changes
	bulk  map[Qty]Money // the price in place of the other, by the quantity from which it counts
}

// priceFor is the price of a unit or of a kilo in a line with that much.
func (p *product) priceFor(qty Qty) Money {
	price, largest := p.price, Qty(0)
	for from, bulk := range p.bulk {
		if from <= qty && from > largest {
			price, largest = bulk, from
		}
	}
	return price
}

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product  // by SKU; none is ever taken out
	codes      map[string]*code     // by name; none is ever taken out
	orders     []*order             // the order n is at n-1
	customers  map[string]*customer // by name
	warehouses []*warehouse         // in the order they were made
	waiting    []*order             // those in the state Waiting, from the one that began to wait first
}

func New() *Shop {
	return &Shop{
		products:   map[string]*product{},
		codes:      map[string]*code{},
		orders:     nil,
		customers:  map[string]*customer{},
		warehouses: []*warehouse{newWarehouse(firstWarehouse)},
		waiting:    nil,
	}
}

// Run answers each line of the input.
func Run(in io.Reader, out io.Writer) error {
	s, r, w := New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		text, err := r.ReadString('\n') // a Scanner would have a longest line
		if err != nil && err != io.EOF {
			return errors.Join(err, w.Flush())
		}
		// Errors of w stay in it until Flush.
		fmt.Fprint(w, s.answer(strings.TrimSuffix(text, "\n")))
		if err == io.EOF {
			return w.Flush()
		}
	}
}

func (s *Shop) answer(text string) string {
	if isNothing(text) {
		return ""
	}
	c, ok := readCommand(text)
	if !ok {
		return "error: bad command\n"
	}
	answer, err := s.Do(c)
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	return answer
}

// Do gives the lines that answer the command, if any.
func (s *Shop) Do(command Command) (string, error) {
	switch c := command.(type) {
	case SetProduct:
		return "", s.setProduct(c)
	case SetBulk:
		return "", s.setBulk(c)
	case SetCode:
		return "", s.setCode(c)
	case NewWarehouse:
		return "", s.newWarehouse(c)
	case Receive:
		return s.thenPlaceWaiting("", s.receive(c))
	case Move:
		return "", s.move(c)
	case Stock:
		return s.stock(), nil
	case NewOrder:
		return s.newOrder(c), nil
	case Add:
		return "", s.add(c)
	case Remove:
		return "", s.remove(c)
	case Use:
		return "", s.use(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case Cancel:
		return s.thenPlaceWaiting("", s.cancel(c))
	case Return:
		return s.thenPlaceWaiting(s.takeBack(c))
	case Pay:
		return "", s.pay(c)
	case SetLimit:
		return "", s.setLimit(c)
	case Balance:
		return s.balance(c)
	case Customers:
		return s.listCustomers(), nil
	case Show:
		return s.show(c)
	case Orders:
		return s.list(c), nil
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

func (s *Shop) product(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (s *Shop) warehouse(name string) (*warehouse, error) {
	for _, w := range s.warehouses {
		if w.name == name {
			return w, nil
		}
	}
	return nil, fmt.Errorf("no warehouse %s", name)
}

func (s *Shop) order(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

func (s *Shop) customer(name string) (*customer, error) {
	c, ok := s.customers[name]
	if !ok {
		return nil, fmt.Errorf("no customer %s", name)
	}
	return c, nil
}

func (s *Shop) setProduct(c SetProduct) error {
	p, ok := s.products[c.SKU]
	if !ok {
		p = &product{name: "", price: 0, tax: 0, unit: c.Unit, bulk: map[Qty]Money{}}
		s.products[c.SKU] = p
	}
	if p.unit != c.Unit {
		return p.unit.mismatch(c.SKU)
	}
	p.name, p.price, p.tax = c.Name, c.Price, c.Tax
	return nil
}

func (s *Shop) setBulk(c SetBulk) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.unit.allows(c.SKU, c.From); err != nil {
		return err
	}
	p.bulk[c.From] = c.Price
	return nil
}

func (s *Shop) setCode(c SetCode) error {
	for _, sku := range c.SKUs {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	s.codes[c.Code] = &code{name: c.Code, discount: c.Discount, skus: c.SKUs}
	return nil
}

func (s *Shop) newWarehouse(c NewWarehouse) error {
	if _, err := s.warehouse(c.Name); err == nil {
		return fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.warehouses = append(s.warehouses, newWarehouse(c.Name))
	return nil
}

func (s *Shop) receive(c Receive) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return err
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return err
	}
	w.change(c.SKU, amount{stock: c.Qty, reserved: 0})
	return nil
}

func (s *Shop) move(c Move) error {
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	from, err := s.warehouse(c.From)
	if err != nil {
		return err
	}
	to, err := s.warehouse(c.To)
	if err != nil {
		return err
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return err
	}
	if from.has[c.SKU].free() < c.Qty {
		return fmt.Errorf("not enough %s in %s", c.SKU, from.name)
	}
	from.change(c.SKU, amount{stock: -c.Qty, reserved: 0})
	to.change(c.SKU, amount{stock: c.Qty, reserved: 0})
	return nil
}

func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		var all amount
		for _, w := range s.warehouses {
			all = all.plus(w.has[sku])
		}
		unit := s.products[sku].unit
		fmt.Fprintf(&b, "%s %s\n", sku, all.text(unit))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if has := w.has[sku]; has.stock > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w.name, has.text(unit))
			}
		}
	}
	return b.String()
}

func (s *Shop) newOrder(c NewOrder) string {
	by, ok := s.customers[c.Customer]
	if !ok {
		by = &customer{name: c.Customer, orders: nil, paid: 0, limit: nil}
		s.customers[c.Customer] = by
	}
	o := &order{
		n: len(s.orders) + 1, customer: by, state: Draft, lines: nil, code: "",
		sold: bill{}, toSend: nil, parcels: nil, returns: map[string]returned{},
	}
	s.orders, by.orders = append(s.orders, o), append(by.orders, o)
	return fmt.Sprintf("order %d\n", o.n)
}

func (s *Shop) add(c Add) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	p, err := s.product(c.SKU)
	if err != nil {
		return err
	}
	if err := p.unit.allows(c.SKU, c.Qty); err != nil {
		return err
	}
	if err := o.in(Draft); err != nil {
		return err
	}
	o.add(line{sku: c.SKU, qty: c.Qty, unit: p.unit})
	return nil
}

func (s *Shop) remove(c Remove) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if err := o.in(Draft); err != nil {
		return err
	}
	i := o.find(c.SKU)
	if i < 0 {
		return fmt.Errorf("order %d has no %s", o.n, c.SKU)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return nil
}

func (s *Shop) use(c Use) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if _, ok := s.codes[c.Code]; !ok && c.Code != "" {
		return fmt.Errorf("no code %s", c.Code)
	}
	if err := o.in(Draft); err != nil {
		return err
	}
	o.code = c.Code
	return nil
}

func (s *Shop) place(c Place) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	if err := o.in(Draft); err != nil {
		return "", err
	}
	if len(o.lines) == 0 {
		return "", fmt.Errorf("order %d is empty", o.n)
	}
	if err := o.customer.mayOwe(s.bill(o).total); err != nil {
		return "", err
	}
	s.leaveDraft(o, Waiting) // for no time, if there is enough
	if lacks := o.reserve(s.warehouses); lacks != "" {
		s.waiting = append(s.waiting, o)
		return fmt.Sprintf("order %d waits for %s\n", o.n, lacks), nil
	}
	return "", nil
}

// thenPlaceWaiting goes after a command that may leave more of a product free, with what it gave. If it went well, the
// orders that wait and no longer have to are placed, and the answer says which.
func (s *Shop) thenPlaceWaiting(answer string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	var still []*order
	for _, o := range s.waiting {
		if lacks := o.reserve(s.warehouses); lacks != "" {
			still = append(still, o)
			continue
		}
		answer += fmt.Sprintf("order %d placed\n", o.n)
	}
	s.waiting = still
	return answer, nil
}

func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	from := s.warehouses
	if c.Warehouse != "" {
		w, err := s.warehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		from = []*warehouse{w}
	}
	if err := o.in(Placed, Sending); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, w := range from {
		if p, ok := o.send(w); ok {
			b.WriteString(p.String())
		}
	}
	if b.Len() == 0 { // only with a warehouse: there is always something to send in all of them
		return "", fmt.Errorf("order %d has nothing in %s", o.n, c.Warehouse)
	}
	return b.String(), nil
}

func (s *Shop) cancel(c Cancel) error {
	o, err := s.order(c.Order)
	if err != nil {
		return err
	}
	if err := o.in(Draft, Waiting, Placed, Sending); err != nil {
		return err
	}
	if len(o.returns) > 0 {
		return fmt.Errorf("order %d has returns", o.n)
	}
	switch o.state {
	case Draft:
		s.leaveDraft(o, Cancelled)
	case Sending:
		o.release()
		o.sold = o.sold.withOnly(o.sent())
		o.state = Shipped
	case Waiting:
		s.waiting = slices.DeleteFunc(s.waiting, func(w *order) bool { return w == o })
		o.state = Cancelled
	default:
		o.release()
		o.state = Cancelled
	}
	return nil
}

func (s *Shop) takeBack(c Return) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	w, err := s.warehouse(c.Warehouse)
	if err != nil {
		return "", err
	}
	if err := o.in(Sending, Shipped); err != nil {
		return "", err
	}
	refund, err := o.takeBack(c.SKU, c.Qty)
	if err != nil {
		return "", err
	}
	w.change(c.SKU, amount{stock: c.Qty, reserved: 0})
	return fmt.Sprintf("refund %v\n", refund), nil
}

func (s *Shop) pay(c Pay) error {
	by, err := s.customer(c.Customer)
	if err != nil {
		return err
	}
	by.paid += c.Amount
	return nil
}

func (s *Shop) setLimit(c SetLimit) error {
	of, err := s.customer(c.Customer)
	if err != nil {
		return err
	}
	of.limit = c.Most
	return nil
}

func (s *Shop) balance(c Balance) (string, error) {
	of, err := s.customer(c.Customer)
	if err != nil {
		return "", err
	}
	return of.String(), nil
}

func (s *Shop) listCustomers() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		b.WriteString(s.customers[name].String())
	}
	return b.String()
}

// leaveDraft keeps in the order the bill of now, which has its lines and its code from then on.
func (s *Shop) leaveDraft(o *order, to State) {
	o.sold = s.bill(o)
	o.lines, o.code = nil, ""
	o.state = to
}

// bill is that of the products and codes of today in a draft, and the one that was kept in any other order.
func (s *Shop) bill(o *order) bill {
	if o.state != Draft {
		return o.sold
	}
	sales := make([]sale, len(o.lines))
	for i, l := range o.lines {
		p := s.products[l.sku]
		sales[i] = sale{line: l, name: p.name, price: p.priceFor(l.qty), rate: p.tax}
	}
	return newBill(sales, s.codes[o.code])
}

func (s *Shop) show(c Show) (string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return "", err
	}
	return o.show(s.bill(o)), nil
}

func (s *Shop) list(c Orders) string {
	var b strings.Builder
	for _, o := range s.orders {
		if c.Only == "" || o.state == c.Only {
			fmt.Fprintf(&b, "%d %s %s %v\n", o.n, o.customer.name, o.state, s.bill(o).total)
		}
	}
	return b.String()
}
