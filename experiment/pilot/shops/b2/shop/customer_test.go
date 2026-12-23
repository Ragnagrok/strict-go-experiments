package shop

import (
	"strings"
	"testing"
)

// sold is an order of Ana Paz with 3 APPLE that cost 1.00 in all, 2 in MAIN and 1 in SOUTH, and 1 PEN in MAIN of 2.42.
const sold = `product APPLE "Red apple" 0.50
bulk APPLE 3 0.37
code C 0.11 APPLE
product PEN "Blue pen" 2.00 21%
warehouse SOUTH
receive APPLE 2
receive APPLE 1 SOUTH
receive PEN 1
order "Ana Paz"
add 1 APPLE 3
add 1 PEN 1
use 1 C
place 1
`

func TestReturns(t *testing.T) {
	const parcels = "order 1\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nparcel 2 from SOUTH: 1 APPLE\n"
	for _, c := range []struct{ name, input, want string }{
		{"one by one gives back the whole", sold + "ship 1\nreturn 1 APPLE 1\nreturn 1 APPLE 1 SOUTH\nreturn 1 APPLE 1 SOUTH\nreturn 1 APPLE 1\nreturn 1 PEN 1\nstock\nshow 1\norders\nbalance \"Ana Paz\"\n",
			parcels + `refund 0.33
refund 0.34
refund 0.33
error: not enough APPLE was sent
refund 2.42
APPLE 3
  MAIN 1
  SOUTH 2
PEN 1
  MAIN 1
order 1 Ana Paz: shipped
  3 x APPLE Red apple 0.37 = 1.11
  1 x PEN Blue pen 2.00 = 2.00
code C -0.11
net 3.00
tax 21% 0.42
total 3.42
parcel 1 from MAIN: 2 APPLE, 1 PEN
parcel 2 from SOUTH: 1 APPLE
returned 3 APPLE 1.00
returned 1 PEN 2.42
1 Ana Paz shipped 3.42
Ana Paz owes nothing
`},
		{"they are shown in the order of the lines", sold + "ship 1\nreturn 1 PEN 1\nreturn 1 APPLE 2\nshow 1\n",
			parcels + "refund 2.42\nrefund 0.67\norder 1 Ana Paz: shipped\n  3 x APPLE Red apple 0.37 = 1.11\n  1 x PEN Blue pen 2.00 = 2.00\ncode C -0.11\nnet 3.00\ntax 21% 0.42\ntotal 3.42\n" +
				"parcel 1 from MAIN: 2 APPLE, 1 PEN\nparcel 2 from SOUTH: 1 APPLE\nreturned 2 APPLE 0.67\nreturned 1 PEN 2.42\n"},
		{"the errors", sold + "return 2 X 1 N\nreturn 1 X 1 N\nreturn 1 X 1\nship 1 SOUTH\nreturn 1 X 1\nreturn 1 APPLE 2\nreturn 1 PEN 1\nreturn 1 APPLE 1\nreturn 1 APPLE 1\ncancel 1\nship 1\ncancel 1\nreturn 1 APPLE 2\n",
			"order 1\nerror: no order 2\nerror: no warehouse N\nerror: order 1 is placed\nparcel 1 from SOUTH: 1 APPLE\nerror: order 1 has no X\nerror: not enough APPLE was sent\nerror: not enough PEN was sent\n" +
				"refund 0.33\nerror: not enough APPLE was sent\nerror: order 1 has returns\nparcel 2 from MAIN: 2 APPLE, 1 PEN\nerror: order 1 is shipped\nrefund 0.67\n"},
		// Of the 3 APPLE, the one that left is now all of the line, and costs 0.37 less the 0.11 of the code.
		{"after a cancel, only the lines that are left", sold + "ship 1 SOUTH\ncancel 1\nreturn 1 PEN 1\nreturn 1 APPLE 1\nbalance \"Ana Paz\"\n",
			"order 1\nparcel 1 from SOUTH: 1 APPLE\nerror: order 1 has no PEN\nrefund 0.26\nAna Paz owes nothing\n"},
		{"what came back can be sold again", "product A a 1.00\nreceive A 1\norder Bo\nadd 1 A 1\nplace 1\nship 1\nreturn 1 A 1\norder Al\nadd 2 A 1\nplace 2\nship 2\n",
			"order 1\nparcel 1 from MAIN: 1 A\nrefund 1.00\norder 2\nparcel 1 from MAIN: 1 A\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestAccounts(t *testing.T) {
	const three = "product A a 10.00\nreceive A 100\norder Bo\norder Al\norder \"Bo\"\nadd 1 A 1\nadd 2 A 2\nadd 3 A 3\n"
	const numbers = "order 1\norder 2\norder 3\n"
	for _, c := range []struct{ name, input, want string }{
		{"no customers", "customers\nbalance Bo\npay Bo 1.00\nlimit Bo 1.00\nlimit Bo none\n", strings.Repeat("error: no customer Bo\n", 4)},
		{"only what is placed is owed", three + "customers\nplace 1\nplace 3\nbalance Bo\nship 1\nbalance Bo\ncancel 3\nbalance Bo\ncancel 2\ncustomers\n",
			numbers + "Al owes nothing\nBo owes nothing\nBo owes 40.00\nparcel 1 from MAIN: 1 A\nBo owes 40.00\nBo owes 10.00\nAl owes nothing\nBo owes 10.00\n"},
		{"paying", three + "place 1\npay Bo 4.50\nbalance Bo\npay \"Bo\" 5.50\nbalance Bo\npay Bo 0.05\ncustomers\n",
			numbers + "Bo owes 5.50\nBo owes nothing\nAl owes nothing\nBo is owed 0.05\n"},
		{"by the code of each character", "order b\norder B\norder é\norder \"B a\"\norder z\ncustomers\n",
			"order 1\norder 2\norder 3\norder 4\norder 5\nB owes nothing\nB a owes nothing\nb owes nothing\nz owes nothing\né owes nothing\n"},
		{"the limit", three + "limit Bo 39.99\nplace 1\nplace 3\nstock\npay Bo 0.01\nplace 3\nbalance Bo\nlimit Bo 0.00\nbalance Bo\n",
			numbers + "error: Bo would owe 40.00, over 39.99\nA 100 (1 reserved)\nBo owes 39.99\nBo owes 39.99\n"},
		{"a limit of nothing, and none", three + "limit Al 0.00\nplace 2\npay Al 20.00\nplace 2\norder Al\nadd 4 A 1\nplace 4\nlimit Al none\nplace 4\nbalance Al\n",
			numbers + "error: Al would owe 20.00, over 0.00\norder 4\nerror: Al would owe 10.00, over 0.00\nAl owes 10.00\n"},
		{"it is the error also when there is not enough", three + "limit Bo 0.00\nadd 1 A 100\nplace 1\norders waiting\n", numbers + "error: Bo would owe 1010.00, over 0.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestPartOfALine(t *testing.T) {
	for _, c := range []struct {
		cost   Money
		of     Quantity
		qty    Quantity
		amount Money
	}{{100, 3, 1, 33}, {100, 3, 2, 67}, {1, 2, 1, 1}, {5, 10, 1, 1}, {4, 10, 1, 0}, {100, 3, 0, 0}, {999_999_999 * 999_999, 999_999, 999_998, 999_999_999 * 999_998},
		{9e15, 9e12, 9e12 - 1, 9e15 - 1000}} {
		l := newBillLine(item{sku: "A", soldBy: ByKilo}, label{name: "a", price: 0, tax: 0}, c.of, 0)
		l.cost = c.cost
		if got := l.partFor(c.qty); got != c.amount {
			t.Errorf("%s of %s that cost %s are %s, not %s", c.qty, c.of, c.cost, got, c.amount)
		}
	}
}
