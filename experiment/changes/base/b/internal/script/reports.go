package script

import (
	"fmt"

	"shop/internal/amount"
	"shop/internal/shop"
)

// reports are what each word after `report` writes.
var reports = map[string]func(s *shop.Shop) []string{
	"sales":     salesLines,
	"margin":    marginLines,
	"value":     valueLines,
	"taxes":     taxLines,
	"short":     shortLines,
	"customers": customerLines,
}

func readReport(a *arguments) action {
	report, ok := reports[a.bare()]
	if !ok {
		a.bad = true
		return func(*shop.Shop) ([]string, error) { return nil, errBadCommand }
	}
	return func(s *shop.Shop) ([]string, error) {
		return report(s), nil
	}
}

func salesLines(s *shop.Shop) []string {
	var lines []string
	var total amount.Money
	for _, sale := range s.Sales() {
		lines = append(lines, fmt.Sprintf("%s %s %s", sale.SKU, sale.Measure.Text(sale.Quantity), sale.Paid))
		total += sale.Paid
	}
	return append(lines, fmt.Sprintf("total %s", total))
}

func marginLines(s *shop.Shop) []string {
	var lines []string
	for _, sale := range s.Sales() {
		line := fmt.Sprintf("%s %s sold for %s, cost ", sale.SKU, sale.Measure.Text(sale.Quantity), sale.Net)
		if sale.Cost.Known {
			cost := sale.Cost.Each.Times(sale.Quantity)
			line += fmt.Sprintf("%s, margin %s", cost, sale.Net-cost)
		} else {
			line += "unknown"
		}
		lines = append(lines, line)
	}
	return lines
}

func valueLines(s *shop.Shop) []string {
	var lines []string
	var total amount.Money
	unknown := 0
	for _, w := range s.Value() {
		value := "unknown"
		if w.Cost.Known {
			worth := w.Cost.Each.Times(w.Quantity)
			total += worth
			value = worth.String()
		} else {
			unknown++
		}
		lines = append(lines, fmt.Sprintf("%s %s %s", w.SKU, w.Measure.Text(w.Quantity), value))
	}
	last := fmt.Sprintf("total %s", total)
	if unknown > 0 {
		last += fmt.Sprintf(", without %d", unknown)
	}
	return append(lines, last)
}

func taxLines(s *shop.Shop) []string {
	var lines []string
	for _, r := range s.Taxes() {
		lines = append(lines, fmt.Sprintf("%s %s %s", r.Rate, r.Net, r.Tax))
	}
	return lines
}

func shortLines(s *shop.Shop) []string {
	var lines []string
	for _, short := range s.Shortages() {
		text := short.Measure.Text
		lines = append(lines, fmt.Sprintf("%s %s free, %s coming, minimum %s",
			short.SKU, text(short.Free), text(short.Coming), text(short.Minimum)))
	}
	return lines
}

func customerLines(s *shop.Shop) []string {
	var lines []string
	for _, c := range s.Accounts() {
		lines = append(lines, fmt.Sprintf("%s %d orders, %d open, %s", c.Customer, c.Orders, c.Open, balanceText(c.Owes)))
	}
	return lines
}
