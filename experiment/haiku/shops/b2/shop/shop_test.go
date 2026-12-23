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
	if got := answers(t, ""); got != "" {
		t.Errorf("says %q", got)
	}
}

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the shop", `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 1
order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
show 1
place 1
show 1
orders
stock
`, `order 1
order 1 Ana Paz: draft
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
1 Ana Paz placed 5.00
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
`},
		{"what is wrong", `receive APPLE 1
add 7 APPLE 1
order Bo
add 1 APPLE 1
add 1 PEN 1
add 1 APPLE 0
place 1
place 2
ship 1
cancel 1
show 9
remove 1 PEN
`, `error: no product APPLE
error: no order 7
order 1
error: no product APPLE
error: no product PEN
error: bad command
error: order 1 is empty
error: no order 2
error: order 1 is draft
error: no order 9
error: order 1 is cancelled
`},
		{"bad lines", `PRODUCT A x 1.00
product a x 1.00
product A "x 1.00
product A x"y" 1.00
product A x 0.00
product A x 1.5
product A x 01.00
product A "" 1.00
product "A" x 1.00
order ""
stock
# a comment
   
product A x 1.00
show
`, strings.Repeat("error: bad command\n", 11)},
		{"lines in the order they were added", `product A a 1.00
product B b 2.00
order x
add 1 A 1
add 1 B 1
add 1 A 2
show 1
remove 1 A
add 1 A 1
show 1
`, `order 1
order 1 x: draft
  3 x A a 1.00 = 3.00
  1 x B b 2.00 = 2.00
total 5.00
order 1 x: draft
  1 x B b 2.00 = 2.00
  1 x A a 1.00 = 1.00
total 3.00
`},
		{"money", `product X Big 1200.00
product Y Small 0.05
receive X 3
receive Y 100
order y
add 1 X 3
add 1 Y 100
show 1
`, `order 1
order 1 y: draft
  3 x X Big 1200.00 = 3600.00
  100 x Y Small 0.05 = 5.00
total 3605.00
`},
		{"orders by state", `product A x 1.00
receive A 5
order one
order two
add 1 A 1
place 1
orders placed
orders draft
orders shipped
orders Placed
orders placed x
`, `order 1
order 2
1 one placed 1.00
2 two draft 0.00
error: bad command
error: bad command
`},
		{"prices are kept from the placing", `product A Old 1.00
receive A 3
order x
add 1 A 2
product A New 2.50
show 1
place 1
product A Newer 9.00
show 1
ship 1
show 1
cancel 1
stock
`, `order 1
order 1 x: draft
  2 x A New 2.50 = 5.00
total 5.00
order 1 x: placed
  2 x A New 2.50 = 5.00
total 5.00
parcel 1 from MAIN: 2 A
order 1 x: shipped
  2 x A New 2.50 = 5.00
total 5.00
parcel 1 from MAIN: 2 A
error: order 1 is shipped
A 1
`},
		{"a cancelled draft keeps its prices", `product A P 1.00
receive A 1
order x
add 1 A 1
cancel 1
product A Q 4.00
show 1
stock
`, `order 1
order 1 x: cancelled
  1 x A P 1.00 = 1.00
total 1.00
A 1
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
