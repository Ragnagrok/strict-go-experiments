package script

import (
	"fmt"

	"shop/internal/shop"
)

func readSupplier(a *arguments) action {
	name := a.name()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.AddSupplier(name)
	}
}

func readBuy(a *arguments) action {
	supplier, sku, q, cost, w := a.name(), a.sku(), a.quantity(), a.moneyAboveZero(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		n, err := s.Buy(supplier, sku, q, cost, w)
		if err != nil {
			return nil, err
		}
		return []string{fmt.Sprintf("purchase %d", n)}, nil
	}
}

func readArrive(a *arguments) action {
	n := a.purchase()
	arrive := func(s *shop.Shop) ([]shop.OrderNumber, error) { return s.ArriveAll(n) }
	if a.more() {
		q := a.quantity()
		arrive = func(s *shop.Shop) ([]shop.OrderNumber, error) { return s.Arrive(n, q) }
	}
	return func(s *shop.Shop) ([]string, error) {
		placed, err := arrive(s)
		if err != nil {
			return nil, err
		}
		return placedLines(placed), nil
	}
}

func readDrop(a *arguments) action {
	n := a.purchase()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Drop(n)
	}
}

func readPurchases(a *arguments) action {
	if !a.more() {
		return func(s *shop.Shop) ([]string, error) {
			return purchaseLines(s.Purchases()), nil
		}
	}
	state := parsed(a, shop.ParsePurchaseState)
	return func(s *shop.Shop) ([]string, error) {
		var those []shop.PurchaseView
		for _, p := range s.Purchases() {
			if p.State == state {
				those = append(those, p)
			}
		}
		return purchaseLines(those), nil
	}
}

func purchaseLines(purchases []shop.PurchaseView) []string {
	var lines []string
	for _, p := range purchases {
		line := fmt.Sprintf("%d %s %s %s %s at %s",
			p.Number, p.Supplier, p.State, p.Measure.Text(p.Quantity), p.SKU, p.Cost)
		if p.State == shop.PurchaseArriving {
			line += fmt.Sprintf(" (%s arrived)", p.Measure.Text(p.Arrived))
		}
		lines = append(lines, line)
	}
	return lines
}
