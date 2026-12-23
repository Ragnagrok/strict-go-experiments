package shop

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// randomLine is often a command of the page, with small numbers so that orders move through their states,
// and now and then a line that is not.
func randomLine(r *rand.Rand) string {
	pick := func(xs ...string) string { return xs[r.IntN(len(xs))] }
	num := func() string { return strconv.Itoa(r.IntN(6)) }
	qty := func() string { return pick("0", "1", "2", "3", "5", "0.5", "1.25", "2.5", "x", "1.0005") }
	sku := func() string { return pick("A", "B", "C-1", "a") }
	wh := func() string { return pick(MainWarehouse, "S", "T", "x") }
	switch r.IntN(33) {
	case 0:
		return strings.Join([]string{"product", sku(), pick("Pen", `"Blue pen"`), pick("0.00", "1.00", "2.50", "x"),
			pick("", "", "0%", "10%", "21%", "100%", "101%", "5"), pick("", "", "kg")}, " ")
	case 1:
		return strings.Join([]string{"receive", sku(), qty(), pick("", "", "MAIN", "S", "T", "x")}, " ")
	case 2:
		return "stock"
	case 3:
		return strings.Join([]string{"order", pick("Ana", `"Bo Li"`)}, " ")
	case 4, 5:
		return strings.Join([]string{"add", num(), sku(), qty()}, " ")
	case 6:
		return strings.Join([]string{"remove", num(), sku()}, " ")
	case 7, 8, 9:
		return strings.Join([]string{pick("place", "cancel", "show"), num()}, " ")
	case 10, 11:
		return strings.Join([]string{"ship", num(), pick("", wh())}, " ")
	case 12:
		return pick("orders", "orders placed", "orders sending", "orders shipped", "orders cancelled", "orders waiting", "orders x")
	case 13:
		return strings.Join([]string{"bulk", sku(), qty(), pick("0.00", "0.50", "1.00", "x")}, " ")
	case 14:
		return strings.Join([]string{"code", pick("A", "B", "SPRING"), pick("0%", "1%", "50%", "100%", "0.50", "0.00", "7"),
			pick("", sku(), sku()+" "+sku(), `"A"`)}, " ")
	case 15:
		return strings.Join([]string{"use", num(), pick("A", "B", "SPRING", "none", `"none"`, "x")}, " ")
	case 16:
		return strings.Join([]string{"warehouse", pick("S", "T", "MAIN", "x")}, " ")
	case 17, 18:
		return strings.Join([]string{"move", sku(), qty(), wh(), wh()}, " ")
	case 26:
		return strings.Join([]string{"return", num(), sku(), qty(), pick("", "", wh())}, " ")
	case 27:
		return strings.Join([]string{"pay", pick("Ana", `"Bo Li"`, "Cy"), pick("0.00", "1.00", "5.50", "x")}, " ")
	case 28:
		return strings.Join([]string{"balance", pick("Ana", `"Bo Li"`, "Cy")}, " ")
	case 29:
		return pick("customers", "customers x")
	case 30:
		return strings.Join([]string{"limit", pick("Ana", `"Bo Li"`, "Cy"), pick("0.00", "5.00", "20.00", "none", "x")}, " ")
	case 31, 32:
		return strings.Join([]string{"receive", sku(), qty()}, " ")
	default:
		return pick("", "#x", "   ", `"`, "stock extra", "add 1 A 1.5", "  stock  ")
	}
}

// dump is everything the state holds, for checking that a failed command changed nothing.
func dump(s *Shop) string {
	var b strings.Builder
	fmt.Fprintf(&b, "warehouses %v\n", s.warehouses)
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		fmt.Fprintf(&b, "%s %s %d %d %v %v %v\n", sku, p.name, p.price, p.tax, p.bulks, p.stock, p.reserved)
	}
	for _, name := range slices.Sorted(maps.Keys(s.codes)) {
		fmt.Fprintf(&b, "code %s %s\n", name, codeText(s.codes[name]))
	}
	for _, name := range slices.Sorted(maps.Keys(s.accounts)) {
		a := s.accounts[name]
		fmt.Fprintf(&b, "customer %s %d %d %v\n", name, a.paid, a.limit, a.limited)
	}
	for _, o := range s.orders {
		fmt.Fprintf(&b, "order %s %d %q %s %v\n", o.customer, o.state, o.code, codeText(o.frozenCode), o.parcels)
		for _, l := range o.lines {
			fmt.Fprintf(&b, " %s %d %s %d %d %v %d %d\n", l.sku, l.qty, l.name, l.price, l.tax, l.alloc, l.returned, l.refunded)
		}
	}
	return b.String()
}

