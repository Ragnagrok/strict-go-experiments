package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// taxSetup is the products of the example of CHANGES.md: APPLE with a bulk price for 12, and two taxes.
const taxSetup = "product APPLE \"Red apple\" 1.50 10%\nbulk APPLE 12 1.25\nproduct PEN \"Blue pen\" 2.00 21%\n" +
	"receive APPLE 20\nreceive PEN 5\ncode SPRING 10%\n"

func TestTaxesAndCodes(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example of CHANGES.md", taxSetup +
			"order \"Ana Paz\"\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\nshow 1\norders\n",
			"order 1\n" +
				"order 1 Ana Paz: placed\n  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n" +
				"1 Ana Paz placed 17.03\n"},
		{"a placed order keeps its prices, rates and code; a draft has today's",
			taxSetup + "order \"Ana Paz\"\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\n" +
				"product APPLE \"Green apple\" 3.00\nproduct PEN \"Blue pen\" 2.50 5%\ncode SPRING 50%\nshow 1\n" +
				"order B\nadd 2 APPLE 12\nadd 2 PEN 2\nuse 2 SPRING\nshow 2\norders\n",
			"order 1\n" +
				"order 1 Ana Paz: placed\n  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n" +
				"order 2\n" +
				"order 2 B: draft\n  12 x APPLE Green apple 1.25 = 15.00\n  2 x PEN Blue pen 2.50 = 5.00\n" +
				"code SPRING -10.00\nnet 10.00\ntax 5% 0.13\ntotal 10.13\n" +
				"1 Ana Paz placed 17.03\n2 B draft 10.13\n"},
		{"an amount for some products, then for all; the tax of a rate with nothing left is 0.00",
			"product APPLE \"Red apple\" 1.50 10%\nproduct PEN \"Blue pen\" 2.00 21%\ncode OFF 1.00 APPLE\n" +
				"order A\nadd 1 APPLE 2\nadd 1 PEN 1\nuse 1 OFF\nshow 1\ncode ALL 4.00\nuse 1 ALL\nshow 1\n",
			"order 1\n" +
				"order 1 A: draft\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code OFF -1.00\nnet 4.00\ntax 10% 0.20\ntax 21% 0.42\ntotal 4.62\n" +
				"order 1 A: draft\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code ALL -4.00\nnet 1.00\ntax 10% 0.00\ntax 21% 0.21\ntotal 1.21\n"},
		{"a half cent is rounded up, for a discount and for a tax",
			"product P \"Mint\" 0.05\nproduct Q \"Gum\" 0.05 10%\nreceive P 1\nreceive Q 1\ncode HALF 50% P\n" +
				"order A\nadd 1 P 1\nuse 1 HALF\nshow 1\norder B\nadd 2 Q 1\nshow 2\n",
			"order 1\n" +
				"order 1 A: draft\n  1 x P Mint 0.05 = 0.05\ncode HALF -0.03\nnet 0.02\ntotal 0.02\n" +
				"order 2\n" +
				"order 2 B: draft\n  1 x Q Gum 0.05 = 0.05\nnet 0.05\ntax 10% 0.01\ntotal 0.06\n"},
		{"a product given again without a tax has 0%",
			"product A \"X\" 1.00 21%\norder B\nadd 1 A 1\nshow 1\nproduct A \"X\" 1.00\nshow 1\n",
			"order 1\n" +
				"order 1 B: draft\n  1 x A X 1.00 = 1.00\nnet 1.00\ntax 21% 0.21\ntotal 1.21\n" +
				"order 1 B: draft\n  1 x A X 1.00 = 1.00\ntotal 1.00\n"},
		{"bulk: the largest QTY reached counts; the same QTY again replaces; a product changed keeps them",
			"product A \"X\" 1.00\nbulk A 2 0.90\nbulk A 5 0.80\nbulk A 2 0.85\norder B\n" +
				"add 1 A 1\nshow 1\nadd 1 A 1\nshow 1\nadd 1 A 3\nshow 1\nproduct A \"Y\" 2.00\nshow 1\n",
			"order 1\n" +
				"order 1 B: draft\n  1 x A X 1.00 = 1.00\ntotal 1.00\n" +
				"order 1 B: draft\n  2 x A X 0.85 = 1.70\ntotal 1.70\n" +
				"order 1 B: draft\n  5 x A X 0.80 = 4.00\ntotal 4.00\n" +
				"order 1 B: draft\n  5 x A Y 0.80 = 4.00\ntotal 4.00\n"},
		{"a code for some products only takes from those",
			"product A \"X\" 1.00\nproduct B \"Y\" 1.00\ncode HALFA 50% A\norder C\nadd 1 A 2\nadd 1 B 2\nuse 1 HALFA\nshow 1\n",
			"order 1\n" +
				"order 1 C: draft\n  2 x A X 1.00 = 2.00\n  2 x B Y 1.00 = 2.00\ncode HALFA -1.00\nnet 3.00\ntotal 3.00\n"},
		{"a cancelled draft keeps its code and its tax; a code can be used no more after it leaves the draft",
			"product A \"X\" 1.00 10%\ncode C 10%\norder B\nadd 1 A 1\nuse 1 C\ncancel 1\n" +
				"product A \"Y\" 5.00 0%\ncode C 50%\nshow 1\nuse 1 C\n",
			"order 1\n" +
				"order 1 B: cancelled\n  1 x A X 1.00 = 1.00\ncode C -0.10\nnet 0.90\ntax 10% 0.09\ntotal 0.99\n" +
				"error: order 1 is cancelled\n"},
		{"the errors of the new commands, in their order",
			"code X 10% NOPE\nuse 7 X\nuse 7 none\norder A\nuse 1 NOPE\nuse 1 none\nbulk NOPE 2 1.00\n" +
				"product A \"X\" 1.00\ncode X 10% A NOPE\ncode X 10% A\nuse 1 X\nplace 1\nuse 1 none\n" +
				"add 1 A 1\nplace 1\nreceive A 1\nplace 1\nuse 1 X\nuse 1 none\n",
			"error: no product NOPE\nerror: no order 7\nerror: no order 7\norder 1\n" +
				"error: no code NOPE\nerror: no product NOPE\nerror: no product NOPE\n" +
				"error: order 1 is empty\norder 1 waits for A\norder 1 placed\n" +
				"error: order 1 is placed\nerror: order 1 is placed\nerror: order 1 is placed\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Lines that CHANGES.md does not give are bad commands, and change nothing.
func TestTaxBadCommands(t *testing.T) {
	for _, line := range []string{
		"product A X 1.00 101%", "product A X 1.00 5", "product A X 1.00 05%", "product A X 1.00 %",
		"product A X 1.00 0", "product A X 1.00 10%%", "product A X 1.00 1.5%", "product A X 1.00 \"5%\"",
		"product A X 1.00 10% extra", "product A X 1.00 10 %", "product A X 1.00 100.00%",
		"bulk A 0 1.00", "bulk A 2 0.00", "bulk A 2", "bulk a 2 1.00", "bulk A 2 1.00 x", "bulk A 01 1.00",
		"bulk A 2 1", "bulk \"A\" 2 1.00",
		"code X 0%", "code X 101%", "code X 0.00", "code x 10%", "code X", "code X 10", "code X 1.5%",
		"code X 10% a", "code X 10% \"A\"", "code X 10 %", "code \"X\" 10%", "code X 05%", "code X 100.00%",
		"use", "use 1", "use 1 none extra", "use 1 \"none\"", "use x none", "use 1 None", "use 1 x", "use 0 none",
		"use 01 none", "use 1 none none",
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%q: got %q", line, got)
		}
	}
}

