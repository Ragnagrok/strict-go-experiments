package script

import (
	"fmt"
	"strings"

	"shop/internal/shop"
)

func readOrder(a *arguments) action {
	customer := a.name()
	return func(s *shop.Shop) ([]string, error) {
		return []string{fmt.Sprintf("order %d", s.NewOrder(customer))}, nil
	}
}

func readAdd(a *arguments) action {
	n, sku, q := a.order(), a.sku(), a.quantity()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Add(n, sku, q)
	}
}

func readRemove(a *arguments) action {
	n, sku := a.order(), a.sku()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Remove(n, sku)
	}
}

func readUse(a *arguments) action {
	n, code := a.order(), shop.NoCode
	if !a.none() {
		code = shop.CodeName(a.code())
	}
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Use(n, code)
	}
}

func readPlace(a *arguments) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		placement, err := s.Place(n)
		if err != nil {
			return nil, err
		}
		if placement.Waits {
			return []string{fmt.Sprintf("order %d waits for %s", n, placement.WaitsFor)}, nil
		}
		return nil, nil
	}
}

// placedLines say which of the orders that waited are now placed.
func placedLines(numbers []shop.OrderNumber) []string {
	var lines []string
	for _, n := range numbers {
		lines = append(lines, fmt.Sprintf("order %d placed", n))
	}
	return lines
}

func readShip(a *arguments) action {
	n := a.order()
	if !a.more() {
		return func(s *shop.Shop) ([]string, error) {
			parcels, err := s.Ship(n)
			if err != nil {
				return nil, err
			}
			return parcelLines(parcels), nil
		}
	}
	w := a.warehouse()
	return func(s *shop.Shop) ([]string, error) {
		parcel, err := s.ShipFrom(n, w)
		if err != nil {
			return nil, err
		}
		return parcelLines([]shop.Parcel{parcel}), nil
	}
}

func parcelLines(parcels []shop.Parcel) []string {
	var lines []string
	for _, p := range parcels {
		contents := make([]string, 0, len(p.Contents))
		for _, c := range p.Contents {
			contents = append(contents, contentText(c))
		}
		lines = append(lines, fmt.Sprintf("parcel %d from %s: %s", p.Number, p.From, strings.Join(contents, ", ")))
	}
	return lines
}

func contentText(c shop.Content) string {
	return fmt.Sprintf("%s %s", c.Measure.Text(c.Quantity), c.SKU)
}

func readCancel(a *arguments) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Cancel(n)
		if err != nil {
			return nil, err
		}
		return placedLines(placed), nil
	}
}

func readReturn(a *arguments) action {
	n, sku, q, w := a.order(), a.sku(), a.quantity(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		refund, err := s.Return(n, sku, q, w)
		if err != nil {
			return nil, err
		}
		return append([]string{fmt.Sprintf("refund %s", refund.Amount)}, placedLines(refund.Placed)...), nil
	}
}

func readShow(a *arguments) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		o, err := s.Order(n)
		if err != nil {
			return nil, err
		}
		lines := []string{fmt.Sprintf("order %d %s: %s", o.Number, o.Customer, o.State)}
		lines = append(lines, billLines(o.Bill)...)
		lines = append(lines, parcelLines(o.Parcels)...)
		for _, r := range o.Returns {
			lines = append(lines, fmt.Sprintf("returned %s %s", contentText(r.Returned), r.Refunded))
		}
		return lines, nil
	}
}

func billLines(b shop.Bill) []string {
	var lines, taxes []string
	for _, l := range b.Lines {
		lines = append(lines, fmt.Sprintf("  %s x %s %s %s = %s",
			l.Item.Measure.Text(l.Item.Quantity), l.Item.SKU, l.Item.Name, l.Item.Price, l.Cost))
	}
	if b.Code != shop.NoCode {
		lines = append(lines, fmt.Sprintf("code %s -%s", b.Code, b.Discount))
	}
	for _, r := range b.Rates() {
		if r.Rate != 0 {
			taxes = append(taxes, fmt.Sprintf("tax %s %s", r.Rate, r.Tax))
		}
	}
	if b.Code != shop.NoCode || len(taxes) > 0 {
		lines = append(lines, fmt.Sprintf("net %s", b.Net()))
	}
	lines = append(lines, taxes...)
	return append(lines, fmt.Sprintf("total %s", b.Total()))
}

func readOrders(a *arguments) action {
	if !a.more() {
		return func(s *shop.Shop) ([]string, error) {
			return orderLines(s.Orders()), nil
		}
	}
	state := parsed(a, shop.ParseState)
	return func(s *shop.Shop) ([]string, error) {
		var those []shop.OrderView
		for _, o := range s.Orders() {
			if o.State == state {
				those = append(those, o)
			}
		}
		return orderLines(those), nil
	}
}

func orderLines(orders []shop.OrderView) []string {
	var lines []string
	for _, o := range orders {
		lines = append(lines, fmt.Sprintf("%d %s %s %s", o.Number, o.Customer, o.State, o.Bill.Total()))
	}
	return lines
}
