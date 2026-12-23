package shop

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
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

// say answers one line the way Run writes it.
func say(s *Shop, line string) string {
	out, err := s.Do(line)
	if err != nil {
		return "error: " + err.Error() + "\n"
	}
	return out
}

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"says nothing", "", ""},
		{"blank lines and comments", "\n   \n# a comment\n  # indented\n", ""},
		{"the stock, in the order of the SKU",
			"product T-SHIRT2 Shirt 1.00\nproduct APPLE Apple 1.00\nproduct PEN Pen 2.00\nstock\n",
			"APPLE 0\nPEN 0\nT-SHIRT2 0\n"},
		{"stock with what is reserved",
			"product APPLE A 1.00\nreceive APPLE 10\norder X\nadd 1 APPLE 3\nplace 1\nstock\nship 1\nstock\n",
			"order 1\nAPPLE 10 (3 reserved)\nparcel 1 from MAIN: 3 APPLE\nAPPLE 7\n"},
		{"the example",
			"product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 10\nreceive PEN 5\n" +
				"order \"Ana Paz\"\nadd 1 APPLE 2\nadd 1 PEN 1\nplace 1\nshow 1\norders\n",
			"order 1\norder 1 Ana Paz: placed\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 5.00\n" +
				"1 Ana Paz placed 5.00\n"},
		{"money in cents, and a line added again",
			"product BIG Big 1200.00\nproduct CHEAP Cheap 0.05\norder B\nadd 1 BIG 2\nadd 1 CHEAP 50\nadd 1 BIG 1\nshow 1\norders draft\n",
			"order 1\norder 1 B: draft\n  3 x BIG Big 1200.00 = 3600.00\n  50 x CHEAP Cheap 0.05 = 2.50\ntotal 3602.50\n" +
				"1 B draft 3602.50\n"},
		{"a draft takes today's names and prices, a placed order keeps them",
			"product APPLE \"Red apple\" 1.50\nreceive APPLE 10\norder Ana\nadd 1 APPLE 2\nproduct APPLE \"Green apple\" 1.00\n" +
				"show 1\nplace 1\nproduct APPLE Gala 3.00\nshow 1\norders\n",
			"order 1\norder 1 Ana: draft\n  2 x APPLE Green apple 1.00 = 2.00\ntotal 2.00\n" +
				"order 1 Ana: placed\n  2 x APPLE Green apple 1.00 = 2.00\ntotal 2.00\n" +
				"1 Ana placed 2.00\n"},
		{"a cancelled draft keeps the names and prices of its cancelling",
			"product APPLE \"Red apple\" 1.50\norder Bo\nadd 1 APPLE 1\ncancel 1\nproduct APPLE Gala 3.00\nshow 1\norders draft\norders cancelled\n",
			"order 1\norder 1 Bo: cancelled\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 1.50\n" +
				"1 Bo cancelled 1.50\n"},
		{"reservations end when an order is cancelled",
			"product APPLE A 1.00\nreceive APPLE 5\norder A\norder B\nadd 1 APPLE 3\nadd 2 APPLE 3\nplace 1\nplace 2\n" +
				"cancel 1\nplace 2\nstock\n",
			"order 1\norder 2\norder 2 waits for APPLE\norder 2 placed\nerror: order 2 is placed\nAPPLE 5 (3 reserved)\n"},
		{"bad commands",
			"stock x\nSTOCK\nproduct APPLE Pen 0.00\nproduct apple Pen 1.00\norders Draft\norders \"draft\"\norder\n" +
				"add 0 APPLE 1\nadd 1 APPLE 1000000\nshow \"1\"\ntab\there\n",
			strings.Repeat("error: bad command\n", 11)},
		{"bad commands of taxes, bulk prices and codes",
			"product APPLE Pen 1.00 101%\nbulk APPLE 0 1.00\nbulk APPLE 2 0.00\ncode SPRING 0%\ncode SPRING 1.5\n" +
				"code SPRING 10% apple\nuse 1 \"none\"\nuse 1\nuse 1 spring\nproduct APPLE Pen 1.00 05%\n",
			strings.Repeat("error: bad command\n", 10)},
		{"the example of the taxes and the discounts",
			"product APPLE \"Red apple\" 1.25 10%\nproduct PEN \"Blue pen\" 2.00 21%\nreceive APPLE 20\nreceive PEN 5\n" +
				"code SPRING 10%\norder \"Ana Paz\"\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\nshow 1\norders\n",
			"order 1\n" +
				"order 1 Ana Paz: placed\n  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n" +
				"1 Ana Paz placed 17.03\n"},
		{"bulk prices: the largest QTY reached counts, and a new price for the same QTY replaces the old",
			"product APPLE Apple 1.00\nbulk APPLE 6 0.90\nbulk APPLE 12 0.80\nbulk APPLE 6 0.85\norder A\n" +
				"add 1 APPLE 5\nshow 1\nadd 1 APPLE 1\nshow 1\nadd 1 APPLE 7\nshow 1\nproduct APPLE Pear 2.00\nshow 1\n",
			"order 1\n" +
				"order 1 A: draft\n  5 x APPLE Apple 1.00 = 5.00\ntotal 5.00\n" +
				"order 1 A: draft\n  6 x APPLE Apple 0.85 = 5.10\ntotal 5.10\n" +
				"order 1 A: draft\n  13 x APPLE Apple 0.80 = 10.40\ntotal 10.40\n" +
				"order 1 A: draft\n  13 x APPLE Pear 0.80 = 10.40\ntotal 10.40\n"},
		{"a percent code takes its cent, a half cent up; a tax of a half cent is up too",
			"product HALF Half 0.05\nreceive HALF 1\ncode TEN 10%\norder X\nadd 1 HALF 1\nuse 1 TEN\nshow 1\n" +
				"product TAXED Taxed 0.05 10%\norder Y\nadd 2 TAXED 1\nshow 2\n",
			"order 1\n" +
				"order 1 X: draft\n  1 x HALF Half 0.05 = 0.05\ncode TEN -0.01\nnet 0.04\ntotal 0.04\n" +
				"order 2\n" +
				"order 2 Y: draft\n  1 x TAXED Taxed 0.05 = 0.05\nnet 0.05\ntax 10% 0.01\ntotal 0.06\n"},
		{"an amount code takes from the lines in order, and never more than they cost; a code for some products",
			"product A Aa 1.00\nproduct B Bb 2.00\ncode OFF 2.50 A B\norder Z\nadd 1 B 1\nadd 1 A 2\nuse 1 OFF\nshow 1\n" +
				"code BIG 10.00\norder W\nadd 2 A 2\nadd 2 B 1\nuse 2 BIG\nshow 2\n",
			"order 1\n" +
				"order 1 Z: draft\n  1 x B Bb 2.00 = 2.00\n  2 x A Aa 1.00 = 2.00\ncode OFF -2.50\nnet 1.50\ntotal 1.50\n" +
				"order 2\n" +
				"order 2 W: draft\n  2 x A Aa 1.00 = 2.00\n  1 x B Bb 2.00 = 2.00\ncode BIG -4.00\nnet 0.00\ntotal 0.00\n"},
		{"a code can be given again, and an order can have none",
			"product A Aa 1.00\norder Q\nadd 1 A 2\ncode P 50%\nuse 1 P\nshow 1\nuse 1 none\nshow 1\ncode P 10%\nuse 1 P\nshow 1\n",
			"order 1\n" +
				"order 1 Q: draft\n  2 x A Aa 1.00 = 2.00\ncode P -1.00\nnet 1.00\ntotal 1.00\n" +
				"order 1 Q: draft\n  2 x A Aa 1.00 = 2.00\ntotal 2.00\n" +
				"order 1 Q: draft\n  2 x A Aa 1.00 = 2.00\ncode P -0.20\nnet 1.80\ntotal 1.80\n"},
		{"the names, prices, bulk, tax and code of a placed order stay as they were when it was placed",
			"product T Tee 1.00 10%\nreceive T 10\norder R\nadd 1 T 6\nbulk T 6 0.50\ncode C 1%\nuse 1 C\nplace 1\n" +
				"product T Tee 9.00 21%\nbulk T 6 0.10\ncode C 50%\nshow 1\norder B\nadd 2 T 6\nshow 2\norders\n",
			"order 1\n" +
				"order 1 R: placed\n  6 x T Tee 0.50 = 3.00\ncode C -0.03\nnet 2.97\ntax 10% 0.30\ntotal 3.27\n" +
				"order 2\n" +
				"order 2 B: draft\n  6 x T Tee 0.10 = 0.60\nnet 0.60\ntax 21% 0.13\ntotal 0.73\n" +
				"1 R placed 3.27\n2 B draft 0.73\n"},
		{"a product given again without a tax has none",
			"product T Tee 1.00 10%\nproduct T Tee 1.00\norder K\nadd 1 T 1\nshow 1\n",
			"order 1\norder 1 K: draft\n  1 x T Tee 1.00 = 1.00\ntotal 1.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	s := New()
	for _, c := range []struct{ line, want string }{
		{"product APPLE Apple 1.50", ""},
		{"order Bo", "order 1\n"},
		{"receive PEN 1", "error: no product PEN\n"},
		{"add 7 APPLE 1", "error: no order 7\n"},
		{"add 1 PEN 1", "error: no product PEN\n"},
		{"remove 1 APPLE", "error: order 1 has no APPLE\n"},
		{"ship 1", "error: order 1 is draft\n"},
		{"place 1", "error: order 1 is empty\n"},
		{"add 1 APPLE 100", ""},
		{"place 1", "order 1 waits for APPLE\n"},
		{"receive APPLE 100", "order 1 placed\n"},
		{"place 1", "error: order 1 is placed\n"},
		{"add 1 APPLE 1", "error: order 1 is placed\n"},
		{"remove 1 APPLE", "error: order 1 is placed\n"},
		{"place 1", "error: order 1 is placed\n"},
		{"ship 1", "parcel 1 from MAIN: 100 APPLE\n"},
		{"ship 1", "error: order 1 is shipped\n"},
		{"cancel 1", "error: order 1 is shipped\n"},
		{"show 9", "error: no order 9\n"},
		{"cancel 9", "error: no order 9\n"},
		{"cancel 1", "error: order 1 is shipped\n"},
		{"bulk NOPE 2 1.00", "error: no product NOPE\n"},
		{"code X 10% NOPE", "error: no product NOPE\n"},
		{"code X 10% APPLE", ""},
		{"use 1 NOPE", "error: no code NOPE\n"},
		{"use 1 none", "error: order 1 is shipped\n"},
		{"use 1 X", "error: order 1 is shipped\n"},
		{"use 9 none", "error: no order 9\n"},
		{"use 9 NOPE", "error: no order 9\n"},
	} {
		if got := say(s, c.line); got != c.want {
			t.Errorf("%q: got %q, want %q", c.line, got, c.want)
		}
	}
}

