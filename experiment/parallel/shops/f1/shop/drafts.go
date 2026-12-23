package shop

import (
	"fmt"
	"slices"
)

// The commands on an order while it is a draft. Each gives the shop after it or, with an error, the same that it received. The errors
// are tried in the order in which they are listed.

// newOrder adds a draft with no lines and no code. Its event is OrderMade.
func newOrder(s Shop, c NewOrder) (Shop, []Event) {
	s.Orders = append(slices.Clone(s.Orders), Order{Customer: c.Customer, State: Draft, Code: Code{}, Lines: nil, Parcels: nil})
	return s, []Event{OrderMade{Order: len(s.Orders)}}
}

// addLine adds the line, or adds to the one of that SKU. Errors: noOrder, noProduct, soldByUnit, orderIs if it is not a Draft.
func addLine(s Shop, c AddLine) (Shop, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, err
	}
	p, err := findProduct(s, c.SKU)
	if err != nil {
		return s, err
	}
	if err := checkQuantity(c.SKU, p.Kilo, c.Quantity); err != nil {
		return s, err
	}
	if err := draftCheck(c.Order, o); err != nil {
		return s, err
	}
	o.Lines = slices.Clone(o.Lines)
	if i := draftLine(o, c.SKU); i >= 0 {
		o.Lines[i].Quantity += c.Quantity
	} else {
		o.Lines = append(o.Lines, Line{SKU: c.SKU, Quantity: c.Quantity, Kilo: p.Kilo})
	}
	return withOrder(s, c.Order, o), nil
}

// removeLine takes the line away. Errors: noOrder, orderIs if it is not a Draft, orderHasNo.
func removeLine(s Shop, c RemoveLine) (Shop, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, err
	}
	if err := draftCheck(c.Order, o); err != nil {
		return s, err
	}
	i := draftLine(o, c.SKU)
	if i < 0 {
		return s, fmt.Errorf(orderHasNo, c.Order, c.SKU)
	}
	o.Lines = slices.Delete(slices.Clone(o.Lines), i, i+1)
	return withOrder(s, c.Order, o), nil
}

// useCode sets the Code of the order to one with only its Name, or to Code{} for none. Errors: noOrder, noCode, orderIs if it is not a
// Draft.
func useCode(s Shop, c UseCode) (Shop, error) {
	o, err := findOrder(s, c.Order)
	if err != nil {
		return s, err
	}
	if _, ok := s.Codes[c.Code]; !ok && c.Code != "" {
		return s, fmt.Errorf(noCode, c.Code)
	}
	if err := draftCheck(c.Order, o); err != nil {
		return s, err
	}
	o.Code = Code{Name: c.Code}
	return withOrder(s, c.Order, o), nil
}

// draftLine gives where in the order the line of that SKU is, or -1.
func draftLine(o Order, sku string) int {
	return slices.IndexFunc(o.Lines, func(l Line) bool { return l.SKU == sku })
}

// draftCheck gives the error orderIs if o, the order n, is not a Draft, and nil if it is.
func draftCheck(n int, o Order) error {
	if o.State != Draft {
		return fmt.Errorf(orderIs, n, o.State)
	}
	return nil
}
