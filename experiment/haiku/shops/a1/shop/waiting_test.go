package shop

import "testing"

// Each script is a whole run of the program for the orders that wait, and the limits of CHANGES.md.
func TestWaitingOrders(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a receive places the order that waited, after what it writes", `product A "a" 1.00
receive A 1
order C
add 1 A 2
place 1
order D
add 2 A 1
place 2
receive A 2
orders
show 1
stock
`, `order 1
order 1 waits for A
order 2
order 1 placed
1 C placed 2.00
2 D placed 1.00
order 1 C: placed
  2 x A a 1.00 = 2.00
total 2.00
A 3 (3 reserved)
`},
		{"the orders wait in the order they began to wait, and a waiting order can be cancelled", `product A "a" 1.00
order C
add 1 A 3
place 1
order D
add 2 A 1
place 2
order E
add 3 A 1
place 3
orders waiting
place 1
ship 1
cancel 2
receive A 2
orders
receive A 1
orders waiting
cancel 1
orders
stock
`, `order 1
order 1 waits for A
order 2
order 2 waits for A
order 3
order 3 waits for A
1 C waiting 3.00
2 D waiting 1.00
3 E waiting 1.00
error: order 1 is waiting
error: order 1 is waiting
order 3 placed
1 C waiting 3.00
2 D cancelled 1.00
3 E placed 1.00
1 C waiting 3.00
1 C cancelled 3.00
2 D cancelled 1.00
3 E placed 1.00
A 3 (1 reserved)
`},
		{"the limit is looked at first, and what a waiting order owes counts", `product A "a" 1.00
order Ana
add 1 A 2
place 1
balance Ana
order Ana
add 2 A 1
limit Ana 2.50
place 2
balance Ana
limit Ana none
place 2
balance Ana
receive A 3
balance Ana
`, `order 1
order 1 waits for A
Ana owes 2.00
order 2
error: Ana would owe 3.00, over 2.50
Ana owes 2.00
order 2 waits for A
Ana owes 3.00
order 1 placed
order 2 placed
Ana owes 3.00
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
