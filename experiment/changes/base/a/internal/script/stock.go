package script

import (
	"fmt"

	"shop/internal/shop"
)

func readWarehouse(a *args) action {
	w := a.warehouse()
	return silent(func(s *shop.Shop) error { return s.AddWarehouse(w) })
}

func readReceive(a *args) action {
	sku, qty, w := a.sku(), a.qty(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Receive(sku, qty, w)
		return placedLines(placed), err
	}
}

func readMove(a *args) action {
	sku, qty, from, to := a.sku(), a.qty(), a.warehouse(), a.warehouse()
	return silent(func(s *shop.Shop) error { return s.Move(sku, qty, from, to) })
}

func readMinimum(a *args) action {
	sku := a.sku()
	var qty shop.Qty
	if !a.skip("none") {
		qty = a.qty()
	}
	return silent(func(s *shop.Shop) error { return s.SetMinimum(sku, qty) })
}

func readStock(*args) action {
	return func(s *shop.Shop) ([]string, error) {
		return stockLines(s.Stock(), s.HasWarehouses()), nil
	}
}

func readHistory(a *args) action {
	sku := a.sku()
	return func(s *shop.Shop) ([]string, error) {
		unit, movements, err := s.History(sku)
		var lines []string
		for _, m := range movements {
			lines = append(lines, movementLine(unit, m))
		}
		return lines, err
	}
}

// stockLines writes each product and, if asked to, its warehouses.
func stockLines(stock []shop.ProductStock, warehouses bool) []string {
	var lines []string
	for _, p := range stock {
		lines = append(lines, fmt.Sprintf("%s %s", p.SKU, level(p.Unit, p.Total)))
		if !warehouses {
			continue
		}
		for _, w := range p.Warehouses {
			lines = append(lines, fmt.Sprintf("  %s %s", w.Warehouse, level(p.Unit, w.Level)))
		}
	}
	return lines
}

func level(u shop.Unit, l shop.Level) string {
	if l.Reserved == 0 {
		return u.Format(l.OnHand)
	}
	return fmt.Sprintf("%s (%s reserved)", u.Format(l.OnHand), u.Format(l.Reserved))
}

func movementLine(u shop.Unit, m shop.Movement) string {
	sign := "" // that of what left is already in the quantity
	if m.Qty > 0 {
		sign = "+"
	}
	return fmt.Sprintf("%s%s %s %s", sign, u.Format(m.Qty), m.Warehouse, m.Cause)
}
