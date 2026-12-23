package shop

import (
	"fmt"
	"slices"
	"strings"
)

type state string

const (
	draft     state = "draft"
	waiting   state = "waiting" // to be placed, when there is enough
	placed    state = "placed"
	sending   state = "sending" // a part has left, and a part has not
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

var states = []state{draft, waiting, placed, sending, shipped, cancelled}

type order struct {
	number   int
	customer *customer
	state    state
	lines    []line              // in the order they were added, one for each SKU
	code     string              // noCode if it has none
	fixed    bill                // what it costs since it left being a draft; see billOf
	toSend   []parcel            // what is reserved for it, one for each warehouse that has some, in their order
	sent     []parcel            // the parcel n is at n-1
	returns  map[string]returned // by SKU, only of those with returns
}

type line struct {
	sku  string
	unit unit
	qty  measure
}

func (l line) String() string { return l.unit.write(l.qty) + " " + l.sku }

func (o *order) lineOf(sku string) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

func (o *order) errState() error { return fmt.Errorf("order %d is %s", o.number, o.state) }

func (o *order) errNo(sku string) error { return fmt.Errorf("order %d has no %s", o.number, sku) }

// owed is what the customer has to pay for the order, less what was given back.
func (o *order) owed() money {
	if !slices.Contains([]state{waiting, placed, sending, shipped}, o.state) {
		return 0
	}
	return o.fixed.total() - o.refunded()
}

func (s *Shop) findOrder(n int) (*order, error) {
	if n < 1 || n > len(s.orders) {
		return nil, fmt.Errorf("no order %d", n)
	}
	return s.orders[n-1], nil
}

// findOrderIn is findOrder, with an error if the order is in none of those states.
func (s *Shop) findOrderIn(n int, in ...state) (*order, error) {
	o, err := s.findOrder(n)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(in, o.state) {
		return nil, o.errState()
	}
	return o, nil
}

// leaveDraft fixes what a draft costs, and gives it its new state.
func (s *Shop) leaveDraft(o *order, to state) {
	o.fixed = s.billToday(o)
	o.state = to
}

func (c newOrder) do(s *Shop) (string, error) {
	who := s.customerNamed(c.customer)
	o := &order{
		number:   len(s.orders) + 1,
		customer: who,
		state:    draft,
		lines:    nil,
		code:     noCode,
		fixed:    bill{},
		toSend:   nil,
		sent:     nil,
		returns:  map[string]returned{},
	}
	who.orders = append(who.orders, o)
	s.orders = append(s.orders, o)
	return fmt.Sprintf("order %d\n", o.number), nil
}

func (c addLine) do(s *Shop) (string, error) {
	o, err := s.findOrder(c.order)
	if err != nil {
		return "", err
	}
	// The product and how it is sold go before the state of the order.
	p, err := s.findProduct(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.unit.check(c.sku, c.qty); err != nil {
		return "", err
	}
	if o.state != draft {
		return "", o.errState()
	}
	if i := o.lineOf(c.sku); i >= 0 {
		o.lines[i].qty += c.qty
	} else {
		o.lines = append(o.lines, line{sku: c.sku, unit: p.unit, qty: c.qty})
	}
	return "", nil
}

func (c removeLine) do(s *Shop) (string, error) {
	o, err := s.findOrderIn(c.order, draft)
	if err != nil {
		return "", err
	}
	i := o.lineOf(c.sku)
	if i < 0 {
		return "", o.errNo(c.sku)
	}
	o.lines = slices.Delete(o.lines, i, i+1)
	return "", nil
}

func (c cancelOrder) do(s *Shop) (string, error) {
	o, err := s.findOrderIn(c.order, draft, waiting, placed, sending)
	if err != nil {
		return "", err
	}
	if len(o.returns) > 0 {
		return "", fmt.Errorf("order %d has returns", c.order)
	}
	s.cancel(o)
	return s.placeWaiting(), nil
}

// cancel is of an order that is not shipped nor cancelled.
func (s *Shop) cancel(o *order) {
	for _, p := range o.toSend {
		p.release()
	}
	o.toSend = nil
	switch o.state {
	case draft:
		s.leaveDraft(o, cancelled)
	case waiting:
		s.stopWaiting(o)
		o.state = cancelled
	case sending:
		o.lines = o.linesSent()
		o.fixed = o.fixed.withOnly(o.lines)
		o.state = shipped
	default:
		o.state = cancelled
	}
}

func (c showOrder) do(s *Shop) (string, error) {
	o, err := s.findOrder(c.order)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("order %d %s: %s\n%v%s%s",
		o.number, o.customer.name, o.state, s.billOf(o), o.sentAfter(0), o.writeReturns()), nil
}

func (c listOrders) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, o := range s.orders {
		if c.only == "" || o.state == c.only {
			fmt.Fprintf(&b, "%d %s %s %v\n", o.number, o.customer.name, o.state, s.billOf(o).total())
		}
	}
	return b.String(), nil
}
