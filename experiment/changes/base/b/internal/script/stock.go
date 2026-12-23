package script

import (
	"fmt"

	"shop/internal/shop"
)

func readWarehouse(a *arguments) action {
	w := a.warehouse()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.AddWarehouse(w)
	}
}

func readReceive(a *arguments) action {
	sku, q, w := a.sku(), a.quantity(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Receive(sku, q, w)
		if err != nil {
			return nil, err
		}
		return placedLines(placed), nil
	}
}

func readMove(a *arguments) action {
	sku, q, from, to := a.sku(), a.quantity(), a.warehouse(), a.warehouse()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Move(sku, q, from, to)
	}
}

func readMinimum(a *arguments) action {
	sku := a.sku()
	if a.none() {
		return func(s *shop.Shop) ([]string, error) {
			return nil, s.RemoveMinimum(sku)
		}
	}
	q := a.quantity()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.SetMinimum(sku, q)
	}
}

func readStock(*arguments) action {
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, level := range s.Stock() {
			lines = append(lines, fmt.Sprintf("%s %s", level.SKU, holdingText(level.All, level.Measure)))
			for _, p := range level.Places {
				lines = append(lines, fmt.Sprintf("  %s %s", p.Warehouse, holdingText(p.Holding, level.Measure)))
			}
		}
		return lines, nil
	}
}

func holdingText(h shop.Holding, measure shop.Measure) string {
	count := measure.Text(h.Count)
	if h.Reserved == 0 {
		return count
	}
	return fmt.Sprintf("%s (%s reserved)", count, measure.Text(h.Reserved))
}

func readHistory(a *arguments) action {
	sku := a.sku()
	return func(s *shop.Shop) ([]string, error) {
		history, err := s.History(sku)
		if err != nil {
			return nil, err
		}
		var lines []string
		for _, m := range history.Movements {
			sign := ""
			if m.Quantity > 0 {
				sign = "+"
			}
			lines = append(lines, fmt.Sprintf("%s%s %s %s",
				sign, history.Measure.Text(m.Quantity), m.Warehouse, causeText(m.Cause)))
		}
		return lines, nil
	}
}

func causeText(cause shop.Cause) string {
	switch c := cause.(type) {
	case shop.Received:
		return "receive"
	case shop.Moved:
		return "move"
	case shop.Sent:
		return fmt.Sprintf("ship %d", c.Order)
	case shop.Returned:
		return fmt.Sprintf("return %d", c.Order)
	case shop.Arrived:
		return fmt.Sprintf("arrive %d", c.Purchase)
	default:
		panic(fmt.Sprintf("cause %T", c))
	}
}