// The tax of a line is that of its product while it is a draft; a percent is written without a leading 0.
func TestTaxLimits(t *testing.T) {
	if got := answers(t, "product A X 1.00 100%\norder B\nadd 1 A 1\nshow 1\n"); got != "order 1\norder 1 B: draft\n  1 x A X 1.00 = 1.00\nnet 1.00\ntax 100% 1.00\ntotal 2.00\n" {
		t.Errorf("got %q", got)
	}
	if got := answers(t, "product A X 1.00 0%\norder B\nadd 1 A 1\nshow 1\n"); got != "order 1\norder 1 B: draft\n  1 x A X 1.00 = 1.00\ntotal 1.00\n" {
		t.Errorf("got %q", got)
	}
}

// Random scripts with taxes, bulk prices and codes: the shop never fails, and what it keeps and writes is consistent.
func TestRandomTaxScriptsStayConsistent(t *testing.T) {
	skus := []string{"A", "B", "C-1"}
	codes := []string{"K1", "K2"}
	for range 200 {
		s := New()
		for range 80 {
			var line string
			switch rand.Intn(16) {
			case 0:
				line = fmt.Sprintf("product %s \"P %d\" %d.%02d %d%%", skus[rand.Intn(3)], rand.Intn(9), rand.Intn(20), 1+rand.Intn(99), rand.Intn(101))
			case 1:
				line = fmt.Sprintf("bulk %s %d %d.%02d", skus[rand.Intn(3)], 1+rand.Intn(9), rand.Intn(5), 1+rand.Intn(99))
			case 2:
				line = randomCodeLine(codes, skus)
			case 3:
				line = fmt.Sprintf("use %d %s", 1+rand.Intn(6), codes[rand.Intn(2)])
			case 4:
				line = fmt.Sprintf("use %d none", 1+rand.Intn(6))
			case 5, 6:
				line = fmt.Sprintf("receive %s %d", skus[rand.Intn(3)], 1+rand.Intn(20))
			case 7:
				line = fmt.Sprintf("order C%d", rand.Intn(3))
			case 8, 9:
				line = fmt.Sprintf("add %d %s %d", 1+rand.Intn(6), skus[rand.Intn(3)], 1+rand.Intn(9))
			case 10:
				line = fmt.Sprintf("remove %d %s", 1+rand.Intn(6), skus[rand.Intn(3)])
			case 11:
				line = fmt.Sprintf("place %d", 1+rand.Intn(6))
			case 12:
				line = fmt.Sprintf("ship %d", 1+rand.Intn(6))
			case 13:
				line = fmt.Sprintf("cancel %d", 1+rand.Intn(6))
			case 14:
				line = fmt.Sprintf("show %d", 1+rand.Intn(6))
			default:
				line = "orders"
			}
			out := s.Line(line)
			if strings.Contains(out, "bad command") {
				t.Fatalf("%q is a bad command in a random script", line)
			}
			checkConsistent(t, s)
			checkBills(t, s)
		}
	}
}

