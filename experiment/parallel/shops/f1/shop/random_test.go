package shop

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func randomOf(words ...string) string { return words[rand.Intn(len(words))] }

// randomCommand gives a line that is of the form of a command, on few things and, of so many orders, on the last ones, so that many of
// them meet.
func randomCommand(orders int) string {
	sku := func() string { return randomOf("APPLE", "PEN", "TEA") }
	quantity := func() string { return randomOf("1", "1", "2", "2", "3", "7", "20", "0.5", "1.125") }
	amount := func() string { return fmt.Sprintf("%d.%02d", rand.Intn(9), 1+rand.Intn(99)) }
	warehouse := func() string { return randomOf("MAIN", "SOUTH", "EAST") }
	maybe := func(s string) string { return randomOf("", " "+s) }
	order := max(1, orders+1-rand.Intn(5))
	switch rand.Intn(30) {
	case 0:
		return fmt.Sprintf(`product %s "%s x" %s%s%s`, sku(), randomOf("Red", "Blue"), amount(), maybe(randomOf("0%", "10%", "21%")), maybe("kg"))
	case 1:
		return fmt.Sprintf("bulk %s %s %s", sku(), quantity(), amount())
	case 2:
		return fmt.Sprintf("code %s %s%s", randomOf("SPRING", "FIVE"), randomOf("10%", "33%", "100%", amount()), maybe(sku()))
	case 3:
		return "warehouse " + warehouse()
	case 4, 5, 6:
		return fmt.Sprintf("receive %s %s%s", sku(), quantity(), maybe(warehouse()))
	case 7:
		return fmt.Sprintf("move %s %s %s %s", sku(), quantity(), warehouse(), warehouse())
	case 8:
		return "order " + randomOf("Ana", "Bo", `"Cy Paz"`)
	case 9, 10, 11, 12:
		return fmt.Sprintf("add %d %s %s", order, sku(), quantity())
	case 13:
		return fmt.Sprintf("remove %d %s", order, sku())
	case 14:
		return fmt.Sprintf("use %d %s", order, randomOf("SPRING", "FIVE", "none"))
	case 15, 16, 17:
		return fmt.Sprintf("place %d", order)
	case 18, 19:
		return fmt.Sprintf("ship %d%s", order, maybe(warehouse()))
	case 20:
		return fmt.Sprintf("cancel %d", 1+rand.Intn(orders+1))
	case 21, 22, 23, 24, 25, 26, 27, 28:
		return fmt.Sprintf("return %d %s %s%s", order, sku(), quantity(), maybe(warehouse()))
	}
	return randomOf("pay ", "pay ", "limit ") + randomOf("Ana ", "Bo ") + "1" + amount()
}