var skus = []string{"APPLE", "PEN", "T-SHIRT2"}
var codeNames = []string{"SPRING", "BIG"}
var whNames = []string{"MAIN", "SOUTH", "EAST"}

// randomLine is a line with the commands of the page, most of them plausible.
func randomLine(r *rand.Rand) string {
	sku := skus[r.IntN(len(skus))]
	n := 1 + r.IntN(4)
	whole := 1 + r.IntN(5)
	qty := fmt.Sprint(whole)
	unit := ""
	if sku == "APPLE" {
		unit = " kg"
		if r.IntN(2) == 0 {
			qty = fmt.Sprintf("%d.%d", whole, 1+r.IntN(999))
		}
	}
	wh := whNames[r.IntN(len(whNames))]
	switch r.IntN(20) {
	case 0:
		if r.IntN(2) == 0 {
			return fmt.Sprintf("product %s Item%d %d.%02d %d%%%s", sku, r.IntN(3), 1+r.IntN(3), r.IntN(100), r.IntN(101), unit)
		}
		return fmt.Sprintf("product %s Item%d %d.%02d%s", sku, r.IntN(3), 1+r.IntN(3), r.IntN(100), unit)
	case 1:
		if r.IntN(2) == 0 {
			return fmt.Sprintf("receive %s %s", sku, qty)
		}
		return fmt.Sprintf("receive %s %s %s", sku, qty, wh)
	case 2:
		return fmt.Sprintf("order \"Customer %d\"", n)
	case 3, 4:
		return fmt.Sprintf("add %d %s %s", n, sku, qty)
	case 5:
		return fmt.Sprintf("remove %d %s", n, sku)
	case 6:
		return fmt.Sprintf("place %d", n)
	case 7:
		if r.IntN(2) == 0 {
			return fmt.Sprintf("ship %d", n)
		}
		return fmt.Sprintf("ship %d %s", n, wh)
	case 8:
		return fmt.Sprintf("cancel %d", n)
	case 9:
		return fmt.Sprintf("show %d", n)
	case 10:
		return fmt.Sprintf("bulk %s %s %d.%02d", sku, qty, r.IntN(3), 1+r.IntN(99))
	case 11:
		code := codeNames[r.IntN(len(codeNames))]
		discount := fmt.Sprintf("%d.%02d", r.IntN(20), r.IntN(100))
		if r.IntN(2) == 0 {
			discount = fmt.Sprintf("%d%%", 1+r.IntN(100))
		}
		line := fmt.Sprintf("code %s %s", code, discount)
		for range r.IntN(3) {
			line += " " + skus[r.IntN(len(skus))]
		}
		return line
	case 12:
		if r.IntN(3) == 0 {
			return fmt.Sprintf("use %d none", n)
		}
		return fmt.Sprintf("use %d %s", n, codeNames[r.IntN(len(codeNames))])
	case 13:
		return fmt.Sprintf("warehouse %s", wh)
	case 14, 15:
		return fmt.Sprintf("move %s %s %s %s", sku, qty, wh, whNames[r.IntN(len(whNames))])
	case 16:
		return []string{"orders sending", "orders waiting"}[r.IntN(2)]
	case 17:
		if r.IntN(2) == 0 {
			return fmt.Sprintf("return %d %s %s", n, sku, qty)
		}
		return fmt.Sprintf("return %d %s %s %s", n, sku, qty, wh)
	case 18:
		return fmt.Sprintf("pay \"Customer %d\" %d.%02d", n, r.IntN(30), r.IntN(100))
	case 19:
		switch r.IntN(4) {
		case 0:
			return fmt.Sprintf("limit \"Customer %d\" none", n)
		case 1:
			return fmt.Sprintf("limit \"Customer %d\" %d.%02d", n, r.IntN(30), r.IntN(100))
		case 2:
			return fmt.Sprintf("balance \"Customer %d\"", n)
		}
		return "customers"
	default:
		return "stock"
	}
}

