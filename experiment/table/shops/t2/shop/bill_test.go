package shop

import (
	"strings"
	"testing"
)

func TestBills(t *testing.T) {
	const taxed = "product APPLE \"Red apple\" 1.50 10%\nproduct PEN \"Blue pen\" 2.00 21%\nreceive APPLE 20\nreceive PEN 5\n"
	const cheap = "product A a 0.05 10%\nproduct B b 0.05 10%\norder Bo\nadd 1 A 1\nadd 1 B 1\n"
	for _, c := range []struct{ name, input, want string }{
		{"the example",
			taxed + "bulk APPLE 10 1.25\ncode SPRING 10%\norder \"Ana Paz\"\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\nshow 1\norders\n",
			"order 1\norder 1 Ana Paz: placed\n  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n1 Ana Paz placed 17.03\n"},
		{"a half cent is rounded up, and a tax is the sum of those of its lines", cheap + "show 1\ncode C 10% B\nuse 1 C\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\nnet 0.10\ntax 10% 0.02\ntotal 0.12\n" +
				"order 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\ncode C -0.01\nnet 0.09\ntax 10% 0.01\ntotal 0.10\n"},
		{"a percent is rounded in each line", cheap + "code C 10%\nuse 1 C\nproduct A a 0.05\nproduct B b 0.05 0%\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\ncode C -0.02\nnet 0.08\ntotal 0.08\n"},
		{"an amount goes by the lines in their order, and a tax can be of nothing",
			taxed + "order Bo\nadd 1 PEN 1\nadd 1 APPLE 2\ncode C 2.50 APPLE PEN APPLE\nuse 1 C\nshow 1\ncode C 9999999.99\norders\n",
			"order 1\norder 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  2 x APPLE Red apple 1.50 = 3.00\n" +
				"code C -2.50\nnet 2.50\ntax 10% 0.25\ntax 21% 0.00\ntotal 2.75\n1 Bo draft 0.00\n"},
		{"a code can take nothing, another takes its place, and none takes it away",
			stocked + "code A 1.00 PEN\ncode B 100%\norder Bo\nuse 1 A\nshow 1\nadd 1 APPLE 1\nshow 1\nuse 1 B\nshow 1\nuse 1 none\nshow 1\n",
			"order 1\norder 1 Bo: draft\ncode A -0.00\nnet 0.00\ntotal 0.00\n" +
				"order 1 Bo: draft\n  1 x APPLE Red apple 1.50 = 1.50\ncode A -0.00\nnet 1.50\ntotal 1.50\n" +
				"order 1 Bo: draft\n  1 x APPLE Red apple 1.50 = 1.50\ncode B -1.50\nnet 0.00\ntotal 0.00\n" +
				"order 1 Bo: draft\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 1.50\n"},
		{"the bulk price is that of the largest quantity reached, and stays",
			"product A a 1.00\nbulk A 10 0.50\nbulk A 5 0.80\nbulk A 10 0.40\norder Bo\nadd 1 A 4\norders\nadd 1 A 1\norders\nadd 1 A 4\norders\n" +
				"product A a 2.00\nadd 1 A 1\norders\nbulk A 7 3.00\nbulk A 11 9.00\norders\n",
			"order 1\n1 Bo draft 4.00\n1 Bo draft 4.00\n1 Bo draft 7.20\n1 Bo draft 4.00\n1 Bo draft 4.00\n"},
		{"all is fixed when it stops being a draft",
			taxed + "bulk PEN 2 1.00\ncode C 50% PEN\norder A\nadd 1 PEN 2\nuse 1 C\nplace 1\norder B\nadd 2 PEN 2\nuse 2 C\ncancel 2\n" +
				"order D\nadd 3 PEN 2\nuse 3 C\nbulk PEN 2 3.00\nproduct PEN Pen 5.00\ncode C 1.50\norders\nship 1\nshow 1\nshow 3\n",
			"order 1\norder 2\norder 3\n1 A placed 1.21\n2 B cancelled 1.21\n3 D draft 4.50\nparcel 1 from MAIN: 2 PEN\n" +
				"order 1 A: shipped\n  2 x PEN Blue pen 1.00 = 2.00\ncode C -1.00\nnet 1.00\ntax 21% 0.21\ntotal 1.21\nparcel 1 from MAIN: 2 PEN\n" +
				"order 3 D: draft\n  2 x PEN Pen 3.00 = 6.00\ncode C -1.50\nnet 4.50\ntotal 4.50\n"},
		{"errors in their order",
			stocked + "bulk X 1 1.00\ncode C 5% PEN Y X\nuse 1 C\nuse 1 none\norder Bo\nuse 1 C\nadd 1 PEN 1\nplace 1\nuse 1 C\nuse 1 none\ncode C 5%\nuse 1 C\n",
			"error: no product X\nerror: no product Y\nerror: no order 1\nerror: no order 1\norder 1\nerror: no code C\n" +
				"error: no code C\nerror: order 1 is placed\nerror: order 1 is placed\n"},
		{"large amounts", "product A a 9999999.99 100%\norder Bo\n" + strings.Repeat("add 1 A 999999\n", 100) + "code C 99%\nuse 1 C\norders\n",
			"order 1\n1 Bo draft 19999979980000.02\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestBillLines(t *testing.T) {
	for _, l := range []string{
		"product A x 1.00 101%", "product A x 1.00 00%", "product A x 1.00 05%", "product A x 1.00 5", "product A x 1.00 -1%", "product A x 1.00 1.5%",
		"product A x 1.00 \"5%\"", "product A x 1.00 5% 5%", "product A x 5%", "product A x 1.00 %",
		"bulk A 0 1.00", "bulk A 1 0.00", "bulk A 1", "bulk A 1 1.00 5%", "bulk a 1 1.00",
		"code C", "code C 0%", "code C 101%", "code C 05%", "code C 0.00", "code C 5", "code c 5%", "code none 5%", "code C 5% a", "code C 5% \"A\"", "code \"C\" 5%",
		"use 1", "use 1 c", "use 1 \"none\"", "use 1 None", "use 0 C", "use 1 C none",
	} {
		if got := answers(t, l+"\n"); got != "error: bad command\n" {
			t.Errorf("%q answers %q", l, got)
		}
	}
	for _, l := range []string{"product A x 1.00 0%", "product A x 1.00 9%", "product A x 1.00 100%", "code C 1%", "code C 100%", "code C 0.01", "code T-2 1200.00"} {
		if got := answers(t, l+"\n"); got != "" {
			t.Errorf("%q answers %q", l, got)
		}
	}
}
