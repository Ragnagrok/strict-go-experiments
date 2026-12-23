package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// What the program writes. Each text has whole lines, with their "\n", and is "" when there is nothing to say.

// String gives it with its two decimals: 1.50, 0.05, -2.00.
func (m Money) String() string {
	if m < 0 {
		return "-" + (-m).String()
	}
	return fmt.Sprintf("%d.%02d", int64(m/100), int64(m%100))
}

// Error gives "Ana Paz would owe 30.00, over 20.00".
func (e OverLimit) Error() string {
	return fmt.Sprintf("%s would owe %v, over %v", e.Customer, e.Owes, e.Limit)
}

// writeQuantity gives 2, or 2.5 kg, with no decimals that say nothing.
func writeQuantity(q Quantity, kilo bool) string {
	text := fmt.Sprintf("%d.%03d", int64(q/1000), int64(q%1000))
	text = strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
	if kilo {
		return text + " kg"
	}
	return text
}

// writeEvents gives a line for each event, in their order.
func writeEvents(events []Event) string {
	var w strings.Builder
	for _, event := range events {
		switch e := event.(type) {
		case OrderMade:
			fmt.Fprintf(&w, "order %d\n", e.Order)
		case ParcelSent:
			w.WriteString(writeParcel(e.Number, e.Parcel))
		case RefundGiven:
			fmt.Fprintf(&w, "refund %v\n", e.Amount)
		case OrderWaits:
			fmt.Fprintf(&w, "order %d waits for %s\n", e.Order, e.SKU)
		case OrderPlaced:
			fmt.Fprintf(&w, "order %d placed\n", e.Order)
		default:
			panic(fmt.Sprintf("no such event: %T", e))
		}
	}
	return w.String()
}

func writeParcel(n int, p Parcel) string {
	var items []string
	for _, i := range p.Items {
		items = append(items, writeQuantity(i.Quantity, i.Kilo)+" "+i.SKU)
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", n, p.Warehouse, strings.Join(items, ", "))
}

// writeStock gives what `stock` writes.
func writeStock(s Shop) string {
	var w strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.Products)) {
		kilo := s.Products[sku].Kilo
		var all Held
		for _, warehouse := range s.Warehouses {
			h := s.Stock[Location{SKU: sku, Warehouse: warehouse}]
			all = Held{There: all.There + h.There, Reserved: all.Reserved + h.Reserved}
		}
		fmt.Fprintf(&w, "%s %s\n", sku, writeHeld(all, kilo))
		if len(s.Warehouses) < 2 {
			continue
		}
		for _, warehouse := range s.Warehouses {
			if h := s.Stock[Location{SKU: sku, Warehouse: warehouse}]; h.There > 0 {
				fmt.Fprintf(&w, "  %s %s\n", warehouse, writeHeld(h, kilo))
			}
		}
	}
	return w.String()
}

func writeHeld(h Held, kilo bool) string {
	if h.Reserved == 0 {
		return writeQuantity(h.There, kilo)
	}
	return fmt.Sprintf("%s (%s reserved)", writeQuantity(h.There, kilo), writeQuantity(h.Reserved, kilo))
}

// writeOrder gives what `show` writes of the order n, which is already priced and whose bill is b: its first line, its lines, code
// (also when it takes 0: "code SPRING -0.00"), net, taxes, total, parcels and returns.
func writeOrder(n int, o Order, b Bill) string {
	var w strings.Builder
	fmt.Fprintf(&w, "order %d %s: %s\n", n, o.Customer, o.State)
	for i, l := range o.Lines {
		fmt.Fprintf(&w, "  %s x %s %s %v = %v\n", writeQuantity(l.Quantity, l.Kilo), l.SKU, l.Name, l.Price, b.Lines[i].Cost)
	}
	if o.Code.Name != "" {
		fmt.Fprintf(&w, "code %s -%v\n", o.Code.Name, b.Discount)
	}
	if o.Code.Name != "" || len(b.Taxes) > 0 {
		fmt.Fprintf(&w, "net %v\n", b.Net)
	}
	for _, t := range b.Taxes {
		fmt.Fprintf(&w, "tax %d%% %v\n", t.Rate, t.Amount)
	}
	fmt.Fprintf(&w, "total %v\n", b.Total)
	for i, p := range o.Parcels {
		w.WriteString(writeParcel(i+1, p))
	}
	for _, l := range o.Lines {
		if l.Returned > 0 {
			fmt.Fprintf(&w, "returned %s %s %v\n", writeQuantity(l.Returned, l.Kilo), l.SKU, l.Refunded)
		}
	}
	return w.String()
}

// writeOrderRow gives the line of `orders` for the order n.
func writeOrderRow(n int, o Order, total Money) string {
	return fmt.Sprintf("%d %s %s %v\n", n, o.Customer, o.State, total)
}

// writeBalance gives the line of `balance`; owes is less than 0 when it is the shop that owes.
func writeBalance(customer string, owes Money) string {
	switch {
	case owes > 0:
		return fmt.Sprintf("%s owes %v\n", customer, owes)
	case owes < 0:
		return fmt.Sprintf("%s is owed %v\n", customer, -owes)
	}
	return customer + " owes nothing\n"
}
