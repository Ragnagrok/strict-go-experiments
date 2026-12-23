package shop

import (
	"strings"
	"testing"
)

// Each script is a whole run of the program for the warehouses of CHANGES.md.
func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a place takes the first warehouse that has all of it, and stock shows each one", `product APPLE "Red apple" 1.50
warehouse SOUTH
receive APPLE 6
receive APPLE 4 SOUTH
order "Ana Paz"
add 1 APPLE 3
place 1
stock
`, `order 1
APPLE 10 (3 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4
`},
		{"a place takes the first warehouse with all of it free, though a later one has more", `product A "a" 1.00
warehouse S
receive A 1
receive A 5 S
order C
add 1 A 3
place 1
stock
`, `order 1
A 6 (3 reserved)
  MAIN 1
  S 5 (3 reserved)
`},
		{"a line that fits in no warehouse is taken from each in order, and parcels are numbered in each order", `product A "a" 1.00
warehouse S
warehouse T
receive A 2
receive A 3 S
receive A 4 T
order C
add 1 A 6
place 1
stock
ship 1 S
orders sending
show 1
ship 1
stock
show 1
orders
`, `order 1
A 9 (6 reserved)
  MAIN 2 (2 reserved)
  S 3 (3 reserved)
  T 4 (1 reserved)
parcel 1 from S: 3 A
1 C sending 6.00
order 1 C: sending
  6 x A a 1.00 = 6.00
total 6.00
parcel 1 from S: 3 A
parcel 2 from MAIN: 2 A
parcel 3 from T: 1 A
A 3
  T 3
order 1 C: shipped
  6 x A a 1.00 = 6.00
total 6.00
parcel 1 from S: 3 A
parcel 2 from MAIN: 2 A
parcel 3 from T: 1 A
1 C shipped 6.00
`},
		{"cancelling a sending order ends it as shipped, with what left", `product A "a" 1.00
warehouse S
receive A 2
receive A 3 S
order C
add 1 A 4
place 1
ship 1 S
cancel 1
show 1
stock
ship 1
orders sending
`, `order 1
parcel 1 from S: 2 A
order 1 C: shipped
  2 x A a 1.00 = 2.00
total 2.00
parcel 1 from S: 2 A
A 3
  MAIN 2
  S 1
error: order 1 is shipped
`},
		{"ship names what the order has in a warehouse, and says when there is nothing", `product A "a" 1.00
warehouse S
receive A 2
order C
add 1 A 2
ship 1 S
place 1
ship 1 S
ship 1 NOPE
ship 2 NOPE
ship 1 MAIN
`, `order 1
error: order 1 is draft
error: order 1 has nothing in S
error: no warehouse NOPE
error: no order 2
parcel 1 from MAIN: 2 A
`},
		{"moves take what is free, and say what is wrong, FROM first", `product A "a" 1.00
warehouse S
receive A 5
order C
add 1 A 3
place 1
move A 3 MAIN S
move A 2 MAIN S
move A 1 S NOPE
move A 1 NOPE S
move NOPE 1 MAIN S
move A 1 MAIN NOPE
stock
`, `order 1
error: not enough A in MAIN
error: no warehouse NOPE
error: no warehouse NOPE
error: no product NOPE
error: no warehouse NOPE
A 5 (3 reserved)
  MAIN 3 (3 reserved)
  S 2
`},
		{"errors of the new commands, in order", `product A "a" 1.00
warehouse S
warehouse S
warehouse MAIN
receive NOPE 1 S
receive A 1 NOPE
receive A 1 "S"
receive A 2
move A 1 S NOPE
move A 1 NOPE S
move NOPE 1 MAIN S
move A 1 MAIN S
move A 3 S MAIN
order C
add 1 A 2
place 1
ship 1 NOPE
ship 2 NOPE
ship 1 MAIN
ship 1 MAIN
ship 1 S
ship 1
`, `error: warehouse S exists
error: warehouse MAIN exists
error: no product NOPE
error: no warehouse NOPE
error: bad command
error: no warehouse NOPE
error: no warehouse NOPE
error: no product NOPE
error: not enough A in S
order 1
error: no warehouse NOPE
error: no order 2
parcel 1 from MAIN: 1 A
error: order 1 has nothing in MAIN
parcel 2 from S: 1 A
error: order 1 is shipped
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Stock of a warehouse that was moved from, or placed from, is what is left in it.
func TestPlaceAcrossWarehousesAndCancel(t *testing.T) {
	got := answers(t, "product A \"a\" 1.00\nwarehouse S\nreceive A 2\nreceive A 3 S\norder C\nadd 1 A 4\nplace 1\nstock\ncancel 1\nstock\n")
	want := "order 1\nA 5 (4 reserved)\n  MAIN 2 (2 reserved)\n  S 3 (2 reserved)\nA 5\n  MAIN 2\n  S 3\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(got, "error") {
		t.Errorf("unexpected error:\n%s", got)
	}
}
