package shop

import (
	"math/big"
	"math/rand"
	"testing"
)

// The start of the scripts of returns: the order 1, of Ana Paz, is placed, with 3 apples and a pen at MAIN and 4 more pens at SOUTH.
// The apples come to 4.05 and 0.41 of tax, and the pens to 9.00 and 1.89.
const sold = `warehouse SOUTH
product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 3
receive PEN 1
receive PEN 4 SOUTH
code TEN 10%
order "Ana Paz"
add 1 APPLE 3
add 1 PEN 5
use 1 TEN
place 1
`

const soldLines = `  3 x APPLE Red apple 1.50 = 4.50
  5 x PEN Blue pen 2.00 = 10.00
code TEN -1.45
net 13.05
tax 10% 0.41
tax 21% 1.89
total 15.35
`

func TestReturnsAndAccounts(t *testing.T) {
	const parcels = "parcel 1 from MAIN: 3 APPLE, 1 PEN\nparcel 2 from SOUTH: 4 PEN\n"
	for _, c := range []struct{ name, input, want string }{
		// 4.46 for 3 apples: 1.4867, 2.9733 and 4.46.
		{"returns, one by one, give back all that was paid", sold + "ship 1\nreturn 1 PEN 5 SOUTH\nreturn 1 APPLE 1\nreturn 1 APPLE 1\nreturn 1 APPLE 1\nshow 1\nstock\nbalance \"Ana Paz\"\norders\n",
			"order 1\n" + parcels + "refund 10.89\nrefund 1.49\nrefund 1.48\nrefund 1.49\norder 1 Ana Paz: shipped\n" + soldLines + parcels +
				"returned 3 APPLE 4.46\nreturned 5 PEN 10.89\nAPPLE 3\n  MAIN 3\nPEN 5\n  SOUTH 5\nAna Paz owes nothing\n1 Ana Paz shipped 15.35\n"},
		{"returns of one that is sending, of what was sent", sold + "ship 1 MAIN\nreturn 1 PEN 2\nreturn 1 PEN 1\nreturn 1 PEN 1\ncancel 1\nship 1\nreturn 1 PEN 4\ncancel 1\nbalance \"Ana Paz\"\n",
			"order 1\nparcel 1 from MAIN: 3 APPLE, 1 PEN\nerror: not enough PEN was sent\nrefund 2.18\nerror: not enough PEN was sent\nerror: order 1 has returns\n" +
				"parcel 2 from SOUTH: 4 PEN\nrefund 8.71\nerror: order 1 is shipped\nAna Paz owes 4.46\n"},
		{"returns after a cancel are of the lines that are left", sold + "ship 1 SOUTH\ncancel 1\nreturn 1 APPLE 1\nreturn 1 PEN 1\nbalance \"Ana Paz\"\n",
			"order 1\nparcel 1 from SOUTH: 4 PEN\nerror: order 1 has no APPLE\nrefund 2.18\nAna Paz owes 6.53\n"},
		{"errors of return", sold + "return 2 NO 1 EAST\nreturn 1 NO 1 EAST\nreturn 1 NO 1\norder Bo\nreturn 2 PEN 1\nship 1\nreturn 1 NO 1\nreturn 1 APPLE 4\n",
			"order 1\nerror: no order 2\nerror: no warehouse EAST\nerror: order 1 is placed\norder 2\nerror: order 2 is draft\n" + parcels +
				"error: order 1 has no NO\nerror: not enough APPLE was sent\n"},
		{"what is returned can be sold again", sold + "ship 1\nreturn 1 APPLE 2\norder Bo\nadd 2 APPLE 2\nplace 2\nship 2\n",
			"order 1\n" + parcels + "refund 2.97\norder 2\nparcel 1 from MAIN: 2 APPLE\n"},
		{"a refund of a very large line", "product A a 9999999.99 100%\nreceive A 999999\norder Bo\nadd 1 A 999999\nplace 1\nship 1\nreturn 1 A 999998\nreturn 1 A 1\n",
			"order 1\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nrefund 19999999.98\n"},
		{"the balance is of what is placed, sending or shipped", sold + "order Bo\norder \"Ana Paz\"\nadd 3 PEN 1\ncustomers\ncancel 1\ncustomers\nplace 3\ncustomers\n",
			"order 1\norder 2\norder 3\nAna Paz owes 15.35\nBo owes nothing\nAna Paz owes nothing\nBo owes nothing\nAna Paz owes 2.42\nBo owes nothing\n"},
		{"payments", sold + "pay Bo 1.00\nbalance Bo\npay \"Ana Paz\" 5.35\nbalance \"Ana Paz\"\npay \"Ana Paz\" 10.00\nbalance \"Ana Paz\"\npay \"Ana Paz\" 0.05\nbalance \"Ana Paz\"\n",
			"order 1\nerror: no customer Bo\nerror: no customer Bo\nAna Paz owes 10.00\nAna Paz owes nothing\nAna Paz is owed 0.05\n"},
		{"customers go by the code of each character", "order b\norder B\norder \"A b\"\norder A\norder A-b\norder b\ncustomers\n",
			"order 1\norder 2\norder 3\norder 4\norder 5\norder 6\nA owes nothing\nA b owes nothing\nA-b owes nothing\nB owes nothing\nb owes nothing\n"},
		{"limits", `product A a 10.00
receive A 5
limit Ana 1.00
order Ana
order Ana
add 1 A 2
add 2 A 1
limit Ana 20.00
place 1
place 2
stock
pay Ana 5.00
place 2
pay Ana 5.00
place 2
order Ana
add 3 A 9
place 3
remove 3 A
add 3 A 1
limit Ana 0.00
place 3
limit Ana none
place 3
balance Ana
`, `error: no customer Ana
order 1
order 2
error: Ana would owe 30.00, over 20.00
A 5 (2 reserved)
error: Ana would owe 25.00, over 20.00
order 3
error: Ana would owe 110.00, over 20.00
error: Ana would owe 30.00, over 0.00
Ana owes 30.00
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestShare(t *testing.T) {
	for range 10000 {
		// Of all sizes, up to what a few of the largest lines come to.
		whole := 1 + rand.Int63n(1<<(1+rand.Intn(33)))
		m, part := rand.Int63n(1<<(1+rand.Intn(53))), rand.Int63n(whole+1)
		// The floor of (2 * m * part + whole) / (2 * whole).
		want := new(big.Int).Mul(big.NewInt(2*m), big.NewInt(part))
		want.Add(want, big.NewInt(whole)).Div(want, big.NewInt(2*whole))
		if got := money(m).share(quantity(part), quantity(whole)); int64(got) != want.Int64() {
			t.Fatalf("%d of %d of %d is %d, not %d", part, whole, m, got, want)
		}
	}
}
