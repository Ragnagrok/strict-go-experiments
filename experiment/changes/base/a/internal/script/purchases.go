package script

import (
	"fmt"

	"shop/internal/shop"
)

func readSupplier(a *args) action {
	name := a.name()
	return silent(func(s *shop.Shop) error { return s.AddSupplier(name) })
}

func readBuy(a *args) action {
	supplier, sku, qty, cost, w := a.name(), a.sku(), a.qty(), a.price(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		n, err := s.Buy(supplier, sku, qty, cost, w)
		return []string{fmt.Sprintf("purchase %d", n)}, err
	}
}

func readArrive(a *args) action {
	n := a.purchase()
	if !a.more() {
		return func(s *shop.Shop) ([]string, error) {
			placed, err := s.ArriveAll(n)
			return placedLines(placed), err
		}
	}
	qty := a.qty()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Arrive(n, qty)
		return placedLines(placed), err
	}
}

func readDrop(a *args) action {
	n := a.purchase()
	return silent(func(s *shop.Shop) error { return s.Drop(n) })
}

func readPurchases(a *args) action {
	only := stateOrAny(a, shop.PurchaseStates)
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, p := range s.Purchases() {
			if only == "" || p.State == only {
				lines = append(lines, purchaseLine(p))
			}
		}
		return lines, nil
	}
}

func purchaseLine(p shop.PurchaseSummary) string {
	line := fmt.Sprintf("%d %s %s %s at %s", p.Number, p.Supplier, p.State, p.Asked, p.Cost)
	if p.State == shop.Arriving {
		line += fmt.Sprintf(" (%s arrived)", p.Arrived.Amount())
	}
	return line
}