// snapshot is everything the shop would write about its state, and its prices, codes and warehouses.
func snapshot(s *Shop) string {
	var b strings.Builder
	for _, line := range []string{"stock", "orders"} {
		out, _ := s.Do(line)
		b.WriteString(out)
	}
	for n := range len(s.orders) {
		out, _ := s.Do(fmt.Sprintf("show %d", n+1))
		b.WriteString(out)
	}
	fmt.Fprintf(&b, "%v %v %v %v\n", s.codes, s.warehouses, s.paid, s.limits)
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		fmt.Fprintf(&b, "%s %s %d %d %v %v\n", sku, p.name, p.price, p.tax, p.onHand, p.bulk)
	}
	return b.String()
}

// checkBills says that for every order the net and the taxes make its total, and no code takes more than the lines cost.
func checkBills(t *testing.T, s *Shop, seed int, line string) {
	t.Helper()
	for n, o := range s.orders {
		b := s.billOf(o)
		tax, gross := 0, 0
		for _, tl := range b.taxes {
			tax += tl.amount
		}
		for _, lb := range b.lines {
			gross += lb.gross
			if lb.net < 0 || lb.discount > lb.gross {
				t.Fatalf("seed %d after %q: order %d has a line %+v", seed, line, n+1, lb)
			}
		}
		if b.total != b.net+tax || b.discount > gross || b.net != gross-b.discount {
			t.Fatalf("seed %d after %q: order %d has bill %+v", seed, line, n+1, b)
		}
	}
}

