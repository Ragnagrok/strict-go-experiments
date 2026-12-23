package shop

import "testing"

// TestKilo runs scripts for the products sold by the kilo of CHANGES.md. Each want was worked out from the
// text of CHANGES.md and SPEC.md, by hand.
func TestKilo(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a product sold by the kilo has decimals, and one sold by the unit does not", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
receive APPLE 6.5
receive PEN 3
order "Ana Paz"
add 1 APPLE 1.25
add 1 PEN 2
show 1
place 1
stock
ship 1
show 1
stock
add 1 PEN 1.5
return 1 PEN 0.5 MAIN
return 1 APPLE 0.5 MAIN
show 1
stock
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00 kg
product APPLE "Red apple" 1.60 kg
`, `order 1
order 1 Ana Paz: draft
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
APPLE 6.5 kg (1.25 kg reserved)
PEN 3 (2 reserved)
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
APPLE 5.25 kg
PEN 1
error: PEN is sold by the unit
error: PEN is sold by the unit
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 5.75 kg
PEN 1
error: APPLE is sold by the kilo
error: PEN is sold by the unit
`},
		{"what is wrong with the quantities of a unit, and with the kilo", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
receive PEN 1.5
receive PEN 0
receive PEN 0.0
receive APPLE 0.125
receive APPLE 1.000
receive NOPE 1.5
receive PEN 1.5 SOUTH
order x
add 1 PEN 1.5
add 1 APPLE 2.5
add 1 APPLE 0.5
add 1 APPLE 1.
bulk PEN 2.5 1.00
bulk APPLE 2.5 1.00
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00 kg
product PEN "Blue pen" 2.00 10%
product APPLE "Red apple" 1.50 kg
show 1
`, `error: PEN is sold by the unit
error: bad command
error: bad command
error: no product NOPE
error: no warehouse SOUTH
order 1
error: PEN is sold by the unit
error: bad command
error: PEN is sold by the unit
error: APPLE is sold by the kilo
error: PEN is sold by the unit
order 1 x: draft
  3 kg x APPLE Red apple 1.00 = 3.00
total 3.00
`},
		{"quantities are rounded to the cent, and written with what they need", `product APPLE Apple 1.51 kg
product BAG Bag 0.10 kg
receive APPLE 3
receive BAG 3.25
order x
add 1 APPLE 0.125
add 1 BAG 2.5
show 1
place 1
receive APPLE 0.001
stock
show 1
`, `order 1
order 1 x: draft
  0.125 kg x APPLE Apple 1.51 = 0.19
  2.5 kg x BAG Bag 0.10 = 0.25
total 0.44
APPLE 3.001 kg (0.125 kg reserved)
BAG 3.25 kg (2.5 kg reserved)
order 1 x: placed
  0.125 kg x APPLE Apple 1.51 = 0.19
  2.5 kg x BAG Bag 0.10 = 0.25
total 0.44
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
