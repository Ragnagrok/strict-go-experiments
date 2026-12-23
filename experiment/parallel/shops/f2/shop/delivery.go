package shop

import (
	"fmt"
	"slices"
	"strings"
)

// parcelText is the line of the parcel at that index of o.Parcels, with its "\n": "parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN".
// Index 0 is parcel 1.
func (o Order) parcelText(index int) string {
	parcel := o.Parcels[index]
	items := make([]string, 0, len(parcel.Items))
	for _, item := range parcel.Items {
		kilo := slices.ContainsFunc(o.Lines, func(l Line) bool { return l.SKU == item.SKU && l.Kilo })
		items = append(items, item.Qty.text(kilo)+" "+item.SKU)
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", index+1, parcel.From, strings.Join(items, ", "))
}

// placeWaiting looks at the orders of s.Waiting, in order: each that Stock.reserve has enough for is reserved, Placed and out of
// Waiting, with the terms it had and without looking at the limit. Text is a line "order 7 placed" for each, or "".
func (s Shop) placeWaiting() (after Shop, text string) {
	after = s
	var waiting []int
	var lines strings.Builder
	for _, n := range s.Waiting {
		o := after.Orders[n-1]
		stock, reserved, short := after.Stock.reserve(after.Warehouses, o.Lines)
		if short != "" {
			waiting = append(waiting, n)
			continue
		}
		o.State, o.Reserved = Placed, reserved
		after.Stock = stock
		after = after.withOrder(o)
		fmt.Fprintf(&lines, "order %d placed\n", n)
	}
	after.Waiting = waiting
	return after, lines.String()
}

// do fixes the terms of the order and reserves what it has, and writes nothing; or, if there is not enough, makes it Waiting, the last
// of s.Waiting, with nothing reserved, and writes "order 7 waits for APPLE".
// Errors: that of order, that of checkState (Draft), "order 7 is empty", and in both cases, if what the customer owes with this order
// is over their limit, "Ana Paz would owe 30.00, over 20.00".
func (c PlaceOrder) do(s Shop) (Shop, string, error) {
	draft, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	if err := draft.checkState(Draft); err != nil {
		return s, "", err
	}
	if len(draft.Lines) == 0 {
		return s, "", fmt.Errorf("order %d is empty", c.Order)
	}
	o, after, text := s.today(draft), s, ""
	stock, reserved, short := s.Stock.reserve(s.Warehouses, o.Lines)
	if short == "" {
		o.State, o.Reserved = Placed, reserved
		after.Stock = stock
	} else {
		o.State = Waiting
		after.Waiting = slices.Concat(s.Waiting, []int{c.Order})
		text = fmt.Sprintf("order %d waits for %s\n", c.Order, short)
	}
	after = after.withOrder(o)
	if account := s.Accounts[o.Customer]; account.Limited {
		if owes := after.owes(o.Customer); owes > account.Limit {
			return s, "", fmt.Errorf("%s would owe %s, over %s", o.Customer, owes.String(), account.Limit.String())
		}
	}
	return after, text, nil
}

// do sends what is reserved in that warehouse, or a parcel from each that has some, in the order of s.Warehouses. The order is then
// Shipped if nothing is left reserved, or Sending. It writes the parcelText of each new parcel.
// Errors: that of order, that of checkWarehouse (if one is given), that of checkState (Placed, Sending), "order 7 has nothing in SOUTH".
func (c Ship) do(s Shop) (Shop, string, error) {
	before, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	from := s.Warehouses
	if c.Warehouse != "" {
		if err := s.checkWarehouse(c.Warehouse); err != nil {
			return s, "", err
		}
		from = []string{c.Warehouse}
	}
	if err := before.checkState(Placed, Sending); err != nil {
		return s, "", err
	}
	o, gone := before.deliverySend(from)
	if len(gone) == 0 {
		return s, "", fmt.Errorf("order %d has nothing in %s", c.Order, c.Warehouse)
	}
	after := s
	after.Stock = s.Stock.send(gone)
	var text strings.Builder
	for i := len(before.Parcels); i < len(o.Parcels); i++ {
		text.WriteString(o.parcelText(i))
	}
	return after.withOrder(o), text.String(), nil
}

// deliverySend is the order when a parcel has left from each of those warehouses where it has something reserved, and the
// reservations that left.
func (o Order) deliverySend(from []string) (after Order, gone []Reservation) {
	after = o
	after.Parcels = slices.Clone(o.Parcels)
	for _, w := range from {
		var items []Item
		for _, r := range o.Reserved {
			if r.Spot.Warehouse == w {
				items = append(items, Item{SKU: r.Spot.SKU, Qty: r.Qty})
				gone = append(gone, r)
			}
		}
		if len(items) > 0 {
			after.Parcels = append(after.Parcels, Parcel{From: w, Items: items})
		}
	}
	after.Reserved = nil
	for _, r := range o.Reserved {
		if !slices.Contains(from, r.Spot.Warehouse) {
			after.Reserved = append(after.Reserved, r)
		}
	}
	after.State = Sending
	if len(after.Reserved) == 0 {
		after.State = Shipped
	}
	return after, gone
}

// deliverySent is how many of that SKU have left in the parcels of the order.
func (o Order) deliverySent(sku string) Qty {
	var sent Qty
	for _, p := range o.Parcels {
		for _, item := range p.Items {
			if item.SKU == sku {
				sent += item.Qty
			}
		}
	}
	return sent
}

// do ends the order, and then does Shop.placeWaiting, whose text is all that it writes. A draft has its terms fixed and is Cancelled; one
// that waits leaves s.Waiting and is Cancelled; one Placed is released and is Cancelled, all three with the lines they had. One Sending is
// released and is Shipped, each line with what was sent of it, at the same terms, and those of which nothing was sent go away.
// Errors: that of order, that of checkState (Draft, Waiting, Placed, Sending), "order 7 has returns".
func (c Cancel) do(s Shop) (Shop, string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	if err := o.checkState(Draft, Waiting, Placed, Sending); err != nil {
		return s, "", err
	}
	if slices.ContainsFunc(o.Lines, func(l Line) bool { return l.Returned > 0 }) {
		return s, "", fmt.Errorf("order %d has returns", c.Order)
	}
	after := s
	after.Stock = s.Stock.release(o.Reserved)
	after.Waiting = slices.DeleteFunc(slices.Clone(s.Waiting), func(n int) bool { return n == c.Order })
	// today gives as it is an order that is not a draft.
	after, text := after.withOrder(s.today(o).deliveryEnd()).placeWaiting()
	return after, text, nil
}

// deliveryEnd is the order, with its terms fixed, when what has not left is no longer in it: Shipped with what did leave if it was
// Sending, and if not Cancelled with the lines it had.
func (o Order) deliveryEnd() Order {
	after := o
	after.Reserved = nil
	if o.State != Sending {
		after.State = Cancelled
		return after
	}
	after.State, after.Lines = Shipped, nil
	for _, l := range o.Lines {
		if l.Qty = o.deliverySent(l.SKU); l.Qty > 0 {
			after.Lines = append(after.Lines, l)
		}
	}
	return after
}

// do receives it in the warehouse, notes it in Returned and Refunded of the line, and then does Shop.placeWaiting. It writes
// "refund 3.21", which is Order.refund for all returned by now less what was Refunded before, and then the text of placeWaiting.
// Errors: that of order, that of checkWarehouse, that of checkState (Sending, Shipped), "order 7 has no APPLE", that of checkUnit,
// "not enough APPLE was sent" (what is in the parcels less what was Returned before).
func (c Return) do(s Shop) (Shop, string, error) {
	o, err := s.order(c.Order)
	if err != nil {
		return s, "", err
	}
	if err := s.checkWarehouse(c.Warehouse); err != nil {
		return s, "", err
	}
	if err := o.checkState(Sending, Shipped); err != nil {
		return s, "", err
	}
	i := o.line(c.SKU)
	if i < 0 {
		return s, "", fmt.Errorf("order %d has no %s", c.Order, c.SKU)
	}
	line := o.Lines[i]
	if err := checkUnit(c.SKU, line.Kilo, c.Qty); err != nil {
		return s, "", err
	}
	returned := line.Returned + c.Qty
	if returned > o.deliverySent(c.SKU) {
		return s, "", fmt.Errorf("not enough %s was sent", c.SKU)
	}
	refunded := o.refund(i, returned)
	after := s
	after.Stock = s.Stock.receive(Spot{SKU: c.SKU, Warehouse: c.Warehouse}, c.Qty)
	after, text := after.withOrder(o.deliveryReturn(i, returned, refunded)).placeWaiting()
	return after, fmt.Sprintf("refund %s\n", (refunded-line.Refunded).String()) + text, nil
}

// deliveryReturn is the order with that as all that was returned and refunded of the line at that index.
func (o Order) deliveryReturn(line int, returned Qty, refunded Money) Order {
	o.Lines = slices.Clone(o.Lines)
	o.Lines[line].Returned, o.Lines[line].Refunded = returned, refunded
	return o
}
