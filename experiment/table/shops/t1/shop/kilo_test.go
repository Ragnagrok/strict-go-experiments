package shop

import (
	"math/big"
	"math/rand"
	"testing"
)

func TestKilosAndWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example of kilos", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 6.750
receive APPLE 2.75 SOUTH
receive PEN 1.0
receive PEN 1 SOUTH
order "Ana Paz"
order Bo
add 1 APPLE 1.25
add 1 PEN 2
add 2 APPLE 2.0
place 1
place 2
ship 1 MAIN
return 1 APPLE 0.5
show 1
stock
`, `order 1
order 2
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
refund 0.75
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
returned 0.5 kg APPLE 0.75
APPLE 8.75 kg (2 kg reserved)
  MAIN 6 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
`},
		{"a product is sold as it was", `product A a 1.00 kg
product B b 1.00 10%
product A a 1.00
product A a 1.00 5%
product B b 1.00 kg
product B b 1.00 5% kg
product A z 2.00 5% kg
product C kg 1.00 kg
order Bo
add 1 A 0.125
add 1 A 0.005
add 1 C 3.000
show 1
stock
`, `error: A is sold by the kilo
error: A is sold by the kilo
error: B is sold by the unit
error: B is sold by the unit
order 1
order 1 Bo: draft
  0.13 kg x A z 2.00 = 0.26
  3 kg x C kg 1.00 = 3.00
net 3.26
tax 5% 0.01
total 3.27
A 0 kg
B 0
C 0 kg
`},
		{"what is sold by the unit is whole, and when that is looked at", products + `bulk X 1.5 1.00
bulk PEN 1.5 1.00
receive X 1.5
receive PEN 1.5 SOUTH
receive PEN 1.5
move X 1.5 MAIN SOUTH
move PEN 1.5 MAIN SOUTH
move PEN 1.5 MAIN MAIN
move PEN 1.000 MAIN MAIN
add 1 PEN 1.5
order Bo
add 1 X 1.5
add 1 APPLE 2.00
return 1 APPLE 1.5
place 1
add 1 PEN 1.5
add 1 PEN 1
return 1 APPLE 1.5
ship 1
return 1 APPLE 1.5 SOUTH
return 1 PEN 1.5
return 1 APPLE 9.5
return 1 APPLE 9
`, `error: no product X
error: PEN is sold by the unit
error: no product X
error: no warehouse SOUTH
error: PEN is sold by the unit
error: no product X
error: no warehouse SOUTH
error: PEN is sold by the unit
error: not enough PEN in MAIN
error: no order 1
order 1
error: no product X
error: order 1 is draft
error: PEN is sold by the unit
error: order 1 is placed
error: order 1 is placed
parcel 1 from MAIN: 2 APPLE
error: no warehouse SOUTH
error: order 1 has no PEN
error: APPLE is sold by the unit
error: not enough APPLE was sent
`},
		{"bulk prices, discounts, taxes and parts of kilos", `product A a 1.99 10% kg
bulk A 2.5 1.01
code OFF 10%
warehouse SOUTH
receive A 1.005
receive A 1.75 SOUTH
order Bo
use 1 OFF
add 1 A 2.499
show 1
add 1 A 0.001
place 1
ship 1 MAIN
show 1
cancel 1
show 1
return 1 A 0.335
return 1 A 0.67
balance Bo
`, `order 1
order 1 Bo: draft
  2.499 kg x A a 1.99 = 4.97
code OFF -0.50
net 4.47
tax 10% 0.45
total 4.92
parcel 1 from MAIN: 1.005 kg A
order 1 Bo: sending
  2.5 kg x A a 1.01 = 2.53
code OFF -0.25
net 2.28
tax 10% 0.23
total 2.51
parcel 1 from MAIN: 1.005 kg A
order 1 Bo: shipped
  1.005 kg x A a 1.01 = 1.02
code OFF -0.10
net 0.92
tax 10% 0.09
total 1.01
parcel 1 from MAIN: 1.005 kg A
refund 0.34
refund 0.67
Bo owes nothing
`},
		{"orders wait their turn, and one that fits goes before", products + `order A
