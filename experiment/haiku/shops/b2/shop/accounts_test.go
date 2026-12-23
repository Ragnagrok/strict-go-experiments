package shop

import "testing"

// TestAccounts runs scripts for the customers, payments and limits of CHANGES.md. Each want was worked
// out from the text of CHANGES.md, by hand.
func TestAccounts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"what is owed, payments, customers and limits", `product A a 1.00
receive A 10
order "Ana Paz"
add 1 A 2
place 1
balance "Ana Paz"
order Bo
balance Bo
pay "Ana Paz" 0.50
balance "Ana Paz"
pay Ana 5.00
pay Bo 1.00
customers
limit Bo 0.00
add 2 A 1
place 2
balance Bo
order Cy
add 3 A 3
limit Cy 2.00
place 3
show 3
limit Cy none
place 3
customers
limit Nobody 1.00
balance Nobody
pay Nobody 1.00
pay Bo 0.00
`, `order 1
Ana Paz owes 2.00
order 2
Bo owes nothing
Ana Paz owes 1.50
error: no customer Ana
Ana Paz owes 1.50
Bo is owed 1.00
Bo owes nothing
order 3
error: Cy would owe 3.00, over 2.00
order 3 Cy: draft
  3 x A a 1.00 = 3.00
total 3.00
Ana Paz owes 1.50
Bo owes nothing
Cy owes 3.00
error: no customer Nobody
error: no customer Nobody
error: no customer Nobody
error: bad command
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
