package shop

import "testing"

// Each script is a set of lines and what they write, as CHANGES.md says of orders that wait.
func TestWaitingScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"an order that is not enough waits, and is placed when the stock comes",
			"product APPLE Apple 1.00\norder Ana\nadd 1 APPLE 5\nplace 1\nstock\norders\norders waiting\nreceive APPLE 3\n" +
				"orders waiting\nreceive APPLE 2\nstock\n",
			"order 1\norder 1 waits for APPLE\nAPPLE 0\n1 Ana waiting 5.00\n1 Ana waiting 5.00\n1 Ana waiting 5.00\n" +
				"order 1 placed\nAPPLE 5 (5 reserved)\n"},
		{"the orders that wait are looked at from the one that began to wait first, and each that fits is placed",
			"product A Aa 1.00\norder X\norder Y\norder Z\nadd 1 A 4\nadd 2 A 2\nadd 3 A 3\nplace 1\nplace 3\nplace 2\n" +
				"receive A 5\nreceive A 2\nreceive A 2\norders waiting\nstock\n",
			"order 1\norder 2\norder 3\norder 1 waits for A\norder 3 waits for A\norder 2 waits for A\n" +
				"order 1 placed\norder 3 placed\norder 2 placed\nA 9 (9 reserved)\n"},
		{"a waiting order cannot be shipped or changed, and cancel cancels it",
			"product A Aa 1.00\norder X\nadd 1 A 1\nplace 1\nship 1\nadd 1 A 1\ncancel 1\norders\nreceive A 1\norders\n",
			"order 1\norder 1 waits for A\nerror: order 1 is waiting\nerror: order 1 is waiting\n" +
				"1 X cancelled 1.00\n1 X cancelled 1.00\n"},
		{"the limit counts the orders that wait, and when it is over, only the error is written",
			"product A Aa 1.00\nreceive A 1\norder B\nadd 1 A 3\nlimit B 2.00\nplace 1\nlimit B 3.00\nplace 1\nbalance B\n" +
				"order B\nadd 2 A 1\nplace 2\n",
			"order 1\nerror: B would owe 3.00, over 2.00\norder 1 waits for A\nB owes 3.00\norder 2\n" +
				"error: B would owe 4.00, over 3.00\n"},
		{"a waiting order is shown with the prices of the moment it began to wait, and placing it keeps them",
			"product A Aa 1.00\norder X\nadd 1 A 2\nplace 1\nproduct A Aa 9.00\nshow 1\nreceive A 2\nshow 1\n",
			"order 1\norder 1 waits for A\norder 1 X: waiting\n  2 x A Aa 1.00 = 2.00\ntotal 2.00\n" +
				"order 1 placed\norder 1 X: placed\n  2 x A Aa 1.00 = 2.00\ntotal 2.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// checkWaits says that no order waits for what there is: each one that waits has a line that there is not enough of.
func checkWaits(t *testing.T, s *Shop, seed int, line string) {
	t.Helper()
	for n, o := range s.orders {
		if o.state != waiting {
			continue
		}
		if _, short := s.allocateAll(o); short == "" {
			t.Fatalf("seed %d after %q: order %d waits, but has enough of every line", seed, line, n+1)
		}
	}
}