order B
order C
order D
add 1 APPLE 12
add 1 PEN 1
add 2 PEN 1
add 2 APPLE 11
add 3 PEN 2
add 4 APPLE 10
place 2
place 1
place 3
place 4
orders waiting
stock
receive PEN 2
receive APPLE 1
cancel 4
receive PEN 1
receive APPLE 50
orders waiting
receive PEN 1
orders waiting
stock
`, `order 1
order 2
order 3
order 4
order 2 waits for PEN
order 1 waits for APPLE
order 3 waits for PEN
1 A waiting 20.00
2 B waiting 18.50
3 C waiting 4.00
APPLE 10 (10 reserved)
PEN 0
order 3 placed
order 2 placed
1 A waiting 20.00
order 1 placed
APPLE 61 (23 reserved)
PEN 4 (4 reserved)
`},
		{"an order that waits", products + `code OFF 10%
order Bo
order Eva
limit Bo 14.84
add 1 APPLE 11
use 1 OFF
place 1
limit Bo 14.85
place 1
place 1
ship 1
add 1 PEN 1
remove 1 APPLE
use 1 none
return 1 APPLE 1
balance Bo
code OFF 50%
product APPLE Green 9.00
show 1
cancel 1
cancel 1
orders
balance Bo
receive APPLE 5
stock
`, `order 1
order 2
error: Bo would owe 14.85, over 14.84
order 1 waits for APPLE
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
Bo owes 14.85
order 1 Bo: waiting
  11 x APPLE Red apple 1.50 = 16.50
code OFF -1.65
net 14.85
total 14.85
error: order 1 is cancelled
1 Bo cancelled 14.85
2 Eva draft 0.00
Bo owes nothing
APPLE 15
PEN 0
`},
		{"returns place orders, and a limit does not stop one that waits", products + `order Bo
order Eva
order Ana
add 1 APPLE 9
place 1
ship 1
add 2 APPLE 3
place 2
limit Eva 0.00
add 3 APPLE 2
place 3
return 1 APPLE 1
return 1 APPLE 4
show 2
`, `order 1
order 2
order 3
parcel 1 from MAIN: 9 APPLE
order 2 waits for APPLE
order 3 waits for APPLE
refund 1.50
order 3 placed
refund 6.00
order 2 placed
order 2 Eva: placed
  3 x APPLE Red apple 1.50 = 4.50
total 4.50
`},
		{"many kilos", "product A a 9999999.99 100% kg\nreceive A 999999.999\nreceive A 999999.999\nreceive A 999999.999\nreceive A 999999.999\norder Bo\nadd 1 A 999999.999\nadd 1 A 999999.999\nadd 1 A 999999.999\nadd 1 A 999999.999\nplace 1\nship 1\nreturn 1 A 999999.999\nreturn 1 A 999999.999\nreturn 1 A 999999.999\nreturn 1 A 999999.999\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 3999999.996 kg A\nrefund 19999999960000.00\nrefund 19999999960000.00\nrefund 19999999960000.00\nrefund 19999999960000.00\nBo owes nothing\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// The sums of money are those of numbers of any size, with a half cent rounded up.
func TestRounding(t *testing.T) {
	half := func(a, b, over int64) Money {
		n := new(big.Int).Mul(big.NewInt(a), big.NewInt(2*b))
		n.Add(n, big.NewInt(over))
		return Money(n.Div(n, big.NewInt(2*over)).Int64())
	}
	for range 10_000 {
		m, all := rand.Int63n(1_000_000_000), 1+rand.Int63n(9_000_000_000)
		some := 1 + rand.Int63n(all)
		if got, want := Money(m).times(Qty(all)), half(m, all, 1000); got != want {
			t.Fatalf("%d of %d cost %d, not %d", all, m, got, want)
		}
		c := rand.Int63n(1_000_000_000_000_000)
		if got, want := Money(c).share(Qty(some), Qty(all)), half(c, some, all); got != want {
			t.Fatalf("%d of %d, of %d, are %d, not %d", some, all, c, got, want)
		}
	}
}
