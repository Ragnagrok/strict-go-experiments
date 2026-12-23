package shop

import (
	"fmt"
	"slices"
	"strings"
)

// ship writes the parcels that it sends: `parcel 1 from MAIN: 2 APPLE, 1.25 kg PEAR`. The order is then Sending, or Shipped if
// nothing is left to send. Errors: `no order 7`, `no warehouse SOUTH`, `order 7 is draft` (if it is neither Placed nor Sending),
// `order 7 has nothing in SOUTH`.
func (s *Shop) ship(c Ship) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	from := s.Warehouses
	if c.Warehouse != "" {
		w, err := s.findWarehouse(c.Warehouse)
		if err != nil {
			return "", err
		}
		from = []*Warehouse{w}
	}
	if o.State != Placed && o.State != Sending {
		return "", fmt.Errorf("order %d is %s", o.Number, o.State)
	}
	before := len(o.Parcels)
	o.shipFrom(from)
	if len(o.Parcels) == before {
		// Only with a warehouse named: a Placed or Sending order always has something left to send.
		return "", fmt.Errorf("order %d has nothing in %s", o.Number, c.Warehouse)
	}
	return s.shipText(o, before), nil
}

// shipFrom sends a parcel from each of the warehouses that has something reserved for the order, and sets its state. With
// nothing to send, it changes nothing.
func (o *Order) shipFrom(warehouses []*Warehouse) {
	for _, w := range warehouses {
		var items []Item
		for _, l := range o.Lines {
			q := l.Reserved[w]
			if q == 0 {
				continue
			}
			l.shipFree(w)
			shelf := w.Shelves[l.SKU]
			shelf.There -= q
			w.Shelves[l.SKU] = shelf
			l.Sent += q
			items = append(items, Item{SKU: l.SKU, Qty: q})
		}
		if len(items) == 0 {
			continue
		}
		o.Parcels = append(o.Parcels, Parcel{Warehouse: w.Name, Items: items})
		o.State = Sending
	}
	if o.State == Sending && !slices.ContainsFunc(o.Lines, func(l *Line) bool { return l.Sent < l.Qty }) {
		o.State = Shipped
	}
}

// shipFree ends what the line has reserved in the warehouse.
func (l *Line) shipFree(w *Warehouse) {
	shelf := w.Shelves[l.SKU]
	shelf.Reserved -= l.Reserved[w]
	w.Shelves[l.SKU] = shelf
	delete(l.Reserved, w)
}

// shipText is a line for each parcel of the order, but for the first ones, as many as skip.
func (s *Shop) shipText(o *Order, skip int) string {
	var b strings.Builder
	for i, p := range o.Parcels[skip:] {
		fmt.Fprintf(&b, "parcel %d from %s: ", skip+i+1, p.Warehouse)
		for j, item := range p.Items {
			if j > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s %s", item.Qty.text(s.Products[item.SKU].Kilo), item.SKU)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// cancel writes nothing, and does not look at the orders that wait. A draft gets its terms fixed; one that was Waiting leaves
// s.Waiting; what was reserved no longer is. The order is then Cancelled; but one that was Sending is Shipped, and its lines are
// only what was sent, with the terms they had. Errors: `no order 7`, `order 7 is shipped` (or cancelled), `order 7 has returns`.
func (s *Shop) cancel(c Cancel) (string, error) {
	o, err := s.findOrder(c.Order)
	if err != nil {
		return "", err
	}
	if o.State == Shipped || o.State == Cancelled {
		return "", fmt.Errorf("order %d is %s", o.Number, o.State)
	}
	if slices.ContainsFunc(o.Lines, func(l *Line) bool { return l.Returned > 0 }) {
		return "", fmt.Errorf("order %d has returns", o.Number)
	}
	switch o.State {
	case Draft:
		s.fixTerms(o)
	case Waiting:
		s.Waiting = slices.DeleteFunc(s.Waiting, func(w *Order) bool { return w == o })
	}
	for _, l := range o.Lines {
		for w := range l.Reserved {
			l.shipFree(w)
		}
	}
	if o.State != Sending {
		o.State = Cancelled
		return "", nil
	}
	o.State = Shipped
	o.Lines = slices.DeleteFunc(o.Lines, func(l *Line) bool { return l.Sent == 0 })
	for _, l := range o.Lines {
		l.Qty = l.Sent
	}
	return "", nil
}
