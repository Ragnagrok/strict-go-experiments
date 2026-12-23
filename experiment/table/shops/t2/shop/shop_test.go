package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// two products, with 10 apples and 5 pens
const stocked = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 10\nreceive PEN 5\n"

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# order Bo\n  # \"\n", ""},
		{"the example", stocked + "order \"Ana Paz\"\nadd 1 APPLE 2\nadd 1 PEN 1\nplace 1\norder Bo\nshow 1\norders\norders placed\nstock\n",
			"order 1\norder 2\norder 1 Ana Paz: placed\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 5.00\n" +
				"1 Ana Paz placed 5.00\n2 Bo draft 0.00\n1 Ana Paz placed 5.00\nAPPLE 10 (2 reserved)\nPEN 5 (1 reserved)\n"},
		{"stock is in the order of the codes", "product B b 1.00\nproduct A1 b 1.00\nproduct A- b 1.00\nproduct A b 1.00\nstock\n",
			"A 0\nA- 0\nA1 0\nB 0\n"},
		{"a product again keeps its stock", stocked + "product PEN Pen 3.00\nstock\n", "APPLE 10\nPEN 5\n"},
		{"add twice is one line, and remove and add is a last one",
			stocked + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 APPLE 2\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  3 x APPLE Red apple 1.50 = 4.50\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 6.50\n" +
				"order 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 3.50\n"},
		{"errors in their order", stocked + "receive X 1\nadd 1 X 1\nremove 1 X\nplace 1\nship 1\ncancel 1\nshow 1\norder Bo\nadd 1 X 1\n" +
			"remove 1 PEN\nplace 1\nship 1\nadd 1 PEN 5\nplace 1\nadd 1 X 1\nadd 1 PEN 1\nremove 1 X\nplace 1\nship 1\nship 1\ncancel 1\nstock\n",
			"error: no product X\nerror: no order 1\nerror: no order 1\nerror: no order 1\nerror: no order 1\nerror: no order 1\nerror: no order 1\n" +
				"order 1\nerror: no product X\nerror: order 1 has no PEN\nerror: order 1 is empty\nerror: order 1 is draft\n" +
				"error: no product X\nerror: order 1 is placed\nerror: order 1 is placed\nerror: order 1 is placed\n" +
				"parcel 1 from MAIN: 5 PEN\nerror: order 1 is shipped\nerror: order 1 is shipped\nAPPLE 10\nPEN 0\n"},
		{"what is reserved is not free until it is cancelled",
			stocked + "order Bo\nadd 1 PEN 3\nplace 1\norder Cy\nadd 2 PEN 3\nplace 2\nstock\ncancel 1\nstock\ncancel 1\n",
			"order 1\norder 2\norder 2 waits for PEN\nAPPLE 10\nPEN 5 (3 reserved)\norder 2 placed\nAPPLE 10\nPEN 5 (3 reserved)\nerror: order 1 is cancelled\n"},
		{"terms are fixed when it stops being a draft",
			stocked + "order A\nadd 1 PEN 1\nplace 1\norder B\nadd 2 PEN 1\ncancel 2\norder C\nadd 3 PEN 1\nproduct PEN Pen 3.00\ncancel 1\n" +
				"show 1\nshow 2\nshow 3\norders cancelled\n",
			"order 1\norder 2\norder 3\norder 1 A: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n" +
				"order 2 B: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\norder 3 C: draft\n  1 x PEN Pen 3.00 = 3.00\ntotal 3.00\n" +
				"1 A cancelled 2.00\n2 B cancelled 2.00\n"},
		{"large amounts", "product A a 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\norders\n",
			"order 1\n1 Bo draft 19999979980000.02\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestLines(t *testing.T) {
	const bad = "error: bad command\n"
	for _, l := range []string{
		"sell", "Stock", "stock 1", "\"stock\"", "order", "order Bo Paz", "order \"\"", "order \"Bo", "order Bo\"", "order B\"o", "order \"Bo\"x",
		"order \"Bo\"\"Paz\"", "orders sent", "orders \"placed\"", "orders placed placed", "show 0", "show 01", "show 1234567", "show -1", "show \"1\"",
		"product a x 1.00", "product 1A x 1.00", "product \"A\" x 1.00", "product A x 0.00", "product A x 1", "product A x 1.5", "product A x .50",
		"product A x 01.00", "product A x 00.50", "product A x 12345678.00", "product A x 1.000", "product A x \"1.00\"", "product A x", "product A x 1.00 #",
		"receive A 0", "add 1 A", "order\tBo", "stock\t",
	} {
		if got := answers(t, l+"\n"); got != bad {
			t.Errorf("%q answers %q", l, got)
		}
	}
	for l, want := range map[string]string{
		"  order   Bo  ":                       "order 1\n",
		"order \" Bo  Paz \"\norders":          "order 1\n1  Bo  Paz  draft 0.00\n",
		"order #1\norders":                     "order 1\n1 #1 draft 0.00\n",
		"product T-SHIRT2 x 0.05\nstock":       "T-SHIRT2 0\n",
		"product A- x 9999999.99\nstock":       "A- 0\n",
		"show 999999":                          "error: no order 999999\n",
		"order " + strings.Repeat("x", 100000): "order 1\n",
	} {
		if got := answers(t, l); got != want {
			t.Errorf("%.40q answers %q, not %q", l, got, want)
		}
	}
}

