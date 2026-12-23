package script

import (
	"fmt"
	"strings"

	"shop/internal/shop"
)

func readOrder(a *args) action {
	customer := a.name()
	return func(s *shop.Shop) ([]string, error) {
		return []string{fmt.Sprintf("order %d", s.NewOrder(customer))}, nil
	}
}

func readAdd(a *args) action {
	n, sku, qty := a.order(), a.sku(), a.qty()
	return silent(func(s *shop.Shop) error { return s.Add(n, sku, qty) })
}

func readRemove(a *args) action {
	n, sku := a.order(), a.sku()
	return silent(func(s *shop.Shop) error { return s.Remove(n, sku) })
}

func readUse(a *args) action {
	n := a.order()
	if a.skip("none") {
		return silent(func(s *shop.Shop) error { return s.UseNoCode(n) })
	}
	code := a.code()
	return silent(func(s *shop.Shop) error { return s.UseCode(n, code) })
}

func readPlace(a *args) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		waitsFor, err := s.Place(n)
		if err != nil || waitsFor == "" {
			return nil, err
		}
		return []string{fmt.Sprintf("order %d waits for %s", n, waitsFor)}, nil
	}
}

func readShip(a *args) action {
	n := a.order()
	if !a.more() {
		return func(s *shop.Shop) ([]string, error) {
			parcels, err := s.Ship(n)
			return parcelLines(parcels), err
		}
	}
	w := a.warehouse()
	return func(s *shop.Shop) ([]string, error) {
		parcel, err := s.ShipFrom(n, w)
		return parcelLines([]shop.Parcel{parcel}), err
	}
}

func readCancel(a *args) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Cancel(n)
		return placedLines(placed), err
	}
}

func readReturn(a *args) action {
	n, sku, qty, w := a.order(), a.sku(), a.qty(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		refund, placed, err := s.Return(n, sku, qty, w)
		return append([]string{fmt.Sprintf("refund %s", refund)}, placedLines(placed)...), err
	}
}

func readShow(a *args) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		o, err := s.Order(n)
		return orderLines(o), err
	}
}

func readOrders(a *args) action {
	only := stateOrAny(a, shop.States)
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, o := range s.Orders() {
			if only == "" || o.State == only {
				lines = append(lines, fmt.Sprintf("%d %s %s %s", o.Number, o.Customer, o.State, o.Total))
			}
		}
		return lines, nil
	}
}

// placedLines writes the orders that were waiting and, after a command of any
// page, no longer are.
func placedLines(placed []shop.OrderNumber) []string {
	var lines []string
	for _, n := range placed {
		lines = append(lines, fmt.Sprintf("order %d placed", n))
	}
	return lines
}

func orderLines(o shop.OrderDetail) []string {
	lines := []string{fmt.Sprintf("order %d %s: %s", o.Number, o.Customer, o.State)}
	lines = append(lines, billLines(o.Bill)...)
	lines = append(lines, parcelLines(o.Parcels)...)
	for _, r := range o.Returns {
		lines = append(lines, fmt.Sprintf("returned %s %s", r.Goods, r.Refunded))
	}
	return lines
}

func billLines(b shop.Bill) []string {
	var lines, taxes []string
	for _, l := range b.Lines {
		lines = append(lines, fmt.Sprintf("  %s x %s %s %s = %s", l.Amount(), l.SKU, l.Name, l.Price, l.Cost))
	}
	for _, t := range b.Taxes {
		if t.Rate > 0 {
			taxes = append(taxes, fmt.Sprintf("tax %s %s", t.Rate, t.Amount))
		}
	}
	if b.Code != "" {
		lines = append(lines, fmt.Sprintf("code %s -%s", b.Code, b.Discount))
	}
	if b.Code != "" || len(taxes) > 0 {
		lines = append(lines, fmt.Sprintf("net %s", b.Net))
	}
	lines = append(lines, taxes...)
	return append(lines, fmt.Sprintf("total %s", b.Total))
}

func parcelLines(parcels []shop.Parcel) []string {
	var lines []string
	for _, p := range parcels {
		var items []string
		for _, goods := range p.Items {
			items = append(items, goods.String())
		}
		lines = append(lines, fmt.Sprintf("parcel %d from %s: %s", p.Number, p.From, strings.Join(items, ", ")))
	}
	return lines
}
