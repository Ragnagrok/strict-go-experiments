package shop

import (
	"strings"
	"testing"
)

// Each script is a whole run of the program for the taxes, bulk prices and codes of CHANGES.md.
func TestTaxesBulkAndCodes(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example of CHANGES.md", `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 12 1.25
receive APPLE 12
receive PEN 1
code SPRING 10%
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
place 1
show 1
orders
`, `order 1
order 1 Ana Paz: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
1 Ana Paz placed 17.03
`},
		{"an amount takes from the lines in order, and never more than they cost", `product A "a" 1.00
product B "b" 2.00 5%
receive A 10
receive B 10
code BIG 5.00 A B
order C
add 1 B 1
add 1 A 2
use 1 BIG
show 1
`, `order 1
order 1 C: draft
  1 x B b 2.00 = 2.00
  2 x A a 1.00 = 2.00
code BIG -4.00
net 0.00
tax 5% 0.00
total 0.00
`},
		{"a percent takes half a cent up", `product X x 0.05
code H 50%
order C
add 1 X 1
use 1 H
show 1
`, `order 1
order 1 C: draft
  1 x X x 0.05 = 0.05
code H -0.03
net 0.02
total 0.02
`},
		{"a code given again is the new one, and use none takes it off", `product A "a" 10.00
receive A 5
order C
add 1 A 1
code D 10%
use 1 D
show 1
code D 50%
show 1
use 1 none
show 1
`, `order 1
order 1 C: draft
  1 x A a 10.00 = 10.00
code D -1.00
net 9.00
total 9.00
order 1 C: draft
  1 x A a 10.00 = 10.00
code D -5.00
net 5.00
total 5.00
order 1 C: draft
  1 x A a 10.00 = 10.00
total 10.00
`},
		{"the largest bulk the line reaches, a bulk again replaces, and a product change keeps bulks", `product A "a" 1.00
bulk A 3 0.90
bulk A 6 0.80
bulk A 3 0.85
receive A 6
order C
add 1 A 2
show 1
add 1 A 1
show 1
add 1 A 3
product A b 2.00
show 1
place 1
bulk A 6 0.10
product A c 9.00
show 1
orders
`, `order 1
order 1 C: draft
  2 x A a 1.00 = 2.00
total 2.00
order 1 C: draft
  3 x A a 0.85 = 2.55
total 2.55
order 1 C: draft
  6 x A b 0.80 = 4.80
total 4.80
order 1 C: placed
  6 x A b 0.80 = 4.80
total 4.80
1 C placed 4.80
`},
		{"tax is per rate, from the lowest, and a product without a tax is 0%", `product A "a" 1.00 10%
product B "b" 1.00
receive A 1
receive B 1
order C
add 1 A 1
add 1 B 1
show 1
product A "a" 1.00
show 1
`, `order 1
order 1 C: draft
  1 x A a 1.00 = 1.00
  1 x B b 1.00 = 1.00
net 2.00
tax 10% 0.10
total 2.10
order 1 C: draft
  1 x A a 1.00 = 1.00
  1 x B b 1.00 = 1.00
total 2.00
`},
		{"a placed order keeps its tax and its code", `product A "a" 10.00 10%
receive A 2
code D 10%
order C
add 1 A 1
use 1 D
place 1
product A "a" 10.00 20%
code D 50%
show 1
use 1 none
`, `order 1
order 1 C: placed
  1 x A a 10.00 = 10.00
code D -1.00
net 9.00
tax 10% 0.90
total 9.90
error: order 1 is placed
`},
		{"the errors of the new commands, in order", `bulk NOPE 2 1.00
code SPRING 10% NOPE APPLE
code SPRING 10% NOPE
use 9 SPRING
order C
use 1 SPRING
use 1 none
`, `error: no product NOPE
error: no product NOPE
error: no product NOPE
error: no order 9
order 1
error: no code SPRING
`},
		{"lines of the new commands that are not commands", `product X Tee 1.00 101%
bulk APPLE 0 1.00
code SPRING 0% APPLE
use 1 spring
`, strings.Repeat("error: bad command\n", 4)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