// randomWrong says what of a shop cannot be, or "". received is how much of each product has arrived with `receive`.
func randomWrong(s Shop, received map[string]Quantity) string {
	reserved, there := map[Location]Quantity{}, map[string]Quantity{}
	var waiting []int
	for i, o := range s.Orders {
		n, kept := i+1, Quantity(0)
		for _, l := range o.Lines {
			var ofLine Quantity
			for w, q := range l.Reserved {
				if q <= 0 {
					return fmt.Sprintf("order %d reserves %d", n, q)
				}
				reserved[Location{SKU: l.SKU, Warehouse: w}] += q
				ofLine += q
			}
			kept += ofLine
			there[l.SKU] -= l.Sent - l.Returned
			placed := o.State == Placed || o.State == Sending || o.State == Shipped
			if placed && ofLine+l.Sent != l.Quantity || !placed && ofLine+l.Sent != 0 {
				return fmt.Sprintf("order %d, %s, has %d reserved and %d sent of %s", n, o.State, ofLine, l.Sent, l.SKU)
			}
			if l.Returned < 0 || l.Returned > l.Sent || l.Refunded < 0 {
				return fmt.Sprintf("order %d has returns %+v", n, l)
			}
		}
		if (o.State == Shipped && kept != 0) || (o.State == Sending && (kept == 0 || len(o.Parcels) == 0)) {
			return fmt.Sprintf("order %d is %s with %d reserved", n, o.State, kept)
		}
		if o.State == Waiting {
			waiting = append(waiting, n)
			if _, _, missing := reserve(s, o.Lines); missing == "" {
				return fmt.Sprintf("order %d waits, and there is enough", n)
			}
		}
		b := bill(priced(s, o))
		total, cost := b.Net, Money(0)
		for _, t := range b.Taxes {
			total += t.Amount
		}
		for _, l := range b.Lines {
			cost += l.Cost
		}
		if total != b.Total || cost-b.Discount != b.Net || b.Net < 0 || b.Discount < 0 {
			return fmt.Sprintf("order %d has the bill %+v", n, b)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(s.Waiting)), waiting) {
		return fmt.Sprintf("%v wait, and the list is %v", waiting, s.Waiting)
	}
	for at, h := range s.Stock {
		if h.Reserved != reserved[at] || h.Reserved > h.There || h.Reserved < 0 {
			return fmt.Sprintf("%v has %+v, and the orders reserve %d", at, h, reserved[at])
		}
		there[at.SKU] -= h.There
	}
	for sku, q := range received {
		if q+there[sku] != 0 {
			return fmt.Sprintf("%d of %s arrived, and it is not all there or sent: %d", q, sku, there[sku])
		}
	}
	return ""
}

// With any commands, what the shop has adds up, no command changes the shop that it receives, nor does one that fails give another,
// and an order that is no longer a draft keeps its prices.
func TestRandomCommands(t *testing.T) {
	seen := map[string]int{}
	for range 200 {
		s, received, script := newShop(), map[string]Quantity{}, ""
		start := []string{"product APPLE Apple 1.50 10% kg", "product PEN Pen 2.05 21%", "product TEA Tea 0.35", "warehouse SOUTH"}
		for i := range 200 {
			line := randomCommand(len(s.Orders))
			if i < len(start) {
				line = start[i]
			}
			script += line + "\n"
			c, err := readCommand(line)
			if err != nil {
				t.Fatalf("%s: %v", line, err)
			}
			before := fmt.Sprintf("%+v", s)
			after, answer, err := runCommand(s, c)
			if now := fmt.Sprintf("%+v", s); now != before {
				t.Fatalf("%s\nthe last one changed what it received:\n%s\n%s", script, before, now)
			}
			name, _, _ := strings.Cut(line, " ")
			if err != nil {
				seen[name+" fails"]++
				if answer != "" || fmt.Sprintf("%+v", after) != before {
					t.Fatalf("%s\nthe last one fails, and changes the shop or says %q", script, answer)
				}
				continue
			}
			seen[name]++
			if r, ok := c.(Receive); ok {
				received[r.SKU] += r.Quantity
			}
			for i, o := range s.Orders {
				now := after.Orders[i]
				if o.State == Draft || o.State == Sending && now.State == Shipped {
					continue
				}
				if x, y := bill(o), bill(now); fmt.Sprintf("%+v", x) != fmt.Sprintf("%+v", y) {
					t.Fatalf("%s\nthe last one changes what order %d costs: %+v, %+v", script, i+1, x, y)
				}
			}
			if wrong := randomWrong(after, received); wrong != "" {
				t.Fatalf("%s\n%s", script, wrong)
			}
			if strings.Contains(answer, " waits for ") {
				seen["waits"]++
			}
			if strings.Contains(answer, " placed\n") {
				seen["placed later"]++
			}
			s = after
		}
	}
	for _, name := range []string{"move", "place", "ship", "cancel", "return", "waits", "placed later", "place fails", "ship fails"} {
		if seen[name] < 20 {
			t.Errorf("%s: only %d times, of %v", name, seen[name], seen)
		}
	}
}
