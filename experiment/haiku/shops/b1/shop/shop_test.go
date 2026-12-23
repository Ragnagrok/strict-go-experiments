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

func TestSaysNothing(t *testing.T) {
	var out strings.Builder
	if err := Run(strings.NewReader(""), &out); err != nil || out.String() != "" {
		t.Errorf("says %q, %v", out.String(), err)
	}
}

// setup is the products and stock of the examples of SPEC.md.
const setup = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 10\nreceive PEN 5\n"

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"stock", setup + "stock\n", "APPLE 10\nPEN 5\n"},
		{"empty stock", "stock\n", ""},
		{"comments and blanks", "# a comment\n   # another\n\n   \n", ""},
		{"the example of an order", setup +
			"order \"Ana Paz\"\nadd 1 APPLE 2\nadd 1 PEN 1\nplace 1\nshow 1\norder Bo\norders\n",
			"order 1\norder 1 Ana Paz: placed\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 5.00\n" +
				"order 2\n1 Ana Paz placed 5.00\n2 Bo draft 0.00\n"},
		{"reserved stock", setup + "order A\nadd 1 APPLE 3\nplace 1\nstock\n", "order 1\nAPPLE 10 (3 reserved)\nPEN 5\n"},
		{"ship takes it out", setup + "order A\nadd 1 APPLE 3\nplace 1\nship 1\nstock\n", "order 1\nparcel 1 from MAIN: 3 APPLE\nAPPLE 7\nPEN 5\n"},
		{"cancel frees it", setup + "order A\nadd 1 APPLE 3\nplace 1\ncancel 1\nstock\n", "order 1\nAPPLE 10\nPEN 5\n"},
		{"a product again keeps its stock", setup + "product APPLE Green 0.05\nstock\n", "APPLE 10\nPEN 5\n"},
		{"a draft has today's price, a placed order keeps the price of placing",
			setup + "order A\nadd 1 APPLE 2\nproduct APPLE Green 0.05\nshow 1\nplace 1\nproduct APPLE Red 9.99\norders\nshow 1\n",
			"order 1\norder 1 A: draft\n  2 x APPLE Green 0.05 = 0.10\ntotal 0.10\n" +
				"1 A placed 0.10\norder 1 A: placed\n  2 x APPLE Green 0.05 = 0.10\ntotal 0.10\n"},
		{"a draft cancelled keeps the prices of when it was cancelled",
			setup + "order A\nadd 1 PEN 1\ncancel 1\nproduct PEN Red 7.00\norders\nshow 1\n",
			"order 1\n1 A cancelled 2.00\norder 1 A: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n"},
		{"lines keep the order they were added, and a removed line goes last",
			setup + "order A\nadd 1 PEN 1\nadd 1 APPLE 1\nremove 1 PEN\nadd 1 PEN 2\nshow 1\n",
			"order 1\norder 1 A: draft\n  1 x APPLE Red apple 1.50 = 1.50\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.50\n"},
		{"orders by state", setup + "order A\norder B\nadd 2 PEN 1\nplace 2\norders placed\norders draft\norders shipped\n",
			"order 1\norder 2\n2 B placed 2.00\n1 A draft 0.00\n"},
		{"prices with the money of the examples", "product X \"Big\" 1200.00\nproduct Y Small 0.05\nproduct Z Mid 0.50\n" +
			"receive X 1\nreceive Y 1\nreceive Z 1\nstock\norder A\nadd 1 X 2\nadd 1 Y 1\nadd 1 Z 1\nshow 1\n",
			"X 1\nY 1\nZ 1\norder 1\norder 1 A: draft\n  2 x X Big 1200.00 = 2400.00\n  1 x Y Small 0.05 = 0.05\n  1 x Z Mid 0.50 = 0.50\ntotal 2400.55\n"},
		{"the spec's errors, in its order",
			"add 7 APPLE 1\nreceive APPLE 1\nremove 7 APPLE\nship 7\n",
			"error: no order 7\nerror: no product APPLE\nerror: no order 7\nerror: no order 7\n"},
		{"errors of the commands", setup +
			"order A\nadd 1 APPLE 1\nadd 1 NOPE 1\nadd 9 APPLE 1\nremove 1 PEN\nplace 1\nship 1\ncancel 1\nplace 9\nshow 9\n",
			"order 1\n" +
				"error: no product NOPE\n" +
				"error: no order 9\n" +
				"error: order 1 has no PEN\n" +
				"parcel 1 from MAIN: 1 APPLE\n" +
				"error: order 1 is shipped\n" +
				"error: no order 9\n" +
				"error: no order 9\n"},
		{"not enough: the order waits", setup + "order A\nadd 1 PEN 6\nplace 1\norder B\nadd 2 APPLE 4\nplace 2\nplace 2\n",
			"order 1\norder 1 waits for PEN\norder 2\nerror: order 2 is placed\n"},
		{"not enough, counting what others reserved, waits", setup +
			"order A\nadd 1 APPLE 7\nplace 1\norder B\nadd 2 APPLE 4\nplace 2\nadd 2 PEN 1\nplace 2\n",
			"order 1\norder 2\norder 2 waits for APPLE\nerror: order 2 is waiting\nerror: order 2 is waiting\n"},
		{"an empty order cannot be placed", "order A\nplace 1\n", "order 1\nerror: order 1 is empty\n"},
		{"states that stop a command", setup +
			"order A\nadd 1 PEN 1\nplace 1\nship 1\nadd 1 PEN 1\nremove 1 PEN\nplace 1\nship 1\ncancel 1\ncancel 1\nship 1\n",
			"order 1\nparcel 1 from MAIN: 1 PEN\n" + strings.Repeat("error: order 1 is shipped\n", 7)},
		{"cancel twice, ship a draft", setup + "order A\ncancel 1\ncancel 1\nship 1\n",
			"order 1\nerror: order 1 is cancelled\nerror: order 1 is cancelled\n"},
		{"an order can be shipped only when placed",
			setup + "order A\nship 1\n", "order 1\nerror: order 1 is draft\n"},
		{"a remove of a line that is not there", setup + "order A\nremove 1 PEN\n",
			"order 1\nerror: order 1 has no PEN\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Lines that the grammar does not give are bad commands, and change nothing.
func TestBadCommands(t *testing.T) {
	for _, line := range []string{
		"PRODUCT A B 1.00", "stock now", "stock \"x\"", "product apple X 1.00", "product \"APPLE\" X 1.00",
		"product A X 0.00", "product A X 1.5", "product A X 01.00", "product A X 1.500", "product A X 12345678.00",
		"product A X 1", "product A \"\" 1.00", "product A \"Red apple\"x 1.00", "product A \"unterminated 1.00",
		"product A \"a\"b\" 1.00", "product A Red apple 1.00", "product A X .50", "product A X 00.50",
		"receive APPLE 0", "receive APPLE 0123", "receive APPLE 1234567", "receive apple 1", "receive A-1 x",
		"order \"\"", "order A B", "order", "show", "show 0", "show 1000000", "show 1 2", "show \"1\"",
		"place x", "add 1 APPLE", "add 1 APPLE 0", "orders PLACED", "orders placed now", "orders \"placed\"",
		"orders x", "Stock", "frob",
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%q: got %q", line, got)
		}
	}
}

