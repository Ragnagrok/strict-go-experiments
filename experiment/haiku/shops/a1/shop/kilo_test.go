package shop

import "testing"

// Each script is a whole run of the program for the products sold by the kilo of CHANGES.md.
func TestSoldByTheKilo(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example of CHANGES.md, with its numbers", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 6.75
receive APPLE 2.75 SOUTH
receive PEN 2 SOUTH
order "Ana Paz"
add 1 APPLE 1.25
add 1 PEN 2
place 1
order Bo
add 2 APPLE 2
place 2
ship 1 MAIN
show 1
return 1 APPLE 0.5
show 1
stock
`, `order 1
order 2
parcel 1 from MAIN: 1.25 kg APPLE
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE
refund 0.75
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE
returned 0.5 kg APPLE 0.75
APPLE 8.75 kg (2 kg reserved)
  MAIN 6 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 2 (2 reserved)
  SOUTH 2 (2 reserved)
`},
		{"the errors of the units and the kilos, in order", `product APPLE "Red apple" 1.50 kg
product PEN "Pen" 2.00
product APPLE "Red apple" 1.50
product PEN "Pen" 2.00 kg
receive PEN 1.5
receive NOPE 1.5
receive APPLE 0.5
receive APPLE 0.5 NOPE
order C
add 1 PEN 0.5
add 1 APPLE 0.5
add 2 PEN 0.5
bulk PEN 1.5 1.00
bulk APPLE 1.5 1.00
move PEN 1.5 MAIN MAIN
show 1
`, `error: APPLE is sold by the kilo
error: PEN is sold by the unit
error: PEN is sold by the unit
error: no product NOPE
error: no warehouse NOPE
order 1
error: PEN is sold by the unit
error: no order 2
error: PEN is sold by the unit
error: PEN is sold by the unit
order 1 C: draft
  0.5 kg x APPLE Red apple 1.50 = 0.75
total 0.75
`},
		{"a line costs its quantity by the price, rounded to the cent, a half up", `product X "x" 0.05 kg
product Y "y" 1.50 kg
order C
add 1 X 0.5
add 1 Y 0.125
show 1
`, `order 1
order 1 C: draft
  0.5 kg x X x 0.05 = 0.03
  0.125 kg x Y y 1.50 = 0.19
total 0.22
`},
		{"a bulk QTY may have decimals, and a kilo is written with no decimals that say nothing", `product APPLE "Red apple" 1.50 kg
bulk APPLE 2.5 1.00
receive APPLE 3
order C
add 1 APPLE 2.5
show 1
add 1 APPLE 0.5
show 1
add 1 APPLE 0.125
show 1
stock
`, `order 1
order 1 C: draft
  2.5 kg x APPLE Red apple 1.00 = 2.50
total 2.50
order 1 C: draft
  3 kg x APPLE Red apple 1.00 = 3.00
total 3.00
order 1 C: draft
  3.125 kg x APPLE Red apple 1.00 = 3.13
total 3.13
APPLE 3 kg
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
