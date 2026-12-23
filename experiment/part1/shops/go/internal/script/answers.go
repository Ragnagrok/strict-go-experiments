package script

import (
	"fmt"
	"strings"

	"shop/internal/shop"
)

func newOrderLine(n shop.OrderNumber) string { return fmt.Sprintf("order %d", n) }

func refundLine(m shop.Money) string { return fmt.Sprintf("refund %s", m) }

func waitsLine(n shop.OrderNumber, sku shop.SKU) string {
	return fmt.Sprintf("order %d waits for %s", n, sku)
}

func placedLines(placed []shop.OrderNumber) []string {
	var lines []string
	for _, n := range placed {
		lines = append(lines, fmt.Sprintf("order %d placed", n))
	}
	return lines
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

func summaryLine(o shop.OrderSummary) string {
	return fmt.Sprintf("%d %s %s %s", o.Number, o.Customer, o.State, o.Total)
}

func orderLines(o shop.OrderDetail) []string {
	lines := []string{fmt.Sprintf("order %d %s: %s", o.Number, o.Customer, o.State)}
	lines = append(lines, billLines(o.Bill)...)
	lines = append(lines, parcelLines(o.Parcels)...)
	for _, r := range o.Returns {
		lines = append(lines, fmt.Sprintf("returned %s %s %s", r.Unit.Format(r.Qty), r.SKU, r.Refunded))
	}
	return lines
}

func billLines(b shop.Bill) []string {
	var lines []string
	for _, l := range b.Lines {
		lines = append(lines, fmt.Sprintf("  %s x %s %s %s = %s", l.Unit.Format(l.Qty), l.SKU, l.Name, l.Price, l.Cost))
	}
	if b.Code != "" {
		lines = append(lines, fmt.Sprintf("code %s -%s", b.Code, b.Discount))
	}
	if b.Code != "" || len(b.Taxes) > 0 {
		lines = append(lines, fmt.Sprintf("net %s", b.Net))
	}
	for _, t := range b.Taxes {
		lines = append(lines, fmt.Sprintf("tax %s %s", t.Rate, t.Amount))
	}
	return append(lines, fmt.Sprintf("total %s", b.Total))
}

func parcelLines(parcels []shop.Parcel) []string {
	var lines []string
	for _, p := range parcels {
		var items []string
		for _, i := range p.Items {
			items = append(items, fmt.Sprintf("%s %s", i.Unit.Format(i.Qty), i.SKU))
		}
		lines = append(lines, fmt.Sprintf("parcel %d from %s: %s", p.Number, p.From, strings.Join(items, ", ")))
	}
	return lines
}

func balanceLine(b shop.Balance) string {
	switch {
	case b.Owes > 0:
		return fmt.Sprintf("%s owes %s", b.Customer, b.Owes)
	case b.Owes < 0:
		return fmt.Sprintf("%s is owed %s", b.Customer, -b.Owes)
	default:
		return fmt.Sprintf("%s owes nothing", b.Customer)
	}
}
