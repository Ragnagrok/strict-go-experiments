package shop

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

var (
	randomVerbs = []string{"product", "receive", "order", "add", "remove", "place", "ship", "cancel", "show", "orders", "stock", "bogus", "bulk", "code", "use", "warehouse", "move", "return", "pay", "limit", "balance", "customers"}
	randomArgs  = []string{"A", "B", "A", "B", "1", "2", "3", "1.00", "2.50", `"Ana Paz"`, "10%", "0%", "100%", "none", "0.50", "S", "MAIN", "kg", "waiting"}
	junkArgs    = []string{"x", "C", "0", "0.00", "placed", "draft", "shipped", "cancelled", "sending", "waiting", "5%", "101%", "2.5", "0.000"}
)

// randomQty is a quantity: whole for A, which is sold by the unit, and often with decimals for B, which is
// sold by the kilo.
func randomQty(r *rand.Rand, sku string) string {
	if sku == "A" || r.Intn(2) == 0 {
		return fmt.Sprint(1 + r.Intn(6))
	}
	return fmt.Sprintf("%d.%03d", r.Intn(4), r.Intn(1000))
}

// randomLine is a random command: mostly of the right form, with few SKUs, orders and warehouses, so that
// most of them do something; otherwise any words at all.
func randomLine(r *rand.Rand) string {
	if r.Intn(10) == 0 {
		return randomWords(r)
	}
	sku := []string{"A", "B"}[r.Intn(2)]
	wh := []string{"MAIN", "S", "T"}[r.Intn(3)]
	order := 1 + r.Intn(4)
	qty := randomQty(r, sku)
	switch r.Intn(20) {
	case 0:
		kg := ""
		if sku == "B" {
			kg = " kg"
		}
		return fmt.Sprintf("product %s x %d.00 %d%%%s", sku, 1+r.Intn(3), r.Intn(3)*10, kg)
	case 1:
		return fmt.Sprintf("receive %s %s %s", sku, qty, wh)
	case 2:
		return "warehouse " + wh
	case 3:
		return fmt.Sprintf("move %s %s %s %s", sku, qty, wh, []string{"MAIN", "S", "T"}[r.Intn(3)])
	case 4:
		return fmt.Sprintf("order \"Ana %d\"", order)
	case 5, 6:
		return fmt.Sprintf("add %d %s %s", order, sku, qty)
	case 7:
		return fmt.Sprintf("place %d", order)
	case 8:
		return fmt.Sprintf("ship %d %s", order, wh)
	case 9:
		return fmt.Sprintf("ship %d", order)
	case 10:
		return fmt.Sprintf("cancel %d", order)
	case 11:
		return fmt.Sprintf("code C %d%% %s", 10*(1+r.Intn(9)), sku)
	case 12:
		return fmt.Sprintf("use %d %s", order, []string{"C", "none"}[r.Intn(2)])
	case 13:
		return fmt.Sprintf("bulk %s %s 0.50", sku, qty)
	case 14:
		return fmt.Sprintf("remove %d %s", order, sku)
	case 15:
		return fmt.Sprintf("return %d %s %s %s", order, sku, qty, wh)
	case 16:
		return fmt.Sprintf("pay \"Ana %d\" %d.50", order, r.Intn(5))
	case 17:
		return fmt.Sprintf("limit \"Ana %d\" %s", order, []string{"none", "0.00", "5.00", "20.00"}[r.Intn(4)])
	case 18:
		return []string{"customers", fmt.Sprintf("balance \"Ana %d\"", order)}[r.Intn(2)]
	default:
		return fmt.Sprintf("show %d", order)
	}
}

// randomWords is a line of random words, most of them not a command.
func randomWords(r *rand.Rand) string {
	words := []string{randomVerbs[r.Intn(len(randomVerbs))]}
	for range r.Intn(5) {
		if r.Intn(10) == 0 {
			words = append(words, junkArgs[r.Intn(len(junkArgs))])
		} else {
			words = append(words, randomArgs[r.Intn(len(randomArgs))])
		}
	}
	return strings.Join(words, " ")
}

// spot is a SKU in one warehouse.
type spot struct{ sku, wh string }

