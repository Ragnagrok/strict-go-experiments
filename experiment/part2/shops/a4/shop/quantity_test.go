package shop

import (
	"math/big"
	"math/rand"
	"testing"
)

// The start of the scripts of kilos: 7.5 kg of apples and 2 pens at MAIN, 2.75 kg at SOUTH, and the draft 1, of Ana Paz.
const weighed = `warehouse SOUTH
product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
receive APPLE 7.5
receive APPLE 2.750 SOUTH
receive PEN 2.0
order "Ana Paz"
`

func TestKilos(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example", weighed + "add 1 APPLE 1.25\nadd 1 PEN 2\nplace 1\norder Bo\nadd 2 APPLE 2\nplace 2\nstock\nship 1\nreturn 1 APPLE 0.50\nshow 1\nstock\n",
			`order 1
order 2
APPLE 10.25 kg (3.25 kg reserved)
  MAIN 7.5 kg (3.25 kg reserved)
  SOUTH 2.75 kg
PEN 2 (2 reserved)
  MAIN 2 (2 reserved)
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.5 kg (2 kg reserved)
  MAIN 6.75 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 0
`},
		{"none, and whole ones", "product A a 1.00 10% kg\nstock\nreceive A 10.000\nstock\nreceive A 0.001\nstock\n", "A 0 kg\nA 10 kg\nA 10.001 kg\n"},
		{"in several warehouses, and what did leave", weighed + "add 1 APPLE 8.125\nplace 1\nship 1 SOUTH\ncancel 1\nshow 1\n",
			`order 1
parcel 1 from SOUTH: 0.625 kg APPLE
order 1 Ana Paz: shipped
  0.625 kg x APPLE Red apple 1.50 = 0.94
total 0.94
parcel 1 from SOUTH: 0.625 kg APPLE
`},
		{"bulk", weighed + "bulk APPLE 2.5 1.00\nadd 1 APPLE 2.499\norders\nadd 1 APPLE 0.001\norders\n",
			"order 1\n1 Ana Paz draft 3.75\n1 Ana Paz draft 2.50\n"},
		{"returns, by parts, give back all", "product A a 1.00 10% kg\nreceive A 1\norder Bo\nadd 1 A 0.3\nplace 1\nship 1\nreturn 1 A 0.1\nreturn 1 A 0.15\nreturn 1 A 0.051\nreturn 1 A 0.05\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 0.3 kg A\nrefund 0.11\nrefund 0.17\nerror: not enough A was sent\nrefund 0.05\nBo owes nothing\n"},
		{"a product stays sold as it was", weighed + "product APPLE Apple 9.00\nproduct PEN Pen 9.00 10% kg\nproduct APPLE Apple 3.00 kg\nproduct PEN Pen 4.00\nadd 1 APPLE 1\nadd 1 PEN 1\nshow 1\n",
			"order 1\nerror: APPLE is sold by the kilo\nerror: PEN is sold by the unit\n" +
				"order 1 Ana Paz: draft\n  1 kg x APPLE Apple 3.00 = 3.00\n  1 x PEN Pen 4.00 = 4.00\ntotal 7.00\n"},
		{"errors of a part of a unit", weighed + `receive NO 1.5 EAST
receive PEN 1.5 EAST
receive PEN 1.5
bulk NO 1.5 1.00
bulk PEN 1.5 1.00
move PEN 9.5 EAST SOUTH
move PEN 9.5 SOUTH EAST
move PEN 9.5 MAIN SOUTH
add 2 PEN 1.5
add 1 NO 1.5
add 1 PEN 1.5
add 1 PEN 1.0
return 1 PEN 1.5
place 1
add 1 PEN 1.5
ship 1
return 1 PEN 1.5 EAST
return 1 APPLE 1.5
return 1 PEN 1.5
`, `order 1
error: no product NO
error: no warehouse EAST
error: PEN is sold by the unit
error: no product NO
error: PEN is sold by the unit
error: no warehouse EAST
error: no warehouse EAST
error: PEN is sold by the unit
error: no order 2
error: no product NO
error: PEN is sold by the unit
error: order 1 is draft
error: PEN is sold by the unit
parcel 1 from MAIN: 1 PEN
error: no warehouse EAST
error: order 1 has no APPLE
error: PEN is sold by the unit
`},
		{"large quantities", "product A a 9999999.99 100% kg\nreceive A 999999.999\nreceive A 999999.999\norder Bo\nadd 1 A 999999.999\nadd 1 A 999999.999\nplace 1\nship 1\nreturn 1 A 999999.999\nreturn 1 A 999999.999\n",
			"order 1\nparcel 1 from MAIN: 1999999.998 kg A\nrefund 19999999960000.00\nrefund 19999999960000.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestTimes(t *testing.T) {
	for range 10000 {
		m, q := rand.Int63n(1e9), rand.Int63n(1<<(1+rand.Intn(33)))
		// The floor of (m * q + 500) / 1000.
		want := new(big.Int).Mul(big.NewInt(m), big.NewInt(q))
		want.Add(want, big.NewInt(500)).Div(want, big.NewInt(1000))
		if got := money(m).times(quantity(q)); int64(got) != want.Int64() {
			t.Fatalf("%s at %s is %s, not %d cents", quantity(q), money(m), got, want)
		}
	}
}