func codeText(d *discount) string {
	if d == nil {
		return "none"
	}
	return fmt.Sprintf("%+v", *d)
}

// checkInvariants: what is reserved is what the orders have reserved and not sent, nothing is reserved beyond what
// there is in its warehouse, each order's lines agree with its state, and the bill of each order adds up.
func checkInvariants(t *testing.T, s *Shop) {
	t.Helper()
	reserved := map[string]map[string]Qty{} // product → warehouse → reserved for orders
	for _, o := range s.orders {
		seen := map[string]bool{}
		for _, l := range o.lines {
			if l.qty < 1 || seen[l.sku] {
				t.Fatalf("order %s has a line %s with %d, or twice", o.customer, l.sku, l.qty)
			}
			seen[l.sku] = true
			for w, q := range l.alloc {
				if q < 1 || !s.hasWarehouse(w) {
					t.Fatalf("order %s: line %s reserves %d in %s", o.customer, l.sku, q, w)
				}
				if reserved[l.sku] == nil {
					reserved[l.sku] = map[string]Qty{}
				}
				reserved[l.sku][w] += q
			}
			switch o.state {
			case Placed:
				if l.reserved() != l.qty {
					t.Fatalf("placed order %s: line %s has %d reserved of %d", o.customer, l.sku, l.reserved(), l.qty)
				}
			case Sending:
				if l.reserved() > l.qty {
					t.Fatalf("sending order %s: line %s has %d reserved of %d", o.customer, l.sku, l.reserved(), l.qty)
				}
			default:
				if l.reserved() != 0 {
					t.Fatalf("%s order %s: line %s has %d reserved", o.state, o.customer, l.sku, l.reserved())
				}
			}
		}
		if (o.state == Placed || o.state == Sending) != o.anyReserved() {
			t.Fatalf("%s order %s: anything reserved is %v", o.state, o.customer, o.anyReserved())
		}
		if o.state == Waiting {
			if _, short := s.allocateLines(o); short == "" {
				t.Fatalf("order %s waits, but every line has enough: %s", o.customer, dump(s))
			}
		}
		checkBill(t, s, o)
	}
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		for _, w := range s.warehouses {
			if p.reserved[w] != reserved[sku][w] || p.reserved[w] < 0 || p.stock[w] < p.reserved[w] {
				t.Fatalf("%s in %s: stock %d, reserved %d, by orders %d", sku, w, p.stock[w], p.reserved[w], reserved[sku][w])
			}
		}
	}
}

func checkBill(t *testing.T, s *Shop, o *order) {
	t.Helper()
	b := s.billOf(o)
	var gross, off Money
	for i, l := range b.lines {
		cost := lineCost(l.price, l.qty)
		if b.off[i] < 0 || b.off[i] > cost {
			t.Fatalf("order %s: line %s takes %d of %d", o.customer, l.sku, b.off[i], cost)
		}
		gross += cost
		off += b.off[i]
	}
	if b.discount != off || b.net != gross-off {
		t.Fatalf("order %s: discount %d, net %d, gross %d", o.customer, b.discount, b.net, gross)
	}
	total := b.net
	for i, tx := range b.taxes {
		if tx.rate <= 0 || (i > 0 && tx.rate <= b.taxes[i-1].rate) {
			t.Fatalf("order %s: taxes %v are not from the lowest rate", o.customer, b.taxes)
		}
		total += tx.amount
	}
	if b.total != total {
		t.Fatalf("order %s: total %d, net and taxes %d", o.customer, b.total, total)
	}
	for i, l := range o.lines {
		if l.returned < 0 || l.returned > l.sent() || l.refunded != roundDivide(b.lineTotal[i], int(l.returned), int(l.qty)) {
			t.Fatalf("order %s: line %s has %d back of %d sent, refunded %d", o.customer, l.sku, l.returned, l.sent(), l.refunded)
		}
		if l.returned > 0 && o.state != Sending && o.state != Shipped {
			t.Fatalf("%s order %s has returns", o.state, o.customer)
		}
	}
}

func TestRandomLinesKeepTheInvariants(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		s := New()
		for range 300 {
			line := randomLine(r)
			before := dump(s)
			answer := s.Answer(line)
			if strings.HasPrefix(answer, "error: ") && dump(s) != before {
				t.Fatalf("after %q, which says %q, the state changed:\n%s", line, answer, before)
			}
			checkInvariants(t, s)
		}
	}
}
