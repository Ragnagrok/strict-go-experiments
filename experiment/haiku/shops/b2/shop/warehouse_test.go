package shop

import "testing"

// TestWarehouses runs scripts for the warehouses of CHANGES.md. Each want was worked out from the text
// of CHANGES.md and SPEC.md, by hand.
func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the stock, with a line for each warehouse", `product APPLE "Red apple" 1.00
product PEN "Blue pen" 2.00
receive APPLE 6
warehouse SOUTH
receive APPLE 4 SOUTH
order "Ana Paz"
add 1 APPLE 3
place 1
stock
`, `order 1
APPLE 10 (3 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4
PEN 0
`},
		{"a placed order takes the first warehouse that has all, else what each has, and ships in parcels", `product APPLE "Red apple" 1.00
product PEN "Blue pen" 2.00
receive APPLE 2
receive PEN 1
warehouse SOUTH
receive APPLE 4 SOUTH
order "Ana Paz"
add 1 APPLE 6
add 1 PEN 1
place 1
show 1
ship 1
show 1
stock
`, `order 1
order 1 Ana Paz: placed
  6 x APPLE Red apple 1.00 = 6.00
  1 x PEN Blue pen 2.00 = 2.00
total 8.00
parcel 1 from MAIN: 2 APPLE, 1 PEN
parcel 2 from SOUTH: 4 APPLE
order 1 Ana Paz: shipped
  6 x APPLE Red apple 1.00 = 6.00
  1 x PEN Blue pen 2.00 = 2.00
total 8.00
parcel 1 from MAIN: 2 APPLE, 1 PEN
parcel 2 from SOUTH: 4 APPLE
APPLE 0
PEN 0
`},
		{"a part shipped leaves the order sending, and cancelling it keeps what left", `product A a 1.00
receive A 5
warehouse S
receive A 5 S
order x
add 1 A 8
place 1
ship 1 S
show 1
stock
orders sending
cancel 1
show 1
stock
`, `order 1
parcel 1 from S: 3 A
order 1 x: sending
  8 x A a 1.00 = 8.00
total 8.00
parcel 1 from S: 3 A
A 7 (5 reserved)
  MAIN 5 (5 reserved)
  S 2
1 x sending 8.00
order 1 x: shipped
  3 x A a 1.00 = 3.00
total 3.00
parcel 1 from S: 3 A
A 7
  MAIN 5
  S 2
`},
		{"what is wrong with warehouses and moves", `product A a 1.00
warehouse MAIN
warehouse S
warehouse S
warehouse bad
warehouse "S"
receive NOPE 1 S
receive A 1 NOPE
receive A 2 S
move NOPE 1 S MAIN
move A 1 NOPE NOPE2
move A 1 S NOPE
move A 9 S MAIN
move A 1 S MAIN
stock
`, `error: warehouse MAIN exists
error: warehouse S exists
error: bad command
error: bad command
error: no product NOPE
error: no warehouse NOPE
error: no product NOPE
error: no warehouse NOPE
error: no warehouse NOPE
error: not enough A in S
A 2
  MAIN 1
  S 1
`},
		{"a move does not move what is reserved", `product A a 1.00
receive A 4
warehouse S
order x
add 1 A 3
place 1
move A 2 MAIN S
move A 1 MAIN S
stock
`, `order 1
error: not enough A in MAIN
A 4 (3 reserved)
  MAIN 3 (3 reserved)
  S 1
`},
		{"placing needs all of it together, and ship names a warehouse with something of the order", `product A a 1.00
receive A 2
warehouse S
receive A 2 S
order x
add 1 A 5
place 1
stock
order y
ship 1
ship 1 MAIN
add 2 A 2
place 2
ship 2 S
ship 2 NOPE
ship 9
ship 2 MAIN
ship 2
cancel 2
show 2
orders sending
`, `order 1
order 1 waits for A
A 4
  MAIN 2
  S 2
order 2
error: order 1 is waiting
error: order 1 is waiting
error: order 2 has nothing in S
error: no warehouse NOPE
error: no order 9
parcel 1 from MAIN: 2 A
error: order 2 is shipped
error: order 2 is shipped
order 2 y: shipped
  2 x A a 1.00 = 2.00
total 2.00
parcel 1 from MAIN: 2 A
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
