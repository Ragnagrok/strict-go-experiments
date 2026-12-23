package shop

import "testing"

// Each script is a whole run of the program for the returns of CHANGES.md.
func TestReturns(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a refund is the cost pro rata, rounded, and the total of the returns is all of it", `product A "a" 0.05 10%
receive A 2
order Ana
add 1 A 2
place 1
ship 1
return 1 A 1
return 1 A 1
return 1 A 1
show 1
`, `order 1
parcel 1 from MAIN: 2 A
refund 0.06
refund 0.05
error: not enough A was sent
order 1 Ana: shipped
  2 x A a 0.05 = 0.10
net 0.10
tax 10% 0.01
total 0.11
parcel 1 from MAIN: 2 A
returned 2 A 0.11
`},
		{"returns go to a warehouse, and the errors come in order", `product A "a" 1.00
warehouse S
receive A 3
order Ana
add 1 A 2
return 1 A 1
place 1
return 1 A 1
ship 1
return 1 A 1 S
return 1 A 1
return 2 A 1
return 1 B 1
return 1 A 1 NOPE
return 1 A 1
return 1 a 1
return 1 A 0
show 1
stock
`, `order 1
error: order 1 is draft
error: order 1 is placed
parcel 1 from MAIN: 2 A
refund 1.00
refund 1.00
error: no order 2
error: order 1 has no B
error: no warehouse NOPE
error: not enough A was sent
error: bad command
error: bad command
order 1 Ana: shipped
  2 x A a 1.00 = 2.00
total 2.00
parcel 1 from MAIN: 2 A
returned 2 A 2.00
A 3
  MAIN 2
  S 1
`},
		{"an order with returns cannot be cancelled, and a sending order can be returned from", `product A "a" 1.00
warehouse S
receive A 2
receive A 2 S
order C
add 1 A 4
place 1
ship 1 MAIN
return 1 A 1
cancel 1
ship 1
return 1 A 2
cancel 1
show 1
`, `order 1
parcel 1 from MAIN: 2 A
refund 1.00
error: order 1 has returns
parcel 2 from S: 2 A
refund 2.00
error: order 1 is shipped
order 1 C: shipped
  4 x A a 1.00 = 4.00
total 4.00
parcel 1 from MAIN: 2 A
parcel 2 from S: 2 A
returned 3 A 3.00
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// What is given back for a return is taken off what the customer owes.
func TestReturnsAreTakenOffWhatIsOwed(t *testing.T) {
	want := "order 1\nparcel 1 from MAIN: 2 A\nrefund 1.00\nAna owes 1.00\nAna owes nothing\nrefund 1.00\nAna is owed 1.00\n"
	got := answers(t, "product A \"a\" 1.00\nreceive A 2\norder Ana\nadd 1 A 2\nplace 1\nship 1\nreturn 1 A 1\nbalance Ana\npay Ana 1.00\nbalance Ana\nreturn 1 A 1\nbalance Ana\n")
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
