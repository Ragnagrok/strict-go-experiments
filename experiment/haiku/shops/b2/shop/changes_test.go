package shop

import "testing"

// TestChanges runs scripts for the taxes, bulk prices and codes of CHANGES.md.
func TestChanges(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example of the taxes and a code", `product APPLE "Red apple" 1.25 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 12
receive PEN 1
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
code SPRING 10%
use 1 SPRING
show 1
place 1
show 1
orders
stock
`, `order 1
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
order 1 Ana Paz: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
1 Ana Paz placed 17.03
APPLE 12 (12 reserved)
PEN 1 (1 reserved)
`},
		{"half cents are rounded up", `product A a 0.05 10%
product B b 0.15 0%
receive A 5
receive B 5
order x
add 1 A 1
add 1 B 1
code H 10% A
use 1 H
show 1
order y
add 2 A 1
show 2
`, `order 1
order 1 x: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.15 = 0.15
code H -0.01
net 0.19
tax 10% 0.00
total 0.19
order 2
order 2 y: draft
  1 x A a 0.05 = 0.05
net 0.05
tax 10% 0.01
total 0.06
`},
		{"an amount takes from the lines in order, never more than they cost", `product A a 0.50
product B b 2.00
product C c 1.00
order x
add 1 A 1
add 1 B 1
add 1 C 1
code M 1.20
use 1 M
show 1
order y
add 2 C 1
add 2 B 1
use 2 M
show 2
code N 5.00 B
order z
add 3 B 1
use 3 N
show 3
`, `order 1
order 1 x: draft
  1 x A a 0.50 = 0.50
  1 x B b 2.00 = 2.00
  1 x C c 1.00 = 1.00
code M -1.20
net 2.30
total 2.30
order 2
order 2 y: draft
  1 x C c 1.00 = 1.00
  1 x B b 2.00 = 2.00
code M -1.20
net 1.80
total 1.80
order 3
order 3 z: draft
  1 x B b 2.00 = 2.00
code N -2.00
net 0.00
total 0.00
`},
		{"bulk prices, and what a placed order keeps", `product A a 1.00
receive A 10
order x
add 1 A 2
code P 50%
use 1 P
bulk A 2 0.50
show 1
code P 10%
product A b 2.00 21%
show 1
place 1
code P 90%
bulk A 2 0.10
product A c 3.00
show 1
orders
`, `order 1
order 1 x: draft
  2 x A a 0.50 = 1.00
code P -0.50
net 0.50
total 0.50
order 1 x: draft
  2 x A b 0.50 = 1.00
code P -0.10
net 0.90
tax 21% 0.19
total 1.09
order 1 x: placed
  2 x A b 0.50 = 1.00
code P -0.10
net 0.90
tax 21% 0.19
total 1.09
1 x placed 1.09
`},
		{"the largest bulk reached counts, and a price for the same qty replaces", `product A a 1.00
order x
add 1 A 4
show 1
bulk A 5 0.95
bulk A 10 0.90
add 1 A 1
show 1
add 1 A 5
show 1
bulk A 10 0.85
show 1
bulk A 3 0.99
show 1
`, `order 1
order 1 x: draft
  4 x A a 1.00 = 4.00
total 4.00
order 1 x: draft
  5 x A a 0.95 = 4.75
total 4.75
order 1 x: draft
  10 x A a 0.90 = 9.00
total 9.00
order 1 x: draft
  10 x A a 0.85 = 8.50
total 8.50
order 1 x: draft
  10 x A a 0.85 = 8.50
total 8.50
`},
		{"a product without a tax has none", `product A a 1.00 10%
product B b 1.00 0%
order x
add 1 A 1
add 1 B 1
show 1
product A a 1.00
show 1
`, `order 1
order 1 x: draft
  1 x A a 1.00 = 1.00
  1 x B b 1.00 = 1.00
net 2.00
tax 10% 0.10
total 2.10
order 1 x: draft
  1 x A a 1.00 = 1.00
  1 x B b 1.00 = 1.00
total 2.00
`},
		{"what is wrong with the taxes, bulk prices and codes", `product A a 1.00 10%
order x
use 2 A
use 1 NOPE
bulk NOPE 2 1.00
bulk A 2 0.00
code X 10% NOPE
code X 0% A
code X 101% A
code X 0.00 A
product B b 1.00 101%
product B b 1.00 010%
product B b 1.00 100%
code X 10% A
add 1 A 1
use 1 X
place 1
receive A 1
place 1
use 1 NOPE
use 1 X
use 1 none
use 9 none
code X 20% A
show 1
`, `order 1
error: no order 2
error: no code NOPE
error: no product NOPE
error: bad command
error: no product NOPE
error: bad command
error: bad command
error: bad command
error: bad command
error: bad command
order 1 waits for A
order 1 placed
error: order 1 is placed
error: no code NOPE
error: order 1 is placed
error: order 1 is placed
error: no order 9
order 1 x: placed
  1 x A a 1.00 = 1.00
code X -0.10
net 0.90
tax 10% 0.09
total 0.99
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
