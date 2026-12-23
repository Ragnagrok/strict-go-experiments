package shop

import (
	"strings"
	"testing"
)

const taxed = `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 100
receive PEN 100
bulk APPLE 12 1.25
order Bo
`

func TestBills(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example", taxed + "code SPRING 10%\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\nshow 1\norders\n", `order 1
order 1 Bo: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
1 Bo placed 17.03
`},
		{"taxes go from the lowest, and that of a rate is the sum of those of its lines",
			"product A a 0.05 100%\nproduct B b 0.06 9%\nproduct C c 0.06 9%\nproduct D d 0.05 0%\norder Bo\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\nadd 1 D 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.06 = 0.06\n  1 x C c 0.06 = 0.06\n  1 x D d 0.05 = 0.05\nnet 0.22\ntax 9% 0.02\ntax 100% 0.05\ntotal 0.29\n"},
		{"a tax of nothing is written", "product A a 0.01 1%\norder Bo\nadd 1 A 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 0.01 = 0.01\nnet 0.01\ntax 1% 0.00\ntotal 0.01\n"},
		{"a tax left out is 0%", taxed + "product PEN Pen 2.00\nadd 1 PEN 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n"},
		{"a percent is rounded in each line, a half up", "product A a 0.05\nproduct B b 0.05\ncode C 10%\norder Bo\nadd 1 A 1\nadd 1 B 1\nuse 1 C\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\ncode C -0.02\nnet 0.08\ntotal 0.08\n"},
		{"an amount goes on to the next line that it is for", "product A a 1.00 10%\nproduct B b 1.00 20%\nproduct C c 1.00 30%\ncode X 1.50 C A\norder Bo\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\nuse 1 X\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 1.00 = 1.00\n  1 x B b 1.00 = 1.00\n  1 x C c 1.00 = 1.00\ncode X -1.50\nnet 1.50\ntax 10% 0.00\ntax 20% 0.20\ntax 30% 0.15\ntotal 1.85\n"},
		{"an amount takes no more than there is", "product A a 1.00\ncode X 5.00\norder Bo\nuse 1 X\nshow 1\nadd 1 A 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\ncode X -0.00\nnet 0.00\ntotal 0.00\norder 1 Bo: draft\n  1 x A a 1.00 = 1.00\ncode X -1.00\nnet 0.00\ntotal 0.00\n"},
		{"without the code", taxed + "product PEN Pen 2.00\ncode X 50%\ncode Y 1%\nadd 1 PEN 1\nuse 1 X\nuse 1 Y\norders\nuse 1 none\nshow 1\n",
			"order 1\n1 Bo draft 1.98\norder 1 Bo: draft\n  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n"},
		{"the errors", "bulk A 1 1.00\ncode C 1% B A\nuse 1 C\nuse 1 none\nproduct A a 1.00\nreceive A 1\ncode C 1% A Z Y\norder Bo\nuse 1 C\ncode C 1%\nadd 1 A 1\nplace 1\nuse 1 C\nuse 1 D\nuse 1 none\n",
			"error: no product A\nerror: no product B\nerror: no order 1\nerror: no order 1\nerror: no product Z\norder 1\nerror: no code C\nerror: order 1 is placed\nerror: no code D\nerror: order 1 is placed\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestBulkPrices(t *testing.T) {
	const bulks = "product A a 1.00\nbulk A 10 0.50\nbulk A 5 0.80\nbulk A 10 0.60\nproduct A a 2.00\norder Bo\n"
	for qty, want := range map[string]string{"4": "2.00 = 8.00", "5": "0.80 = 4.00", "9": "0.80 = 7.20", "10": "0.60 = 6.00", "11": "0.60 = 6.60"} {
		if got := answers(t, bulks+"add 1 A "+qty+"\nshow 1\n"); !strings.Contains(got, " a "+want+"\n") {
			t.Errorf("%s says:\n%s", qty, got)
		}
	}
	if got := answers(t, bulks+"add 1 A 4\nadd 1 A 6\norders\n"); got != "order 1\n1 Bo draft 6.00\n" {
		t.Errorf("a line that grows says:\n%s", got)
	}
}

// All that counts in a bill is that of today only while the order is a draft.
func TestWhenBillsAreFixed(t *testing.T) {
	const before = "code C 10%\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 C\n"
	for _, change := range []string{"product PEN Pen 2.00 5%\n", "bulk APPLE 12 1.00\n", "bulk APPLE 6 1.00\nbulk APPLE 11 0.10\nbulk APPLE 12 0.20\n", "code C 1.00\n", "code C 10% PEN\n"} {
		total := func(script string) string {
			words := strings.Fields(answers(t, taxed+before+script+"orders\n"))
			return words[len(words)-1]
		}
		if total(change) == "17.03" || total(change) != total(change+"place 1\n") {
			t.Errorf("does not count in a draft: %s", change)
		}
		for _, leave := range []string{"place 1\n" + change, "cancel 1\n" + change, "place 1\n" + change + "ship 1\n", "place 1\n" + change + "cancel 1\n"} {
			if got := total(leave); got != "17.03" {
				t.Errorf("%s after:\n%s", got, leave)
			}
		}
	}
}

func TestPercentOf(t *testing.T) {
	for _, c := range []struct {
		percent    Percent
		of, amount Money
	}{{10, 5, 1}, {10, 4, 0}, {21, 180, 38}, {50, 1, 1}, {0, 999, 0}, {100, 999, 999}, {99, 9e18, 891e16}} {
		if got := c.percent.of(c.of); got != c.amount {
			t.Errorf("%s of %s is %s, not %s", c.percent, c.of, got, c.amount)
		}
	}
}
