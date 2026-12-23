package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestReturns(t *testing.T) {
	apple := "product APPLE \"Red apple\" 1.00 10%\nreceive APPLE 10\n"
	for _, c := range []struct{ name, input, want string }{
		{"the goods come back to MAIN, and the customer is given back their share of the cost",
			apple + "order \"Ana Paz\"\nadd 1 APPLE 3\nplace 1\nship 1\nreturn 1 APPLE 1\nreturn 1 APPLE 2\nstock\nshow 1\n",
			"order 1\nparcel 1 from MAIN: 3 APPLE\nrefund 1.10\nrefund 2.20\nAPPLE 10\n" +
				"order 1 Ana Paz: shipped\n  3 x APPLE Red apple 1.00 = 3.00\nnet 3.00\ntax 10% 0.30\ntotal 3.30\n" +
				"parcel 1 from MAIN: 3 APPLE\nreturned 3 APPLE 3.30\n"},
		{"all of a line back gives back all of its cost, and no more",
			apple + "order A\nadd 1 APPLE 3\nplace 1\nship 1\nreturn 1 APPLE 3\nreturn 1 APPLE 1\n",
			"order 1\nparcel 1 from MAIN: 3 APPLE\nrefund 3.30\nerror: not enough APPLE was sent\n"},
		{"a share of a discounted line is rounded to the cent, a half up",
			"product P \"Mint\" 0.05\nreceive P 2\ncode HALF 50% P\norder A\nadd 1 P 2\nuse 1 HALF\nplace 1\nship 1\nreturn 1 P 1\n",
			"order 1\nparcel 1 from MAIN: 2 P\nrefund 0.03\n"},
		{"the errors of return, in their order",
			apple + "order A\nadd 1 APPLE 2\nreturn 7 APPLE 1\nreturn 1 APPLE 1 SOUTH\nreturn 1 APPLE 1\n" +
				"place 1\nreturn 1 APPLE 1\nreturn 1 PEN 1\nreturn 1 APPLE 3\nship 1\nreturn 1 PEN 1\nreturn 1 APPLE 3\nreturn 1 APPLE 1\nstock\n",
			"order 1\nerror: no order 7\nerror: no warehouse SOUTH\nerror: order 1 is draft\n" +
				"error: order 1 is placed\nerror: order 1 is placed\nerror: order 1 is placed\n" +
				"parcel 1 from MAIN: 2 APPLE\nerror: order 1 has no PEN\nerror: not enough APPLE was sent\n" +
				"refund 1.10\nAPPLE 9\n"},
		{"what a sending order sent from one warehouse comes back into another; cancel is refused once something has come back",
			"product APPLE \"Red apple\" 1.50\nreceive APPLE 2\nwarehouse SOUTH\nreceive APPLE 4 SOUTH\n" +
				"order A\nadd 1 APPLE 6\nplace 1\nship 1 SOUTH\nreturn 1 APPLE 1 SOUTH\ncancel 1\nreturn 1 APPLE 3 MAIN\n" +
				"stock\nship 1\nshow 1\norders\n",
			"order 1\nparcel 1 from SOUTH: 4 APPLE\nrefund 1.50\nerror: order 1 has returns\nrefund 4.50\n" +
				"APPLE 6 (2 reserved)\n  MAIN 5 (2 reserved)\n  SOUTH 1\n" +
				"parcel 2 from MAIN: 2 APPLE\n" +
				"order 1 A: shipped\n  6 x APPLE Red apple 1.50 = 9.00\ntotal 9.00\n" +
				"parcel 1 from SOUTH: 4 APPLE\nparcel 2 from MAIN: 2 APPLE\nreturned 4 APPLE 6.00\n" +
				"1 A shipped 9.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Random scripts with returns, payments and limits: the shop never fails, and what is kept is consistent.
func TestRandomReturnScriptsStayConsistent(t *testing.T) {
	skus := []string{"A", "B"}
	customers := []string{"Ana", "Bo Li"}
	pick := func(xs []string) string { return xs[rand.Intn(len(xs))] }
	for range 200 {
		s := New()
		for _, line := range []string{"product A X 1.00 10%", "product B Y 2.50", "receive A 9", "receive B 9", "warehouse SOUTH"} {
			s.Line(line)
		}
		for range 80 {
			var line string
			switch rand.Intn(14) {
			case 0:
				line = fmt.Sprintf("product %s \"P %d\" %d.%02d %d%%", pick(skus), rand.Intn(9), 1+rand.Intn(20), rand.Intn(100), rand.Intn(101))
			case 1:
				line = fmt.Sprintf("receive %s %d %s", pick(skus), 1+rand.Intn(20), pick([]string{"MAIN", "SOUTH"}))
			case 2:
				line = fmt.Sprintf("order \"%s\"", pick(customers))
			case 3, 4:
				line = fmt.Sprintf("add %d %s %d", 1+rand.Intn(6), pick(skus), 1+rand.Intn(4))
			case 5:
				line = fmt.Sprintf("place %d", 1+rand.Intn(6))
			case 6:
				line = fmt.Sprintf("ship %d %s", 1+rand.Intn(6), pick([]string{"MAIN", "SOUTH"}))
			case 7, 8:
				line = fmt.Sprintf("return %d %s %d %s", 1+rand.Intn(6), pick(skus), 1+rand.Intn(4), pick([]string{"MAIN", "SOUTH"}))
			case 9:
				line = fmt.Sprintf("cancel %d", 1+rand.Intn(6))
			case 10:
				line = fmt.Sprintf("pay \"%s\" %d.%02d", pick(customers), rand.Intn(30), 1+rand.Intn(99))
			case 11:
				line = fmt.Sprintf("limit \"%s\" %d.%02d", pick(customers), rand.Intn(40), rand.Intn(100))
			case 12:
				line = fmt.Sprintf("balance \"%s\"", pick(customers))
			default:
				line = "customers"
			}
			out := s.Line(line)
			if strings.Contains(out, "bad command") {
				t.Fatalf("%q is a bad command in a random script", line)
			}
			checkConsistent(t, s)
			checkReturns(t, s)
		}
	}
}

// checkReturns is what must hold of returns: nothing comes back that was not sent, and what was given back for a line
// is the share of its cost that has come back.
func checkReturns(t *testing.T, s *Shop) {
	t.Helper()
	for _, o := range s.orders {
		b := s.billOf(o)
		for i, l := range o.lines {
			row := b.rows[i]
			cost := row.net() + row.tax()
			if l.returned > l.sent() || l.given != shareOf(cost, l.returned, row.qty) {
				t.Fatalf("order %d %s: returned %d of %d sent, given %d for a cost of %d",
					i, l.product.sku, l.returned, l.sent(), l.given, cost)
			}
		}
	}
}
