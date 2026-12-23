package shop

import (
	"fmt"
	"slices"
	"strings"
)

// parcel is what an order has in a warehouse, or had there when it left.
type parcel struct {
	from  *warehouse
	lines []line // in the order of those of the order, and never empty
}

func (p parcel) String() string {
	var items []string
	for _, l := range p.lines {
		items = append(items, l.String())
	}
	return fmt.Sprintf("from %s: %s", p.from.name, strings.Join(items, ", "))
}

func (p parcel) reserve() {
	for _, l := range p.lines {
		p.from.change(l.sku, quantity{have: 0, reserved: l.qty})
	}
}

func (p parcel) release() {
	for _, l := range p.lines {
		p.from.change(l.sku, quantity{have: 0, reserved: -l.qty})
	}
}

// leave takes out of the warehouse what was reserved there.
func (p parcel) leave() {
	for _, l := range p.lines {
		p.from.change(l.sku, quantity{have: -l.qty, reserved: -l.qty})
	}
}

// share says how much of a line to take from each warehouse, or false if there is not enough in all of them. It is
// the first that has the whole line free, or else what each has, in order.
func (s *Shop) share(l line) ([]measure, bool) {
	taken := make([]measure, len(s.warehouses))
	for i, w := range s.warehouses {
		if w.stock[l.sku].free() >= l.qty {
			taken[i] = l.qty
			return taken, true
		}
	}
	left := l.qty
	for i, w := range s.warehouses {
		taken[i] = min(w.stock[l.sku].free(), left)
		left -= taken[i]
	}
	return taken, left == 0
}

// pack makes the parcels for those lines, in the order of the warehouses, and changes nothing. No two lines are of
// the same SKU, so what one takes is not what another needs. If there is not enough free, it gives the SKU of the first
// line that lacks it, and else "".
func (s *Shop) pack(lines []line) (parcels []parcel, missing string) {
	parcels = make([]parcel, len(s.warehouses))
	for i, w := range s.warehouses {
		parcels[i] = parcel{from: w, lines: nil}
	}
	for _, l := range lines {
		taken, ok := s.share(l)
		if !ok {
			return nil, l.sku
		}
		for i, qty := range taken {
			if qty > 0 {
				parcels[i].lines = append(parcels[i].lines, line{sku: l.sku, unit: l.unit, qty: qty})
			}
		}
	}
	return slices.DeleteFunc(parcels, func(p parcel) bool { return len(p.lines) == 0 }), ""
}

// send makes those of the order that are to go leave, and writes them.
func (o *order) send(goes func(parcel) bool) string {
	before := len(o.sent)
	var left []parcel
	for _, p := range o.toSend {
		if goes(p) {
			p.leave()
			o.sent = append(o.sent, p)
		} else {
			left = append(left, p)
		}
	}
	o.toSend = left
	o.state = shipped
	if len(left) > 0 {
		o.state = sending
	}
	return o.sentAfter(before)
}

// sentAfter writes the parcels of the order that have left, but for the first n.
func (o *order) sentAfter(n int) string {
	var b strings.Builder
	for i, p := range o.sent[n:] {
		fmt.Fprintf(&b, "parcel %d %v\n", n+i+1, p)
	}
	return b.String()
}

// qtySent says how much of each SKU have left, also those that came back.
func (o *order) qtySent() map[string]measure {
	qty := map[string]measure{}
	for _, p := range o.sent {
		for _, l := range p.lines {
			qty[l.sku] += l.qty
		}
	}
	return qty
}

// linesSent are the lines of the order with only what has left, without those of which nothing has.
func (o *order) linesSent() []line {
	qty := o.qtySent()
	var lines []line
	for _, l := range o.lines {
		if qty[l.sku] > 0 {
			lines = append(lines, line{sku: l.sku, unit: l.unit, qty: qty[l.sku]})
		}
	}
	return lines
}

func (c shipOrder) do(s *Shop) (string, error) {
	o, err := s.findOrderIn(c.order, placed, sending)
	if err != nil {
		return "", err
	}
	return o.send(func(parcel) bool { return true }), nil
}

func (c shipFrom) do(s *Shop) (string, error) {
	if _, err := s.findOrder(c.order); err != nil {
		return "", err
	}
	// The warehouse goes before the state of the order.
	w, err := s.findWarehouse(c.from)
	if err != nil {
		return "", err
	}
	o, err := s.findOrderIn(c.order, placed, sending)
	if err != nil {
		return "", err
	}
	isThere := func(p parcel) bool { return p.from == w }
	if !slices.ContainsFunc(o.toSend, isThere) {
		return "", fmt.Errorf("order %d has nothing in %s", c.order, c.from)
	}
	return o.send(isThere), nil
}