// checkShop says whether what the shop holds adds up: in each warehouse, nothing is reserved beyond what
// is in stock, and what is reserved is what the orders hold there. A placed order holds all of its lines,
// and a sending one no more than them. An order that waits holds nothing, and could not be placed now. It
// also says whether each bill does.
func checkShop(t *testing.T, s *Shop, seed int, text string) {
	t.Helper()
	held := map[spot]quantity{}
	for _, o := range s.orders {
		for _, r := range o.returns {
			j := slices.IndexFunc(o.lines, func(l line) bool { return l.sku == r.sku })
			if j < 0 || r.qty < 1 || r.qty > o.lines[j].qty || r.given < 0 {
				t.Fatalf("seed %d after %q: order %v has the return %+v", seed, text, o.customer, r)
			}
		}
		if o.state != sending && o.state != shipped && o.hasReturns() {
			t.Fatalf("seed %d after %q: order %v is %s and has returns", seed, text, o.customer, o.state)
		}
		if o.state == waiting {
			if _, short := s.allocateAll(o.lines); short == "" {
				t.Fatalf("seed %d after %q: order %v waits, though it could be placed", seed, text, o.customer)
			}
		}
		for _, h := range o.holds {
			held[spot{h.sku, h.wh}] += h.qty
			if !slices.Contains(s.warehouses, h.wh) {
				t.Fatalf("seed %d after %q: a hold is in the warehouse %s, which is not there", seed, text, h.wh)
			}
		}
		for _, l := range o.lines {
			n := o.heldFor(l.sku)
			if (o.state == placed && n != l.qty) || (o.state == sending && n > l.qty) {
				t.Fatalf("seed %d after %q: order %v is %s, with %s x %d held", seed, text, o.customer, o.state, l.sku, n)
			}
		}
		if o.state != placed && o.state != sending && len(o.holds) > 0 {
			t.Fatalf("seed %d after %q: order %v is %s and holds %v", seed, text, o.customer, o.state, o.holds)
		}
	}
	for sku, p := range s.products {
		for _, wh := range s.warehouses {
			if p.stock[wh] < 0 || p.reserved[wh] < 0 || p.reserved[wh] > p.stock[wh] || p.reserved[wh] != held[spot{sku, wh}] {
				t.Fatalf("seed %d after %q: %s in %s has stock %d, reserved %d, want reserved %d",
					seed, text, sku, wh, p.stock[wh], p.reserved[wh], held[spot{sku, wh}])
			}
		}
	}
	for _, o := range s.orders {
		b := s.billOf(o)
		sum, taxes := 0, 0
		for _, p := range b.lines {
			if p.off < 0 || p.off > p.gross || p.net != p.gross-p.off {
				t.Fatalf("seed %d after %q: a line of order %v comes to %+v", seed, text, o.customer, p)
			}
			sum += p.net
		}
		for _, tl := range b.taxes {
			taxes += tl.cents
		}
		if b.net != sum || b.total != sum+taxes {
			t.Fatalf("seed %d after %q: order %v has net %d and total %d, want %d and %d",
				seed, text, o.customer, b.net, b.total, sum, sum+taxes)
		}
	}
}

// billPart is what show writes of the bill: its lines, the code, the taxes and the total, without the
// header that says the state, and without the parcels.
func billPart(text string) string {
	var part []string
	for l := range strings.Lines(text) {
		if strings.HasPrefix(l, "parcel ") || strings.HasPrefix(l, "returned ") {
			break
		}
		part = append(part, l)
	}
	if len(part) > 0 {
		part = part[1:]
	}
	return strings.Join(part, "")
}

// TestRandomScripts runs random commands, valid and not, and checks that a failing one changes nothing,
// that what the shop holds always adds up, and that the bill of an order that is placed, sending or waiting
// never changes.
func TestRandomScripts(t *testing.T) {
	for seed := range 300 {
		r := rand.New(rand.NewSource(int64(seed)))
		s := New()
		bills := map[int]string{}
		for range 300 {
			text := randomLine(r)
			before := fmt.Sprint(s.products, s.codes, s.orders, s.warehouses, s.customers)
			_, err := s.Do(text)
			if err != nil && fmt.Sprint(s.products, s.codes, s.orders, s.warehouses, s.customers) != before {
				t.Fatalf("seed %d: %q failed with %v but changed the shop", seed, text, err)
			}
			checkShop(t, s, seed, text)
			for i, o := range s.orders {
				if o.state != placed && o.state != sending && o.state != waiting {
					continue
				}
				now, _ := s.Do(fmt.Sprintf("show %d", i+1))
				bill := billPart(now)
				if prev, ok := bills[i]; ok && prev != bill {
					t.Fatalf("seed %d after %q: order %d bills\n%s\nbefore it billed\n%s", seed, text, i+1, bill, prev)
				}
				bills[i] = bill
			}
		}
	}
}
