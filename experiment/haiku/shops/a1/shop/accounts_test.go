package shop

import "testing"

// Each script is a whole run of the program for the customers of CHANGES.md: what they owe, pay and limits.
func TestAccounts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"balances, payments, limits, and the customers in order of name", `product A "a" 10.00 10%
receive A 10
order Ana
order Bo
add 1 A 2
add 2 A 1
place 1
balance Ana
balance Bo
pay Ana 5.00
balance Ana
pay Ana 30.00
balance Ana
pay Cy 1.00
balance Cy
customers
limit Bo 5.00
add 2 A 1
place 2
limit Bo none
place 2
balance Bo
customers
limit Ana 0.00
order Ana
add 3 A 1
place 3
order Ana
add 4 A 1
place 4
customers
`, `order 1
order 2
Ana owes 22.00
Bo owes nothing
Ana owes 17.00
Ana is owed 13.00
error: no customer Cy
error: no customer Cy
Ana is owed 13.00
Bo owes nothing
error: Bo would owe 22.00, over 5.00
Bo owes 22.00
Ana is owed 13.00
Bo owes 22.00
order 3
order 4
error: Ana would owe 9.00, over 0.00
Ana is owed 2.00
Bo owes 22.00
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