// With random commands, what is reserved in each warehouse is always what the orders have there, there is that much, an order waits only while there is not enough for it, what has arrived is
// there or in a parcel and not returned, what is refunded is that part of what its line cost, no one goes over their limit by placing, each order is of what has left and what is to leave, an error changes nothing, and what an order says of its lines
// is the same since it is no longer a draft, but for one that is cancelled when a part has left.
func TestRandomCommands(t *testing.T) {
	skus, places := []string{"A", "B", "C"}, []string{"MAIN", "SOUTH", "EAST"}
	for range 200 {
		s, input, fixed, arrived := New(), []string{}, map[int]string{}, map[SKU]Qty{}
		for range 150 {
			who := []string{"Ana", "Bo"}[rand.Intn(2)]
			from, to := places[rand.Intn(len(places))], places[rand.Intn(len(places))]
			sku, n, qty := skus[rand.Intn(len(skus))], 1+rand.Intn(6), 1+rand.Intn(9)
			q, back, kg := fmt.Sprint(qty), fmt.Sprint(1+qty/3), "" // A is sold by the kilo
			if sku == "A" {
				kg = " kg"
			}
			if sku == "A" || rand.Intn(20) == 0 {
				q, back = fmt.Sprintf("%d.%d", qty, rand.Intn(1000)), fmt.Sprintf("%d.%03d", qty/3, 1+rand.Intn(999))
			}
			commands := []string{
				fmt.Sprintf("product %s n%d %d.00%s", sku, qty, qty, kg), fmt.Sprintf("receive %s %s", sku, q), "order " + who,
				fmt.Sprintf("add %d %s %s", n, sku, q), fmt.Sprintf("add %d %s %s", n, sku, q), fmt.Sprintf("remove %d %s", n, sku),
				fmt.Sprintf("place %d", n), fmt.Sprintf("ship %d", n), fmt.Sprintf("cancel %d", n),
				fmt.Sprintf("product %s n%d 0.%d5 %d%%%s", sku, qty, qty, qty, kg), fmt.Sprintf("bulk %s %s 0.%d3", sku, q, n),
				fmt.Sprintf("code C%d %d%% %s", n%2, qty*10, sku), fmt.Sprintf("code C%d %d.00", n%2, qty),
				fmt.Sprintf("use %d C%d", n, qty%2), fmt.Sprintf("use %d none", n),
				"warehouse " + to, fmt.Sprintf("receive %s %s %s", sku, q, to), fmt.Sprintf("receive %s %s %s", sku, q, to),
				fmt.Sprintf("move %s %s %s %s", sku, q, from, to), fmt.Sprintf("place %d", n), fmt.Sprintf("ship %d %s", n, from),
				fmt.Sprintf("return %d %s %s", n, sku, back), fmt.Sprintf("return %d %s %s %s", n, sku, back, to),
				fmt.Sprintf("pay %s %d.01", who, qty), fmt.Sprintf("limit %s %d.00", who, 5*qty), "limit " + who + " none",
			}
			l := commands[rand.Intn(len(commands))]
			input = append(input, l)
			fail := func(format string, args ...any) {
				t.Helper()
				t.Fatalf("%s:\n%s", fmt.Sprintf(format, args...), strings.Join(input, "\n"))
			}
			before := everything(s)
			_, err := s.Do(l)
			if err != nil && everything(s) != before {
				fail("an error changes the shop")
			}
			if err == nil && strings.HasPrefix(l, "receive ") {
				came, _ := quantity(q)
				arrived[SKU(sku)] += came
			}
			if err == nil && strings.HasPrefix(l, "cancel ") && s.orders[n-1].state == Shipped {
				delete(fixed, n)
			}
			if err == nil && strings.HasPrefix(l, "place ") {
				if c := s.orders[n-1].customer; c.owes() > c.limit {
					fail("%s owes %v, over %v", c.name, c.owes(), c.limit)
				}
			}
			reserved, left := map[*warehouse]map[SKU]Qty{}, map[SKU]Qty{}
			for _, w := range s.warehouses {
				reserved[w] = map[SKU]Qty{}
			}
			for _, o := range s.orders {
				_, says, _ := strings.Cut(o.show(), "\n")
				says, _, _ = strings.Cut(says, "parcel ")
				if was, ok := fixed[o.number]; ok && was != says {
					fail("order %d was\n%s\nand is\n%s", o.number, was, says)
				}
				if o.state != Draft {
					fixed[o.number] = says
				}
				sent, toSend := map[SKU]Qty{}, Qty(0)
				for _, p := range o.parcels {
					for _, it := range p.items {
						sent[it.product.sku] += it.qty
						left[it.product.sku] += it.qty
					}
				}
				charged := o.bill().charged
				for _, l := range o.lines {
					if l.returned > sent[l.product.sku] || l.refunded != charged[l].times(int(l.returned), int(l.qty)) || l.returned == l.qty && l.refunded != charged[l] {
						fail("order %d has %d %s back and %v refunded, of %v", o.number, l.returned, l.product.sku, l.refunded, charged[l])
					}
					left[l.product.sku] -= l.returned
					all := sent[l.product.sku]
					for w, qty := range l.reserved {
						reserved[w][l.product.sku] += qty
						all += qty
						toSend += qty
					}
					if o.state != Draft && o.state != Waiting && o.state != Cancelled && all != l.qty {
						fail("order %d is of %d %s, and has %d", o.number, l.qty, l.product.sku, all)
					}
				}
				if _, short := o.shortOf(s.warehouses); o.state == Waiting && !short {
					fail("order %d waits, and there is enough", o.number)
				}
				if (toSend > 0) != (o.state == Placed || o.state == Sending) || (len(sent) > 0) != (o.state == Sending || o.state == Shipped) {
					fail("order %d is %s, with %d to send, and has sent %v", o.number, o.state, toSend, sent)
				}
			}
			for sku := range s.products {
				for _, w := range s.warehouses {
					if h := w.shelf(sku); h.reserved != reserved[w][sku] || h.free() < 0 {
						fail("%s in %s: %+v, and the orders have %d", sku, w.name, h, reserved[w][sku])
					}
				}
				if all := s.warehouses.total(sku).stock + left[sku]; all != arrived[sku] {
					fail("%s: %d arrived, and there are %d", sku, arrived[sku], all)
				}
			}
		}
	}
}

func everything(s *Shop) string {
	all := s.stockReport() + s.customersReport()
	for _, o := range s.orders {
		all += o.show()
	}
	return all
}
