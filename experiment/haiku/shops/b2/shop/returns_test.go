package shop

import "testing"

// TestReturns runs scripts for the returns and the tax of each line, of CHANGES.md. Each want was worked
// out from the text of CHANGES.md and SPEC.md, by hand.
func TestReturns(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a return gives back its share, rounded half up, and all of the line when all of it has come back", `product A a 0.05
receive A 5
order x
add 1 A 2
code H 0.05 A
use 1 H
place 1
ship 1
return 1 A 1
return 1 A 1
return 1 A 1
show 1
stock
`, `order 1
parcel 1 from MAIN: 2 A
refund 0.03
refund 0.02
error: not enough A was sent
order 1 x: shipped
  2 x A a 0.05 = 0.10
code H -0.05
net 0.05
total 0.05
parcel 1 from MAIN: 2 A
returned 2 A 0.05
A 5
`},
		{"a sending order takes back what was sent, and cannot be cancelled while it has returns", `product A a 1.00
receive A 2
warehouse S
receive A 2 S
order x
add 1 A 4
place 1
ship 1 S
return 1 A 1 S
return 1 A 1
return 1 A 1 NOPE
cancel 1
show 1
stock
balance x
`, `order 1
parcel 1 from S: 2 A
refund 1.00
refund 1.00
error: no warehouse NOPE
error: order 1 has returns
order 1 x: sending
  4 x A a 1.00 = 4.00
total 4.00
parcel 1 from S: 2 A
returned 2 A 2.00
A 4 (2 reserved)
  MAIN 3 (2 reserved)
  S 1
x owes 2.00
`},
		{"the tax is counted on each line", `product A a 0.05 10%
product B b 0.05 10%
receive A 1
receive B 1
order x
add 1 A 1
add 1 B 1
show 1
`, `order 1
order 1 x: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
net 0.10
tax 10% 0.02
total 0.12
`},
		{"a refund has the tax in it", `product A a 0.99 10%
receive A 3
order x
add 1 A 2
place 1
ship 1
return 1 A 1
return 1 A 1
show 1
balance x
`, `order 1
parcel 1 from MAIN: 2 A
refund 1.09
refund 1.09
order 1 x: shipped
  2 x A a 0.99 = 1.98
net 1.98
tax 10% 0.20
total 2.18
parcel 1 from MAIN: 2 A
returned 2 A 2.18
x owes nothing
`},
		{"what is wrong with returns", `product A a 1.00
receive A 2
order x
add 1 A 2
return 1 A 1
place 1
return 1 A 1
return 9 A 1
return 1 B 1
return 1 A 1 S
ship 1
return 1 A 0
return 1 B 1
return 1 A 3
return 1 A 1
return 1 A 1
return 1 A 1
cancel 1
`, `order 1
error: order 1 is draft
error: order 1 is placed
error: no order 9
error: order 1 is placed
error: no warehouse S
parcel 1 from MAIN: 2 A
error: bad command
error: order 1 has no B
error: not enough A was sent
refund 1.00
refund 1.00
error: not enough A was sent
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
