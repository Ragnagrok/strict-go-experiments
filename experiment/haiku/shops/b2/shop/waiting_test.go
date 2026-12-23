package shop

import "testing"

// TestWaiting runs scripts for the orders that wait of CHANGES.md. Each want was worked out from the text of
// CHANGES.md and SPEC.md, by hand.
func TestWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"an order waits, and is placed by a cancel, in the order it began to wait", `product A a 1.00
product B b 2.00
receive A 3
receive B 1
order "Ana Paz"
add 1 A 2
order Bo
add 2 A 2
add 2 B 1
place 1
place 2
show 2
orders
balance Bo
stock
ship 2
ship 2 MAIN
place 2
add 2 A 1
use 2 none
return 2 A 1 MAIN
cancel 1
show 2
stock
orders
orders waiting
`, `order 1
order 2
order 2 waits for A
order 2 Bo: waiting
  2 x A a 1.00 = 2.00
  1 x B b 2.00 = 2.00
total 4.00
1 Ana Paz placed 2.00
2 Bo waiting 4.00
Bo owes 4.00
A 3 (2 reserved)
B 1
error: order 2 is waiting
error: order 2 is waiting
error: order 2 is waiting
error: order 2 is waiting
error: order 2 is waiting
error: order 2 is waiting
order 2 placed
order 2 Bo: placed
  2 x A a 1.00 = 2.00
  1 x B b 2.00 = 2.00
total 4.00
A 3 (2 reserved)
B 1 (1 reserved)
1 Ana Paz cancelled 2.00
2 Bo placed 4.00
`},
		{"a receive places the waiting orders in turn, the first one that has enough", `product A a 1.00
order x
add 1 A 3
place 1
order y
add 2 A 1
place 2
order z
add 3 A 1
place 3
receive A 2
orders
receive A 1
orders waiting
receive A 2
orders
ship 2
return 2 A 1 MAIN
orders
`, `order 1
order 1 waits for A
order 2
order 2 waits for A
order 3
order 3 waits for A
order 2 placed
order 3 placed
1 x waiting 3.00
2 y placed 1.00
3 z placed 1.00
1 x waiting 3.00
order 1 placed
1 x placed 3.00
2 y placed 1.00
3 z placed 1.00
parcel 1 from MAIN: 1 A
refund 1.00
1 x placed 3.00
2 y shipped 1.00
3 z placed 1.00
`},
		{"the limit is the only thing written, and what waits counts as owed", `product A a 1.00
receive A 1
order "Ann"
add 1 A 2
limit Ann 1.00
place 1
limit Ann 2.00
place 1
order Ann
add 2 A 1
place 2
balance Ann
receive A 1
balance Ann
place 2
limit Ann none
place 2
customers
`, `order 1
error: Ann would owe 2.00, over 1.00
order 1 waits for A
order 2
error: Ann would owe 3.00, over 2.00
Ann owes 2.00
order 1 placed
Ann owes 2.00
error: Ann would owe 3.00, over 2.00
order 2 waits for A
Ann owes 3.00
`},
		{"a waiting order can be cancelled, and then nothing is placed for it", `product A a 1.00
order x
add 1 A 1
place 1
cancel 1
orders
receive A 1
stock
orders waiting
`, `order 1
order 1 waits for A
1 x cancelled 1.00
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