// randomCodeLine is a code command, with a percent or an amount, and no SKUs or some.
func randomCodeLine(codes, skus []string) string {
	disc := fmt.Sprintf("%d%%", 1+rand.Intn(100))
	if rand.Intn(2) == 0 {
		disc = fmt.Sprintf("%d.%02d", rand.Intn(5), 1+rand.Intn(99))
	}
	line := fmt.Sprintf("code %s %s", codes[rand.Intn(2)], disc)
	for range rand.Intn(3) {
		line += " " + skus[rand.Intn(3)]
	}
	return line
}

// checkBills is what must hold of what each order costs: the discount is never more than a line costs, the net is
// the gross less the discount, and the total is the net and the taxes.
func checkBills(t *testing.T, s *Shop) {
	t.Helper()
	for i, o := range s.orders {
		b := s.billOf(o)
		gross, discount, taxes := 0, 0, 0
		for _, r := range b.rows {
			if r.discount < 0 || r.discount > r.gross {
				t.Fatalf("order %d: a line costs %d and the code takes %d", i+1, r.gross, r.discount)
			}
			gross += r.gross
			discount += r.discount
		}
		for _, tx := range b.taxes {
			taxes += tx.amount
		}
		if b.net != gross-discount || b.discount != discount || b.total != b.net+taxes {
			t.Fatalf("order %d: gross %d, discount %d, net %d, taxes %d, total %d", i+1, gross, discount, b.net, taxes, b.total)
		}
	}
}
