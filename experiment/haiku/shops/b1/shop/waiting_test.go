package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"an order that has not enough waits, shows its prices, is owed, and is listed as waiting",
			"product A \"X\" 1.00\nreceive A 2\norder Ana\nadd 1 A 3\nplace 1\norders waiting\nshow 1\nbalance Ana\nstock\n",
			"order 1\norder 1 waits for A\n1 Ana waiting 3.00\n" +
				"order 1 Ana: waiting\n  3 x A X 1.00 = 3.00\ntotal 3.00\nAna owes 3.00\nA 2\n"},
		{"it is placed when the stock comes, and keeps the prices it had when it began to wait",
			"product A \"X\" 1.00\norder Ana\nadd 1 A 2\nplace 1\nproduct A \"Y\" 5.00\nreceive A 2\nshow 1\nstock\n",
			"order 1\norder 1 waits for A\norder 1 placed\n" +
				"order 1 Ana: placed\n  2 x A X 1.00 = 2.00\ntotal 2.00\nA 2 (2 reserved)\n"},
		{"the ones that wait are placed from the one that began to wait first, and one that still has not enough goes on waiting",
			"product A \"X\" 1.00\norder P\nadd 1 A 2\norder Q\nadd 2 A 1\nplace 2\nplace 1\nreceive A 1\norders waiting\n",
			"order 1\norder 2\norder 2 waits for A\norder 1 waits for A\norder 2 placed\n1 P waiting 2.00\n"},
		{"a waiting order is cancelled, and cancelling it places the ones behind it when they fit",
			"product A \"X\" 1.00\norder P\nadd 1 A 2\nplace 1\norder Q\nadd 2 A 1\nplace 2\nship 1\ncancel 1\nship 1\n" +
				"receive A 1\nship 2\norders\n",
			"order 1\norder 1 waits for A\norder 2\norder 2 waits for A\nerror: order 1 is waiting\n" +
				"error: order 1 is cancelled\norder 2 placed\nparcel 1 from MAIN: 1 A\n" +
				"1 P cancelled 2.00\n2 Q shipped 1.00\n"},
		{"a waiting order is not shipped, changed, used or placed again",
			"product A \"X\" 1.00\norder P\nadd 1 A 2\nplace 1\nship 1\nadd 1 A 1\nremove 1 A\nuse 1 none\nplace 1\nreturn 1 A 1\n",
			"order 1\norder 1 waits for A\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\n" +
				"error: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\n"},
		{"a limit is checked as it would be if placed, and its error is the only thing written",
			"product A \"X\" 1.00\norder Ana\nadd 1 A 3\nlimit Ana 2.00\nplace 1\nbalance Ana\nreceive A 3\nplace 1\n" +
				"limit Ana 5.00\nplace 1\nbalance Ana\n",
			"order 1\nerror: Ana would owe 3.00, over 2.00\nAna owes nothing\nerror: Ana would owe 3.00, over 2.00\n" +
				"Ana owes 3.00\n"},
		{"a waiting order counts as owed, so the limit of a later order takes it into account",
			"product A \"X\" 1.00\norder Ana\nadd 1 A 2\nplace 1\nbalance Ana\nlimit Ana 1.00\norder Ana\nadd 2 A 1\nplace 2\n",
			"order 1\norder 1 waits for A\nAna owes 2.00\norder 2\nerror: Ana would owe 3.00, over 1.00\n"},
		{"a return that frees stock places the one that waits behind it, after the refund",
			"product A \"X\" 1.00\nreceive A 2\norder P\nadd 1 A 2\nplace 1\nship 1\norder Q\nadd 2 A 1\nplace 2\n" +
				"return 1 A 1\nshow 2\n",
			"order 1\nparcel 1 from MAIN: 2 A\norder 2\norder 2 waits for A\nrefund 1.00\norder 2 placed\n" +
				"order 2 Q: placed\n  1 x A X 1.00 = 1.00\ntotal 1.00\n"},
		{"a move does not place an order: the stock in all the warehouses does not change",
			"product A \"X\" 1.00\nwarehouse SOUTH\nreceive A 1 SOUTH\norder P\nadd 1 A 2\nplace 1\nmove A 1 SOUTH MAIN\nshow 1\n",
			"order 1\norder 1 waits for A\norder 1 P: waiting\n  2 x A X 1.00 = 2.00\ntotal 2.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Random scripts with quantities by the kilo, waiting orders, returns and cancels: the shop never fails on a valid line,
// and what it keeps is consistent, and no order waits for what there is.
func TestRandomWaitingScriptsStayConsistent(t *testing.T) {
	kilo := func() string { m := 1 + rand.Intn(5000); return fmt.Sprintf("%d.%03d", m/1000, m%1000) }
	places := []string{"MAIN", "SOUTH"}
	for range 200 {
		s := New()
		for _, line := range []string{"product A \"Kilo\" 1.25 10% kg", "product B \"Unit\" 2.00", "warehouse SOUTH"} {
			s.Line(line)
		}
		for range 100 {
			var line string
			switch rand.Intn(15) {
			case 0:
				line = fmt.Sprintf("receive A %s %s", kilo(), places[rand.Intn(2)])
			case 1:
				line = fmt.Sprintf("receive B %d", 1+rand.Intn(6))
			case 2:
				line = fmt.Sprintf("order C%d", rand.Intn(3))
			case 3, 4:
				line = fmt.Sprintf("add %d A %s", 1+rand.Intn(4), kilo())
			case 5:
				line = fmt.Sprintf("add %d B %d", 1+rand.Intn(4), 1+rand.Intn(3))
			case 6:
				line = fmt.Sprintf("place %d", 1+rand.Intn(6))
			case 7:
				line = fmt.Sprintf("ship %d", 1+rand.Intn(6))
			case 8:
				line = fmt.Sprintf("return %d A %s %s", 1+rand.Intn(6), kilo(), places[rand.Intn(2)])
			case 9:
				line = fmt.Sprintf("cancel %d", 1+rand.Intn(6))
			case 10:
				line = fmt.Sprintf("move A %s %s %s", kilo(), places[rand.Intn(2)], places[rand.Intn(2)])
			case 11:
				line = fmt.Sprintf("show %d", 1+rand.Intn(6))
			case 12:
				line = "orders waiting"
			case 13:
				line = fmt.Sprintf("bulk A %s %d.%02d", kilo(), 1+rand.Intn(9), rand.Intn(100))
			default:
				line = "customers"
			}
			out := s.Line(line)
			if strings.Contains(out, "bad command") {
				t.Fatalf("%q is a bad command in a random script", line)
			}
			checkConsistent(t, s)
			checkBills(t, s)
			checkReturns(t, s)
			checkWaiting(t, s)
		}
	}
}

// checkWaiting is what must hold of the orders that wait: nothing is reserved for them, and each has a line that has
// not enough free, since whatever would make one fit places it.
func checkWaiting(t *testing.T, s *Shop) {
	t.Helper()
	for i, o := range s.orders {
		if o.state != waiting {
			continue
		}
		if o.unsent() != 0 {
			t.Fatalf("order %d waits and has %d reserved", i+1, o.unsent())
		}
		if _, short := o.short(); !short {
			t.Fatalf("order %d waits, but every line of it has enough free", i+1)
		}
	}
}