// checkStock says that no warehouse has less than zero of a product, or less than what the orders reserve there; that
// only the orders that hold stock reserve any; and that a placed line is reserved whole, and no line reserves more than it has.
func checkStock(t *testing.T, s *Shop, seed int, line string) {
	t.Helper()
	for sku, p := range s.products {
		for _, wh := range s.warehouses {
			if p.onHand[wh] < 0 || s.reservedAt(sku, wh) > p.onHand[wh] {
				t.Fatalf("seed %d after %q: %s in %s has %d, reserved %d", seed, line, sku, wh, p.onHand[wh], s.reservedAt(sku, wh))
			}
		}
	}
	for n, o := range s.orders {
		for _, l := range o.lines {
			if (l.returned > 0 && o.state != sending && o.state != shipped) || l.returned > l.qty-l.reservedTotal() {
				t.Fatalf("seed %d after %q: order %d has %s returned %d of %d, reserved %d", seed, line, n+1, l.sku, l.returned, l.qty, l.reservedTotal())
			}
			held := l.reservedTotal()
			if held > l.qty || (!o.holds() && held > 0) || (o.state == placed && held != l.qty) {
				t.Fatalf("seed %d after %q: order %d has %s for %d, reserved %d", seed, line, n+1, l.sku, l.qty, held)
			}
		}
	}
}

// With random commands: nothing panics, a failing command changes nothing, the stock adds up, and the bills add up.
func TestRandomCommands(t *testing.T) {
	for seed := range 200 {
		r := rand.New(rand.NewPCG(uint64(seed), 1))
		s := New()
		for range 300 {
			line := randomLine(r)
			before := snapshot(s)
			if _, err := s.Do(line); err != nil && snapshot(s) != before {
				t.Fatalf("seed %d: %q failed with %v and changed the shop", seed, line, err)
			}
			checkStock(t, s, seed, line)
			checkBills(t, s, seed, line)
			checkWaits(t, s, seed, line)
		}
	}
}
