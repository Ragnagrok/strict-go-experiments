package shop

import "testing"

// Three of A cost 1.00 with the discount, and 1.10 with the tax; order 1 is shipped.
const sold = `warehouse SOUTH
product A a 0.50 10%
product B b 1.00
receive A 5
receive B 5
code C 0.50 A
order "Ana Paz"
add 1 A 3
add 1 B 1
use 1 C
place 1
ship 1
`

const soldAnswer = "order 1\nparcel 1 from MAIN: 3 A, 1 B\n"

func TestReturns(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"one by one gives back all", sold + "return 1 A 1\nreturn 1 A 1\nreturn 1 A 1\nreturn 1 A 1\n",
			soldAnswer + "refund 0.37\nrefund 0.36\nrefund 0.37\nerror: not enough A was sent\n"},
		{"show, stock and orders", sold + "return 1 B 1 SOUTH\nreturn 1 A 2\nshow 1\nstock\norders\n", soldAnswer + `refund 1.00
refund 0.73
order 1 Ana Paz: shipped
  3 x A a 0.50 = 1.50
  1 x B b 1.00 = 1.00
code C -0.50
net 2.00
tax 10% 0.10
total 2.10
parcel 1 from MAIN: 3 A, 1 B
returned 2 A 0.73
returned 1 B 1.00
A 4
  MAIN 4
B 5
  MAIN 4
  SOUTH 1
1 Ana Paz shipped 2.10
`},
		{"a refund of nothing", sold + "code C 100%\norder Bo\nadd 2 A 1\nuse 2 C\nplace 2\nship 2\nreturn 2 A 1\nbalance Bo\n",
			soldAnswer + "order 2\nparcel 1 from MAIN: 1 A\nrefund 0.00\nBo owes nothing\n"},
		{"what is returned is sold again", sold + "return 1 A 3 SOUTH\norder Bo\nadd 2 A 5\nplace 2\nship 2\n",
			soldAnswer + "refund 1.10\norder 2\nparcel 1 from MAIN: 2 A\nparcel 2 from SOUTH: 3 A\n"},
		{"at the prices of the order", sold + "product A x 9.00\ncode C 1%\nreturn 1 A 3\n", soldAnswer + "refund 1.10\n"},
		{"errors", sold + "order Bo\nadd 2 A 1\nreturn 7 X 9 W\nreturn 2 X 9 W\nreturn 2 X 9\nplace 2\nreturn 2 A 1\ncancel 2\nreturn 2 A 1\nreturn 1 X 9\nreturn 1 A 4\ncancel 1\n",
			soldAnswer + "order 2\nerror: no order 7\nerror: no warehouse W\nerror: order 2 is draft\nerror: order 2 is placed\n" +
				"error: order 2 is cancelled\nerror: order 1 has no X\nerror: not enough A was sent\nerror: order 1 is shipped\n"},
		{"while it is sending", spread + "place 1\nship 1 MAIN\nreturn 1 PEN 1\nreturn 1 APPLE 7\nreturn 1 APPLE 2 NORTH\ncancel 1\nreturn 1 APPLE 5\nship 1\nreturn 1 APPLE 6\ncancel 1\n", `order 1
parcel 1 from MAIN: 6 APPLE
error: not enough PEN was sent
error: not enough APPLE was sent
refund 2.20
error: order 1 has returns
error: not enough APPLE was sent
parcel 2 from SOUTH: 2 APPLE, 1 PEN
refund 6.60
error: order 1 is shipped
`},
		{"after what did not leave was cancelled", spread + "code C 3.00\nuse 1 C\nplace 1\nship 1 MAIN\ncancel 1\nreturn 1 PEN 1\nreturn 1 APPLE 4\nreturn 1 APPLE 2\nbalance \"Ana Paz\"\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nerror: order 1 has no PEN\nrefund 2.20\nrefund 1.10\nAna Paz owes nothing\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestPart(t *testing.T) {
	for _, c := range []struct {
		all      Money
		some, of Quantity
		want     Money
	}{
		{100, 1, 3, 33}, {100, 2, 3, 67}, {1, 1, 2, 1}, {5, 1, 2, 3}, {0, 1, 2, 0},
		{199_999_999_800_000_000, 999_999, 999_999, 199_999_999_800_000_000},
		{39_999_999_999, 39_999_999_999, 40_000_000_000, 39_999_999_998},
	} {
		if got := c.all.part(c.some, c.of); got != c.want {
			t.Errorf("%d of %d of %v: %v, want %v", c.some, c.of, c.all, got, c.want)
		}
	}
}
