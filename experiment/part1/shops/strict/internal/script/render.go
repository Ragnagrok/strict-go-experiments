package script

import (
	"fmt"
	"strings"

	"shop/internal/amount"
	"shop/internal/shop"
)

// quantityText writes how many there are of a product, with ` kg` if it is sold by the kilo.
func quantityText(q amount.Quantity, measure shop.Measure) string {
	switch measure {
	case shop.ByUnit:
		return q.String()
	case shop.ByKilo:
		return q.String() + " kg"
	default:
		panic(fmt.Sprintf("measure %d", int(measure)))
	}
}

func contentText(c shop.Content) string {
	return fmt.Sprintf("%s %s", quantityText(c.Quantity, c.Measure), c.SKU)
}

func holdingText(h shop.Holding, measure shop.Measure) string {
	count := quantityText(h.Count, measure)
	if h.Reserved == 0 {
		return count
	}
	return fmt.Sprintf("%s (%s reserved)", count, quantityText(h.Reserved, measure))
}

func stockLines(levels []shop.StockLevel) []string {
	var lines []string
	for _, level := range levels {
		lines = append(lines, fmt.Sprintf("%s %s", level.SKU, holdingText(level.All, level.Measure)))
		for _, p := range level.Places {
			lines = append(lines, fmt.Sprintf("  %s %s", p.Warehouse, holdingText(p.Holding, level.Measure)))
		}
	}
	return lines
}

func newOrderLine(n shop.OrderNumber) string {
	return fmt.Sprintf("order %d", n)
}

func waitsLine(n shop.OrderNumber, sku shop.SKU) string {
	return fmt.Sprintf("order %d waits for %s", n, sku)
}

func placedLines(numbers []shop.OrderNumber) []string {
	var lines []string
	for _, n := range numbers {
		lines = append(lines, fmt.Sprintf("order %d placed", n))
	}
	return lines
}

func refundLine(refunded amount.Money) string {
	return fmt.Sprintf("refund %s", refunded)
}

func parcelLine(p shop.Parcel) string {
	contents := make([]string, 0, len(p.Contents))
	for _, c := range p.Contents {
		contents = append(contents, contentText(c))
	}
	return fmt.Sprintf("parcel %d from %s: %s", p.Number, p.From, strings.Join(contents, ", "))
}

func parcelLines(parcels []shop.Parcel) []string {
	var lines []string
	for _, p := range parcels {
		lines = append(lines, parcelLine(p))
	}
	return lines
}

func orderLine(o shop.OrderView) string {
	return fmt.Sprintf("%d %s %s %s", o.Number, o.Customer, o.State, o.Bill.Total())
}

func showLines(o shop.OrderView) []string {
	lines := []string{fmt.Sprintf("order %d %s: %s", o.Number, o.Customer, o.State)}
	lines = append(lines, billLines(o.Bill)...)
	lines = append(lines, parcelLines(o.Parcels)...)
	for _, r := range o.Returns {
		lines = append(lines, fmt.Sprintf("returned %s %s", contentText(r.Returned), r.Refunded))
	}
	return lines
}

func billLines(b shop.Bill) []string {
	var lines []string
	for _, l := range b.Lines {
		lines = append(lines, fmt.Sprintf("  %s x %s %s %s = %s",
			quantityText(l.Item.Quantity, l.Item.Measure), l.Item.SKU, l.Item.Name, l.Item.Price, l.Cost))
	}
	hasCode := b.Code != shop.NoCode
	if hasCode {
		lines = append(lines, fmt.Sprintf("code %s -%s", b.Code, b.Discount))
	}
	if hasCode || len(b.Taxes) > 0 {
		lines = append(lines, fmt.Sprintf("net %s", b.Net))
	}
	for _, t := range b.Taxes {
		lines = append(lines, fmt.Sprintf("tax %s %s", t.Rate, t.Tax))
	}
	return append(lines, fmt.Sprintf("total %s", b.Total()))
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