// The grammar's limits: six digits for an order or quantity, seven before the point for money, a SKU's first character.
func TestLimits(t *testing.T) {
	if got := answers(t, "product A X 9999999.99\nreceive A 999999\nstock\n"); got != "A 999999\n" {
		t.Errorf("got %q", got)
	}
	if got := answers(t, "order A\nshow 999999\n"); got != "order 1\nerror: no order 999999\n" {
		t.Errorf("got %q", got)
	}
	if got := answers(t, "product a-1 X 1.00\nproduct 1A X 1.00\n"); got != "error: bad command\nerror: bad command\n" {
		t.Errorf("got %q", got)
	}
}

// Words: a name between quotes can have spaces; the quotes are never in what is written.
func TestQuotedNames(t *testing.T) {
	got := answers(t, "product T-SHIRT2 \"Big  shirt\" 1.00\nreceive T-SHIRT2 1\norder \"Ana Paz\"\nadd 1 T-SHIRT2 1\nshow 1\norders\n")
	want := "order 1\norder 1 Ana Paz: draft\n  1 x T-SHIRT2 Big  shirt 1.00 = 1.00\ntotal 1.00\n1 Ana Paz draft 1.00\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Random scripts: the shop never fails, and what it keeps is always consistent with the orders.
func TestRandomScriptsKeepTheShopConsistent(t *testing.T) {
	skus := []string{"A", "B", "C-1"}
	for range 200 {
		s := New()
		for range 60 {
			var line string
			switch rand.Intn(12) {
			case 0:
				line = fmt.Sprintf("product %s \"P %d\" %d.%02d", skus[rand.Intn(3)], rand.Intn(9), rand.Intn(20), 1+rand.Intn(99))
			case 1, 2:
				line = fmt.Sprintf("receive %s %d", skus[rand.Intn(3)], 1+rand.Intn(20))
			case 3:
				line = fmt.Sprintf("order C%d", rand.Intn(3))
			case 4, 5:
				line = fmt.Sprintf("add %d %s %d", 1+rand.Intn(6), skus[rand.Intn(3)], 1+rand.Intn(9))
			case 6:
				line = fmt.Sprintf("remove %d %s", 1+rand.Intn(6), skus[rand.Intn(3)])
			case 7:
				line = fmt.Sprintf("place %d", 1+rand.Intn(6))
			case 8:
				line = fmt.Sprintf("ship %d", 1+rand.Intn(6))
			case 9:
				line = fmt.Sprintf("cancel %d", 1+rand.Intn(6))
			case 10:
				line = fmt.Sprintf("show %d", 1+rand.Intn(6))
			default:
				line = "orders"
			}
			out := s.Line(line)
			if strings.Contains(out, "bad command") {
				t.Fatalf("%q is a bad command in a random script", line)
			}
			checkConsistent(t, s)
		}
	}
}

// checkConsistent is what must hold after each command: nothing is reserved beyond what there is, and what is
// reserved in each warehouse is what the placed and sending orders have in it yet to send.
func checkConsistent(t *testing.T, s *Shop) {
	t.Helper()
	for sku, p := range s.products {
		for w, l := range p.stock {
			want := 0
			for _, o := range s.orders {
				if o.state != placed && o.state != sending {
					continue
				}
				for _, ln := range o.lines {
					if ln.product.sku == sku {
						want += ln.alloc[w]
					}
				}
			}
			if l.reserved != want || l.reserved < 0 || l.onHand < l.reserved {
				t.Fatalf("%s in %s: on hand %d, reserved %d, orders reserve %d", sku, s.warehouses[w], l.onHand, l.reserved, want)
			}
		}
	}
}
