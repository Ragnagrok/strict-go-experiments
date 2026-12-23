package shop

import (
	"fmt"
	"slices"
)

// What happens to an order from the time it is placed. Each command gives the shop after it and what it says or, with an error, the
// same shop that it received and nothing. The errors are tried in the order in which they are listed.

// placeOrder prices the order and reserves what it has: it is then Placed, and says nothing. If there is not enough, it is Waiting, at the
// end of s.Waiting, with nothing reserved, and says OrderWaits. Errors: noOrder, orderIs if it is not a Draft, orderIsEmpty, and
// OverLimit, which is also for one that would wait.
func placeOrder(s Shop, c PlaceOrder) (Shop, []Event, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, nil, err
	}
	if o.State != Draft {
		return s, nil, fmt.Errorf(orderIs, c.Order, o.State)
	}
	if len(o.Lines) == 0 {
		return s, nil, fmt.Errorf(orderIsEmpty, c.Order)
	}
	o = priced(s, o)
	after, lines, missing := reserve(s, o.Lines)
	var events []Event
	if missing == "" {
		o.State, o.Lines = Placed, lines
	} else {
		o.State = Waiting
		after.Waiting = append(slices.Clone(after.Waiting), c.Order)
		events = []Event{OrderWaits{Order: c.Order, SKU: missing}}
	}
	after = withOrder(after, c.Order, o)
	if err := checkLimit(after, o.Customer); err != nil {
		return s, nil, err
	}
	return after, events, nil
}

// shipOrder sends what is reserved in the warehouse or, with none, in each that has some, in their order. The order is then Shipped if
// nothing is left to send, and Sending if not. It says a ParcelSent for each parcel. Errors: noOrder, noWarehouse, orderIs if it
// is neither Placed nor Sending, orderNothingIn.
func shipOrder(s Shop, c ShipOrder) (Shop, []Event, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, nil, err
	}
	warehouses := s.Warehouses
	if c.Warehouse != "" {
		if err := checkWarehouse(s, c.Warehouse); err != nil {
			return s, nil, err
		}
		warehouses = []string{c.Warehouse}
	}
	if o.State != Placed && o.State != Sending {
		return s, nil, fmt.Errorf(orderIs, c.Order, o.State)
	}
	after, parcels := s, slices.Clone(o.Parcels)
	var events []Event
	for _, w := range warehouses {
		next, lines, items := send(after, o.Lines, w)
		if len(items) == 0 {
			continue
		}
		after, o.Lines = next, lines
		parcel := Parcel{Warehouse: w, Items: items}
		parcels = append(parcels, parcel)
		events = append(events, ParcelSent{Number: len(parcels), Parcel: parcel})
	}
	if c.Warehouse != "" && len(events) == 0 {
		return s, nil, fmt.Errorf(orderNothingIn, c.Order, c.Warehouse)
	}
	o.Parcels, o.State = parcels, orderStateSent(o.Lines)
	return withOrder(after, c.Order, o), events, nil
}

// orderStateSent is the state of an order of which something has left.
func orderStateSent(lines []Line) State {
	if slices.ContainsFunc(lines, func(l Line) bool { return len(l.Reserved) > 0 }) {
		return Sending
	}
	return Shipped
}

// cancelOrder ends the reservations. A Draft is priced and Cancelled; a Waiting one is Cancelled, and no longer in s.Waiting; a Placed one is
// Cancelled, with its lines as they were; one that is Sending is Shipped, and its lines are only what was sent, at the price they had.
// Whoever calls it looks then at the orders that wait. Errors: noOrder, orderIs if it is Shipped or Cancelled, orderHasReturns.
func cancelOrder(s Shop, c CancelOrder) (Shop, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, err
	}
	if o.State == Shipped || o.State == Cancelled {
		return s, fmt.Errorf(orderIs, c.Order, o.State)
	}
	if slices.ContainsFunc(o.Lines, func(l Line) bool { return l.Returned > 0 }) {
		return s, fmt.Errorf(orderHasReturns, c.Order)
	}
	after := s
	switch o.State {
	case Draft:
		o = priced(s, o)
		o.State = Cancelled
	case Waiting:
		after.Waiting = orderWithout(s.Waiting, c.Order)
		o.State = Cancelled
	case Placed:
		after, o.Lines = release(s, o.Lines)
		o.State = Cancelled
	case Sending:
		after, o.Lines = release(s, o.Lines)
		o.Lines = orderOnlySent(o.Lines)
		o.State = Shipped
	}
	return withOrder(after, c.Order, o), nil
}

// orderWithout gives the numbers but for n.
func orderWithout(numbers []int, n int) []int {
	return slices.DeleteFunc(slices.Clone(numbers), func(m int) bool { return m == n })
}

// orderOnlySent gives the lines of which something was sent, for that quantity.
func orderOnlySent(lines []Line) []Line {
	var sent []Line
	for _, l := range lines {
		if l.Sent > 0 {
			l.Quantity = l.Sent
			sent = append(sent, l)
		}
	}
	return sent
}

// returnGoods puts what comes back in the warehouse and says RefundGiven, also of 0. Whoever calls it looks then at the orders that wait.
// Errors: noOrder, noWarehouse, orderIs if it is neither Sending nor Shipped, orderHasNo, soldByUnit, notEnoughSent.
func returnGoods(s Shop, c ReturnGoods) (Shop, []Event, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, nil, err
	}
	if err := checkWarehouse(s, c.Warehouse); err != nil {
		return s, nil, err
	}
	if o.State != Sending && o.State != Shipped {
		return s, nil, fmt.Errorf(orderIs, c.Order, o.State)
	}
	i := slices.IndexFunc(o.Lines, func(l Line) bool { return l.SKU == c.SKU })
	if i < 0 {
		return s, nil, fmt.Errorf(orderHasNo, c.Order, c.SKU)
	}
	line := o.Lines[i]
	if err := checkQuantity(c.SKU, line.Kilo, c.Quantity); err != nil {
		return s, nil, err
	}
	if line.Returned+c.Quantity > line.Sent {
		return s, nil, fmt.Errorf(notEnoughSent, c.SKU)
	}
	returned := line.Returned + c.Quantity
	refunded := refundOf(o, i, returned)
	given := RefundGiven{Amount: refunded - line.Refunded}
	line.Returned, line.Refunded = returned, refunded
	o.Lines = slices.Clone(o.Lines)
	o.Lines[i] = line
	return withOrder(arrive(s, c.SKU, c.Warehouse, c.Quantity), c.Order, o), []Event{given}, nil
}

// placeWaiting looks once at each order of s.Waiting, from the first: one of which there is enough of every line is reserved, Placed and no
// longer in s.Waiting, and says OrderPlaced; the others go on waiting. Prices are not looked at again, nor is the limit.
func placeWaiting(s Shop) (Shop, []Event) {
	after := s
	var events []Event
	for _, n := range s.Waiting {
		o, err := findOrder(after, n)
		if err != nil {
			continue
		}
		next, lines, missing := reserve(after, o.Lines)
		if missing != "" {
			continue
		}
		o.State, o.Lines = Placed, lines
		next.Waiting = orderWithout(next.Waiting, n)
		after = withOrder(next, n, o)
		events = append(events, OrderPlaced{Order: n})
	}
	return after, events
}
