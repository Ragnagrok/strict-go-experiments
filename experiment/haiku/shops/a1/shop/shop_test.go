package shop

import (
	"strings"
	"testing"
)

func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSaysNothing(t *testing.T) {
	var out strings.Builder
	if err := Run(strings.NewReader(""), &out); err != nil || out.String() != "" {
		t.Errorf("says %q, %v", out.String(), err)
	}
}

// Each script is a whole run of the program, and what it must write, from the examples and rules of SPEC.md.
func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a day in the shop", `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
product T-SHIRT2 Shirt 12.00
receive APPLE 10
receive PEN 1
stock
order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
add 1 APPLE 1
show 1
place 1
stock
order Bo
add 2 APPLE 9
place 2
orders
ship 1
stock
show 1
ship 1
cancel 1
place 1
orders shipped
`, `APPLE 10
PEN 1
T-SHIRT2 0
order 1
order 1 Ana Paz: draft
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
APPLE 10 (3 reserved)
PEN 1 (1 reserved)
T-SHIRT2 0
order 2
order 2 waits for APPLE
1 Ana Paz placed 6.50
2 Bo waiting 13.50
parcel 1 from MAIN: 3 APPLE, 1 PEN
APPLE 7
PEN 0
T-SHIRT2 0
order 1 Ana Paz: shipped
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
parcel 1 from MAIN: 3 APPLE, 1 PEN
error: order 1 is shipped
error: order 1 is shipped
error: order 1 is shipped
1 Ana Paz shipped 6.50
`},
		{"errors in the order they are given", `receive NOPE 1
add 9 APPLE 1
product APPLE Apple 1.00
order C
add 1 NOPE 1
remove 1 PEN
remove 1 APPLE
place 1
ship 1
cancel 1
add 1 APPLE 1
place 1
ship 1
cancel 1
show 1
receive APPLE 2
place 2
`, `error: no product NOPE
error: no order 9
order 1
error: no product NOPE
error: order 1 has no PEN
error: order 1 has no APPLE
error: order 1 is empty
error: order 1 is draft
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
order 1 C: cancelled
total 0.00
error: no order 2
`},
		{"the first line that is not free stops the order, and changes nothing", `product A "a" 1.00
product B "b" 1.00
receive A 1
receive B 5
order C
add 1 B 1
add 1 A 2
add 1 B 1
place 1
stock
`, `order 1
order 1 waits for A
A 1
B 5
`},
		{"cancelling a placed order gives its reservations back", `product A "a" 1.00
receive A 3
order C
add 1 A 3
place 1
stock
cancel 1
stock
place 1
`, `order 1
A 3 (3 reserved)
A 3
error: order 1 is cancelled
`},
		{"a placed order keeps its prices, a draft has the prices of now", `product A "Old" 1.00
receive A 5
order C
add 1 A 2
place 1
product A "New" 5.00
order D
add 2 A 1
show 1
show 2
order E
add 3 A 1
cancel 3
product A "Newer" 7.00
show 3
orders
`, `order 1
order 2
order 1 C: placed
  2 x A Old 1.00 = 2.00
total 2.00
order 2 D: draft
  1 x A New 5.00 = 5.00
total 5.00
order 3
order 3 E: cancelled
  1 x A New 5.00 = 5.00
total 5.00
1 C placed 2.00
2 D draft 7.00
3 E cancelled 5.00
`},
		{"big amounts and cents", `product BIG "Big" 1234567.00
product CENT "Cent" 0.05
order Z
add 1 BIG 999999
add 1 CENT 3
show 1
`, `order 1
order 1 Z: draft
  999999 x BIG Big 1234567.00 = 1234565765433.00
  3 x CENT Cent 0.05 = 0.15
total 1234565765433.15
`},
		{"lines that are not commands", `Stock
stock now
product X "Bad"name 1.00
product apple Pen 1.00
product APPLE Pen 0.00
product APPLE Pen 1.5
product APPLE Pen 01.00
product APPLE Pen 1.000
product APPLE Red apple 1.00
product APPLE "" 1.00
receive APPLE 0
receive APPLE 1000000
add 1 APPLE 1.5
orders Shipped
orders placed extra
order Ana Paz
order
place "1"
show 0
stocks
"stock"
`, strings.Repeat("error: bad command\n", 12) + "error: no order 1\n" + strings.Repeat("error: bad command\n", 8)},
		{"nothing at all", "\n   \n# a comment\n  # indented\n  stock  \n", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
