package script

import (
	"fmt"

	"shop/internal/shop"
)

// reports has what each report writes.
var reports = map[string]func(*shop.Shop) []string{
	"sales":     salesReport,
	"margin":    marginReport,
	"value":     valueReport,
	"taxes":     taxesReport,
	"short":     shortReport,
	"customers": customersReport,
}

func readReport(a *args) action {
	report, ok := reports[a.plain()]
	if !ok {
		a.bad = true
	}
	return func(s *shop.Shop) ([]string, error) { return report(s), nil }
}

func salesReport(s *shop.Shop) []string {
	sales := s.Sales()
	var lines []string
	for _, p := range sales.Products {
		lines = append(lines, fmt.Sprintf("%s %s %s", p.SKU, p.Amount(), p.Paid))
	}
	return append(lines, fmt.Sprintf("total %s", sales.Total))
}

func marginReport(s *shop.Shop) []string {
	var lines []string
	for _, p := range s.Sales().Products {
		line := fmt.Sprintf("%s %s sold for %s, cost %s", p.SKU, p.Amount(), p.Net, known(p.Cost))
		if p.Cost != nil {
			line += fmt.Sprintf(", margin %s", p.Net-*p.Cost)
		}
		lines = append(lines, line)
	}
	return lines
}

func valueReport(s *shop.Shop) []string {
	value := s.Value()
	var lines []string
	for _, p := range value.Products {
		lines = append(lines, fmt.Sprintf("%s %s %s", p.SKU, p.Amount(), known(p.Worth)))
	}
	total := fmt.Sprintf("total %s", value.Total)
	if value.Unknown > 0 {
		total += fmt.Sprintf(", without %d", value.Unknown)
	}
	return append(lines, total)
}

func taxesReport(s *shop.Shop) []string {
	var lines []string
	for _, t := range s.Taxes() {
		lines = append(lines, fmt.Sprintf("%s %s %s", t.Rate, t.Net, t.Amount))
	}
	return lines
}

func shortReport(s *shop.Shop) []string {
	var lines []string
	for _, p := range s.Shortages() {
		lines = append(lines, fmt.Sprintf("%s %s free, %s coming, minimum %s",
			p.SKU, p.Unit.Format(p.Free), p.Unit.Format(p.Coming), p.Unit.Format(p.Minimum)))
	}
	return lines
}

func customersReport(s *shop.Shop) []string {
	var lines []string
	for _, a := range s.Accounts() {
		lines = append(lines, fmt.Sprintf("%s %d orders, %d open, %s", a.Customer, a.Orders, a.Open, balance(a.Owes)))
	}
	return lines
}

// known writes an amount that the shop may not know.
func known(m *shop.Money) string {
	if m == nil {
		return "unknown"
	}
	return m.String()
}
