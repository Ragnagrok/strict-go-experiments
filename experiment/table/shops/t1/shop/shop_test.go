package shop

import (
	"fmt"
	"math/rand"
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

// two products, with 10 APPLE and no PEN
const products = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 10\n"

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# stock\n  # \"\n", ""},
		{"the example", products + `receive PEN 1
order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
place 1
order Bo
show 1
orders
orders placed
orders shipped
stock
`, `order 1
order 2
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
1 Ana Paz placed 5.00
2 Bo draft 0.00
1 Ana Paz placed 5.00
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
`},
		{"stock is by the code of each character", "product B x 1.00\nproduct A1 x 1.00\nproduct AB x 1.00\nproduct A- x 1.00\nproduct A x 1.00\nstock\n",
			"A 0\nA- 0\nA1 0\nAB 0\nB 0\n"},
		{"a product again keeps its stock", products + "product APPLE x 0.05\nstock\n", "APPLE 10\nPEN 0\n"},
		{"no product or order", products + "receive X 1\norder Bo\nadd 2 X 1\nadd 1 X 1\nremove 2 X\nplace 2\nship 2\ncancel 2\nshow 2\n",
			`error: no product X
order 1
error: no order 2
error: no product X
error: no order 2
error: no order 2
error: no order 2
error: no order 2
error: no order 2
`},
		{"a draft", products + "order Bo\nplace 1\nship 1\nremove 1 X\nadd 1 PEN 1\nadd 1 APPLE 11\nplace 1\nremove 1 PEN\nplace 1\nstock\n",
			`order 1
error: order 1 is empty
error: order 1 is draft
error: order 1 has no X
order 1 waits for PEN
error: order 1 is waiting
error: order 1 is waiting
APPLE 10
PEN 0
`},
		{"lines add up, and one that comes back is the last", products + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 APPLE 2\nshow 1\nremove 1 APPLE\nadd 1 APPLE 4\nshow 1\n",
			`order 1
order 1 Bo: draft
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
order 1 Bo: draft
  1 x PEN Blue pen 2.00 = 2.00
  4 x APPLE Red apple 1.50 = 6.00
total 8.00
`},
		{"placed and shipped", products + "order Bo\nadd 1 APPLE 4\nplace 1\nadd 1 X 1\nadd 1 PEN 1\nremove 1 X\nplace 1\nship 1\nstock\nship 1\ncancel 1\nplace 1\n",
			`order 1
error: no product X
error: order 1 is placed
error: order 1 is placed
error: order 1 is placed
parcel 1 from MAIN: 4 APPLE
APPLE 6
PEN 0
error: order 1 is shipped
error: order 1 is shipped
error: order 1 is shipped
`},
		{"what is reserved is not free until it is cancelled", products + "order A\norder B\nadd 1 APPLE 6\nadd 2 APPLE 5\nplace 1\nplace 2\ncancel 1\nplace 2\ncancel 1\nstock\n",
			"order 1\norder 2\norder 2 waits for APPLE\norder 2 placed\nerror: order 2 is placed\nerror: order 1 is cancelled\nAPPLE 10 (5 reserved)\nPEN 0\n"},
		{"labels are of today only in a draft", products + `order Draft
order Placed
order Cancelled
order Both
add 1 APPLE 1
add 2 APPLE 1
add 3 APPLE 1
add 4 APPLE 1
place 2
cancel 3
place 4
product APPLE Green 3.00
cancel 4
ship 2
show 1
show 2
orders
`, `order 1
order 2
order 3
order 4
parcel 1 from MAIN: 1 APPLE
order 1 Draft: draft
  1 x APPLE Green 3.00 = 3.00
total 3.00
order 2 Placed: shipped
  1 x APPLE Red apple 1.50 = 1.50
total 1.50
parcel 1 from MAIN: 1 APPLE
1 Draft draft 3.00
2 Placed shipped 1.50
3 Cancelled cancelled 1.50
4 Both cancelled 1.50
`},
		{"big numbers", "product A a 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1999998 x A a 9999999.99 = 19999979980000.02\ntotal 19999979980000.02\n"},
		{"names", "order \" \"\norder #x\n  order   \"a  b\"  \norder placed\norders\n",
			"order 1\norder 2\norder 3\norder 4\n1   draft 0.00\n2 #x draft 0.00\n3 a  b draft 0.00\n4 placed draft 0.00\n"},
		{"the example of taxes and discounts", `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 20
receive PEN 1
bulk APPLE 12 1.25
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
		{"taxes are of each line, by rate from the lowest, and a half cent goes up", `product A a 0.05 10%
product B b 0.05 5%
product C c 0.01 10%
product D d 1.00 0%
product E e 1.00 100%
product F f 0.05
order Bo
add 1 A 1
add 1 E 1
add 1 B 1
add 1 D 1
add 1 F 1
show 1
add 1 C 9
show 1
product A a 0.05
product E e 1.00
product B b 0.05
product C c 0.05 0%
show 1
`, `order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x E e 1.00 = 1.00
  1 x B b 0.05 = 0.05
  1 x D d 1.00 = 1.00
  1 x F f 0.05 = 0.05
net 2.15
tax 5% 0.00
tax 10% 0.01
tax 100% 1.00
total 3.16
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x E e 1.00 = 1.00
  1 x B b 0.05 = 0.05
  1 x D d 1.00 = 1.00
  1 x F f 0.05 = 0.05
  9 x C c 0.01 = 0.09
net 2.24
tax 5% 0.00
tax 10% 0.02
tax 100% 1.00
total 3.26
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x E e 1.00 = 1.00
  1 x B b 0.05 = 0.05
  1 x D d 1.00 = 1.00
  1 x F f 0.05 = 0.05
  9 x C c 0.05 = 0.45
total 2.60
`},
		{"bulk prices", products + `bulk X 1 1.00
bulk APPLE 10 1.00
bulk APPLE 5 1.20
bulk APPLE 5 1.30
order A
order B
order C
add 1 APPLE 4
add 2 APPLE 9
add 3 APPLE 9
add 3 APPLE 1
product APPLE Green 9.00
show 1
show 2
show 3
`, `error: no product X
order 1
order 2
order 3
order 1 A: draft
  4 x APPLE Green 9.00 = 36.00
total 36.00
order 2 B: draft
  9 x APPLE Green 1.30 = 11.70
total 11.70
order 3 C: draft
  10 x APPLE Green 1.00 = 10.00
total 10.00
`},
		{"a code with an amount goes through its lines until it is used up", products + `product INK Ink 1.00 50%
code TEN 2.50 PEN INK PEN
order Bo
use 1 TEN
show 1
add 1 APPLE 1
add 1 INK 2
add 1 PEN 1
show 1
code TEN 99.00
show 1
`, `order 1
order 1 Bo: draft
code TEN -0.00
net 0.00
total 0.00
order 1 Bo: draft
  1 x APPLE Red apple 1.50 = 1.50
  2 x INK Ink 1.00 = 2.00
  1 x PEN Blue pen 2.00 = 2.00
code TEN -2.50
net 3.00
tax 50% 0.00
total 3.00
order 1 Bo: draft
  1 x APPLE Red apple 1.50 = 1.50
  2 x INK Ink 1.00 = 2.00
  1 x PEN Blue pen 2.00 = 2.00
code TEN -5.50
net 0.00
tax 50% 0.00
total 0.00
`},
		{"a code with a percent is rounded in each of its lines", `product A a 0.05
product B b 0.05
product C c 0.05
code TENTH 10% A B
order Bo
add 1 A 1
add 1 B 1
add 1 C 1
use 1 TENTH
show 1
`, `order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.05 = 0.05
code TENTH -0.02
net 0.13
total 0.13
`},
		{"what is wrong with codes", products + `code OFF 10% APPLE X Y
order Bo
use 1 OFF
code OFF 10%
use 2 NO
use 1 OFF
code HALF 50%
use 1 HALF
add 1 APPLE 2
show 1
use 1 none
show 1
place 1
use 1 NO
use 1 OFF
use 1 none
use 2 none
`, `error: no product X
order 1
error: no code OFF
error: no order 2
order 1 Bo: draft
  2 x APPLE Red apple 1.50 = 3.00
code HALF -1.50
net 1.50
total 1.50
order 1 Bo: draft
  2 x APPLE Red apple 1.50 = 3.00
total 3.00
error: no code NO
error: order 1 is placed
error: order 1 is placed
error: no order 2
`},
		{"taxes, bulk prices and codes are of today only in a draft", `product A a 1.00 10%
receive A 9
bulk A 2 0.80
code OFF 50%
order Draft
order Placed
order Cancelled
add 1 A 2
add 2 A 2
add 3 A 2
use 1 OFF
use 2 OFF
use 3 OFF
place 2
cancel 3
product A b 1.00 20%
bulk A 2 0.50
code OFF 0.10
orders
show 1
show 2
`, `order 1
order 2
order 3
1 Draft draft 1.08
2 Placed placed 0.88
3 Cancelled cancelled 0.88
order 1 Draft: draft
  2 x A b 0.50 = 1.00
code OFF -0.10
net 0.90
tax 20% 0.18
total 1.08
order 2 Placed: placed
  2 x A a 0.80 = 1.60
code OFF -0.80
net 0.80
tax 10% 0.08
total 0.88
`},
		{"stock in several warehouses", products + `receive APPLE 2 MAIN
warehouse SOUTH
warehouse EAST
receive APPLE 4 EAST
receive PEN 3 SOUTH
move APPLE 3 MAIN SOUTH
move APPLE 9 SOUTH SOUTH
move APPLE 3 SOUTH SOUTH
move PEN 3 SOUTH EAST
stock
`, `error: not enough APPLE in SOUTH
APPLE 16
  MAIN 9
  SOUTH 3
  EAST 4
PEN 3
  EAST 3
`},
		{"what is wrong with warehouses", products + `warehouse MAIN
receive X 1 SOUTH
receive APPLE 1 SOUTH
move X 1 SOUTH EAST
move APPLE 99 SOUTH EAST
move APPLE 99 MAIN EAST
warehouse SOUTH
warehouse SOUTH
order Bo
ship 2 EAST
ship 1 EAST
ship 1 SOUTH
add 1 APPLE 8
place 1
ship 1 EAST
ship 1 SOUTH
move APPLE 3 MAIN SOUTH
move APPLE 2 MAIN SOUTH
ship 1 MAIN
ship 1 MAIN
stock
`, `error: warehouse MAIN exists
error: no product X
error: no warehouse SOUTH
error: no product X
error: no warehouse SOUTH
error: no warehouse EAST
error: warehouse SOUTH exists
order 1
error: no order 2
error: no warehouse EAST
error: order 1 is draft
error: no warehouse EAST
error: order 1 has nothing in SOUTH
error: not enough APPLE in MAIN
parcel 1 from MAIN: 8 APPLE
error: order 1 is shipped
APPLE 2
  SOUTH 2
PEN 0
`},
		{"a line is whole in one warehouse if it can, and if not in parts", products + `warehouse SOUTH
warehouse EAST
receive APPLE 12 SOUTH
receive APPLE 5 EAST
receive PEN 1
receive PEN 9 EAST
order Whole
add 1 APPLE 11
add 1 PEN 2
place 1
order Parts
add 2 PEN 8
add 2 APPLE 12
place 2
order Many
add 3 APPLE 5
place 3
stock
ship 2 EAST
orders sending
add 2 PEN 1
ship 2 EAST
ship 2
show 2
ship 1
`, `order 1
order 2
order 3
order 3 waits for APPLE
APPLE 27 (23 reserved)
  MAIN 10 (10 reserved)
  SOUTH 12 (12 reserved)
  EAST 5 (1 reserved)
PEN 10 (10 reserved)
  MAIN 1 (1 reserved)
  EAST 9 (9 reserved)
parcel 1 from EAST: 7 PEN, 1 APPLE
2 Parts sending 34.00
error: order 2 is sending
error: order 2 has nothing in EAST
parcel 2 from MAIN: 1 PEN, 10 APPLE
parcel 3 from SOUTH: 1 APPLE
order 2 Parts: shipped
  8 x PEN Blue pen 2.00 = 16.00
  12 x APPLE Red apple 1.50 = 18.00
total 34.00
parcel 1 from EAST: 7 PEN, 1 APPLE
parcel 2 from MAIN: 1 PEN, 10 APPLE
parcel 3 from SOUTH: 1 APPLE
parcel 1 from SOUTH: 11 APPLE
parcel 2 from EAST: 2 PEN
`},
		{"what has left stays when the rest is cancelled, with the prices and the code of when it was placed", `product A a 1.00 10%
product B b 1.00 10%
product C c 3.00 20%
warehouse SOUTH
receive A 4
receive A 6 SOUTH
receive B 1 SOUTH
receive C 1
bulk A 10 0.50
code OFF 3.00
order Bo
add 1 B 1
add 1 A 10
add 1 C 1
use 1 OFF
place 1
show 1
code OFF 100%
product A z 9.00
bulk A 1 7.00
ship 1 MAIN
cancel 1
show 1
stock
cancel 1
ship 1
`, `order 1
order 1 Bo: placed
  1 x B b 1.00 = 1.00
  10 x A a 0.50 = 5.00
  1 x C c 3.00 = 3.00
code OFF -3.00
net 6.00
tax 10% 0.30
tax 20% 0.60
total 6.90
parcel 1 from MAIN: 4 A, 1 C
order 1 Bo: shipped
  4 x A a 0.50 = 2.00
  1 x C c 3.00 = 3.00
code OFF -3.00
net 2.00
tax 10% 0.00
tax 20% 0.40
total 2.40
parcel 1 from MAIN: 4 A, 1 C
A 6
  SOUTH 6
B 1
  SOUTH 1
C 0
error: order 1 is shipped
error: order 1 is shipped
`},
		{"returns give back all that the line cost, whatever the parts", `product A a 1.00 10%
product B b 0.50
receive A 3
receive B 2
warehouse SOUTH
code OFF 0.29 A
order Bo
add 1 B 2
add 1 A 3
use 1 OFF
place 1
ship 1
return 1 A 1
return 1 B 1 SOUTH
return 1 A 1 SOUTH
show 1
return 1 A 1
return 1 A 1
show 1
orders
stock
order Eva
add 2 A 3
place 2
`, `order 1
parcel 1 from MAIN: 2 B, 3 A
refund 0.99
refund 0.50
refund 1.00
order 1 Bo: shipped
  2 x B b 0.50 = 1.00
  3 x A a 1.00 = 3.00
code OFF -0.29
net 3.71
tax 10% 0.27
total 3.98
parcel 1 from MAIN: 2 B, 3 A
returned 1 B 0.50
returned 2 A 1.99
refund 0.99
error: not enough A was sent
order 1 Bo: shipped
  2 x B b 0.50 = 1.00
  3 x A a 1.00 = 3.00
code OFF -0.29
net 3.71
tax 10% 0.27
total 3.98
parcel 1 from MAIN: 2 B, 3 A
returned 1 B 0.50
returned 3 A 2.98
1 Bo shipped 3.98
A 3
  MAIN 2
  SOUTH 1
B 1
  SOUTH 1
order 2
`},
		{"what is wrong with returns", products + `warehouse SOUTH
receive APPLE 5 SOUTH
receive PEN 1 SOUTH
order Bo
add 1 APPLE 12
add 1 PEN 1
return 2 X 1 EAST
return 1 X 1 EAST
return 1 X 1
place 1
return 1 APPLE 1
ship 1 MAIN
return 1 X 1
return 1 PEN 1
return 1 APPLE 11
return 1 APPLE 10
return 1 APPLE 1
cancel 1
ship 1
cancel 1
return 1 APPLE 2 SOUTH
balance Bo
order Eva
add 2 APPLE 11
add 2 PEN 1
cancel 2
return 2 APPLE 1
`, `order 1
error: no order 2
error: no warehouse EAST
error: order 1 is draft
error: order 1 is placed
parcel 1 from MAIN: 10 APPLE
error: order 1 has no X
error: not enough PEN was sent
error: not enough APPLE was sent
refund 15.00
error: not enough APPLE was sent
error: order 1 has returns
parcel 2 from SOUTH: 2 APPLE, 1 PEN
error: order 1 is shipped
refund 3.00
Bo owes 2.00
order 2
error: order 2 is cancelled
`},
		{"returns after the rest was cancelled are of what the lines cost then", products + `warehouse SOUTH
receive APPLE 5 SOUTH
receive PEN 1 SOUTH
code OFF 3.00
order Bo
add 1 APPLE 12
add 1 PEN 1
use 1 OFF
place 1
ship 1 MAIN
cancel 1
return 1 PEN 1
return 1 APPLE 5
balance Bo
`, `order 1
parcel 1 from MAIN: 10 APPLE
error: order 1 has no PEN
refund 6.00
Bo owes 6.00
`},
		{"a big refund", "product A a 9999999.99 100%\nreceive A 999999\norder Bo\nadd 1 A 999999\nplace 1\nship 1\nreturn 1 A 999998\nreturn 1 A 1\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nrefund 19999999.98\nBo owes nothing\n"},
		{"what customers owe", products + `pay "Ana Paz" 1.00
balance Ana
limit Ana none
order "Ana Paz"
order Bo
order "Ana Paz"
order ana
order "Bo"
customers
add 1 APPLE 2
add 2 PEN 1
add 3 APPLE 1
add 5 APPLE 1
balance "Ana Paz"
cancel 2
place 1
place 3
place 5
customers
ship 1
return 1 APPLE 1
cancel 3
balance "Ana Paz"
pay "Ana Paz" 3.50
pay Bo 1.50
customers
`, `error: no customer Ana Paz
error: no customer Ana
error: no customer Ana
order 1
order 2
order 3
order 4
order 5
Ana Paz owes nothing
Bo owes nothing
ana owes nothing
Ana Paz owes nothing
Ana Paz owes 4.50
Bo owes 1.50
ana owes nothing
parcel 1 from MAIN: 2 APPLE
refund 1.50
Ana Paz owes 1.50
Ana Paz is owed 2.00
Bo owes nothing
ana owes nothing
`},
		{"limits", products + `order "Ana Paz"
order "Ana Paz"
order "Ana Paz"
add 1 APPLE 2
add 2 APPLE 2
add 3 APPLE 11
limit "Ana Paz" 5.99
place 1
place 2
place 3
limit "Ana Paz" 6.00
place 2
limit "Ana Paz" 0.00
cancel 2
place 2
order "Ana Paz"
add 4 APPLE 1
place 4
pay "Ana Paz" 4.50
place 4
order "Ana Paz"
add 5 APPLE 1
place 5
limit "Ana Paz" none
place 5
balance "Ana Paz"
`, `order 1
order 2
order 3
error: Ana Paz would owe 6.00, over 5.99
error: Ana Paz would owe 19.50, over 5.99
error: order 2 is cancelled
order 4
error: Ana Paz would owe 4.50, over 0.00
order 5
error: Ana Paz would owe 1.50, over 0.00
Ana Paz owes 1.50
`},
		{"a long line", "order " + strings.Repeat("x", 100_000) + "\n", "order 1\n"},
		{"no end of line", "stock\norder Bo", "order 1\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestBadCommands(t *testing.T) {
	for _, line := range []string{
		"shelve", "Stock", "stock 1", `"stock"`, `stock "`, "product", "product A x", "product A x 1.00 y",
		"product a x 1.00", "product 1A x 1.00", "product -A x 1.00", "product A_B x 1.00", `product "A" x 1.00`,
		"product A x 0.00", "product A x 1", "product A x 1.0", "product A x 1.000", "product A x .50", "product A x 01.00",
		"product A x 00.50", "product A x 12345678.00", "product A x -1.00", "product A x 1,00", `product A x "1.00"`,
		`product A "" 1.00`, `product A "x 1.00`, `product A x" 1.00`, `product A x"y 1.00`, `product A "x"y 1.00`,
		`product A "x""y" 1.00`, `product A "x"1.00`, `product A"x" 1.00`,
		"product A x 1.00 01%", "product A x 1.00 00%", "product A x 1.00 101%", "product A x 1.00 5", "product A x 1.00 1.5%",
		"product A x 1.00 -1%", "product A x 1.00 5% 5%", "product A x 5%", `product A x 1.00 "5%"`,
		"bulk A 1", "bulk A 0 1.00", "bulk A 1 0.00", "bulk A 1 1.00 2", "bulk a 1 1.00",
		"code A", "code none 10%", "code a 10%", "code A 0%", "code A 101%", "code A 05%", "code A 0.00", "code A 5", "code A 10% b",
		`code A 10% "B"`, "code A B 10%", "use 1", "use 1 off", "use 0 A", "use 1 A B", `use 1 "none"`, "use 1 None",
		"receive APPLE", "receive APPLE 0", "receive APPLE 01", "receive APPLE 1000000", "receive APPLE +1", "receive APPLE 0.0", "receive APPLE 0.000", "receive APPLE 1.", "receive APPLE .5", "receive APPLE 00.5", "receive APPLE 01.5",
		"receive APPLE 1.0000", "receive APPLE 1000000.5", "receive APPLE 1,5", "receive APPLE 1.5kg", "receive APPLE 1.5 kg", `receive APPLE "1.5"`,
		"product A x 1.00 kg 5%", "product A x 1.00 kg kg", "product A x 1.00 KG", `product A x 1.00 "kg"`, "product A x kg", "place 1.0",
		"receive X 0", "order", "order Ana Paz", `order "Ana" Paz`, "add 0 APPLE 1", "add 1 APPLE", "add 01 APPLE 1",
		`add "1" APPLE 1`, "remove 1", "remove 1 APPLE 1", "place", "place x", "ship", "cancel 1 1", "show", "show 1234567",
		"warehouse", "warehouse south", "warehouse A B", `warehouse "A"`, "receive X 1 south", "receive X 1 MAIN MAIN",
		"move X 1 MAIN", "move X 0 MAIN MAIN", "move X 1 MAIN main", "move X 1 MAIN MAIN 1", "ship 1 main", "ship 1 MAIN MAIN",
		"return 1 A", "return 1 A 0", "return 1 A 1 main", "return 1 A 1 MAIN 1", "return A 1", "pay Bo", "pay Bo 0.00", "pay Bo 1",
		"pay Ana Paz 1.00", "pay Bo none", "balance", "balance Ana Paz", "customers 1", "customers Bo", "limit Bo", "limit Bo 1",
		"limit Bo 01.00", `limit Bo "none"`, "limit Bo None", "limit Bo 1.00 2",
		"orders open", "orders Placed", `orders "placed"`, "orders placed draft",
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%s: got %q", line, got)
		}
	}
}

// randomQty is up to this many, with decimals nearly always if it is of C or D, which are sold by the kilo, and seldom
// if it is not.
func randomQty(sku string, most int) Qty {
	q := Qty(1+rand.Intn(most)) * one
	if sku >= "C" != (rand.Intn(9) == 0) {
		q -= Qty(rand.Intn(int(one)))
	}
	return q
}

func randomCommand() string {
	sku := []string{"A", "B", "C", "D"}[rand.Intn(4)]
	n, qty, unit := 1+rand.Intn(6), randomQty(sku, 9), ""
	if sku >= "C" != (rand.Intn(9) == 0) {
		unit = " kg"
	}
	w := []Warehouse{home, home, "SOUTH", "EAST"}
	from, to := w[rand.Intn(4)], w[rand.Intn(4)]
	customer := []string{"Ana", "Bo"}[rand.Intn(2)]
	switch rand.Intn(23) {
	case 18, 19:
		return fmt.Sprintf("return %d %s %s", n, sku, randomQty(sku, 3))
	case 20:
		return fmt.Sprintf("return %d %s %s %s", n, sku, randomQty(sku, 3), to)
	case 21:
		return fmt.Sprintf("pay %s %d.%02d", customer, rand.Intn(9), 1+rand.Intn(99))
	case 22:
		return fmt.Sprintf("limit %s %s", customer, []string{"none", "0.00", "20.00"}[rand.Intn(3)])
	case 0:
		return fmt.Sprintf("product %s N%s %d.%02d %d%%%s", sku, qty, rand.Intn(3), rand.Intn(100), rand.Intn(4)*7, unit)
	case 10:
		return fmt.Sprintf("bulk %s %s %d.%02d", sku, qty, rand.Intn(3), rand.Intn(100))
	case 11:
		return fmt.Sprintf("code %s %d%%", sku, 1+rand.Intn(100))
	case 12:
		return fmt.Sprintf("code %s %d.%02d %s A", sku, rand.Intn(9), rand.Intn(100), sku)
	case 13:
		return fmt.Sprintf("use %d %s", n, []string{"A", "B", "C", "none"}[rand.Intn(4)])
	case 14:
		return fmt.Sprintf("warehouse %s", to)
	case 15:
		return fmt.Sprintf("move %s %s %s %s", sku, qty, from, to)
	case 16, 17:
		return fmt.Sprintf("ship %d %s", n, from)
	case 1:
		return fmt.Sprintf("receive %s %s", sku, qty)
	case 2:
		return fmt.Sprintf("receive %s %s %s", sku, qty, to)
	case 3:
		return "order " + customer
	case 4, 5:
		return fmt.Sprintf("add %d %s %s", n, sku, qty)
	case 6:
		return fmt.Sprintf("remove %d %s", n, sku)
	case 7:
		return fmt.Sprintf("place %d", n)
	case 8:
		return fmt.Sprintf("ship %d", n)
	default:
		return fmt.Sprintf("cancel %d", n)
	}
}

// everything is all that the shop can say of itself.
func everything(s *Shop) string {
	all := s.stock() + s.list("") + s.balances()
	for _, o := range s.orders {
		all += s.show(o)
	}
	return all
}

// body is what show says of the order at i between its first line, which has the state, and its parcels.
func body(s *Shop, i int) string {
	_, rest, _ := strings.Cut(s.show(s.orders[i]), "\n")
	rest, _, _ = strings.Cut(rest, "parcel ")
	return rest
}

// sent is how many of a product are in the parcels of an order.
func sent(o *order, sku SKU) Qty {
	var sum Qty
	for _, p := range o.parcels {
		for _, it := range p.items {
			if it.sku == sku {
				sum += it.qty
			}
		}
	}
	return sum
}

// received is how many of each product have ever arrived: what there is, and what has left and not come back.
func received(s *Shop) map[SKU]Qty {
	all := map[SKU]Qty{}
	for sku, p := range s.products {
		all[sku] = p.count.total()
		for _, o := range s.orders {
			all[sku] += sent(o, sku)
			if l, ok := o.line(sku); ok {
				all[sku] -= l.returned
			}
		}
	}
	return all
}

// After any command, what is reserved in each warehouse is what the orders have there, and there is that much; one that
// fails changes nothing, only `receive` makes there be more, and an order that is no longer a draft keeps all that show
// says of it but its state and its parcels, unless it is cancelled when a part has left. What an order has is what has
// left and what it has reserved, and its state says which. No discount is more than its line costs, nor is more given back
// than was sent and paid. The orders that wait are those that the shop looks at, and there is not enough for any of them.
// What is sold by the unit is always whole. To place an order never leaves its customer over their limit.
func TestRandomCommands(t *testing.T) {
	for range 300 {
		s, script := New(), ""
		for range 100 {
			command := randomCommand()
			script += command + "\n"
			before := everything(s)
			closed := map[int]string{}
			for i, o := range s.orders {
				if o.state != Draft && !(o.state == Sending && command == fmt.Sprintf("cancel %d", i+1)) {
					closed[i] = body(s, i)
				}
			}
			arrived := received(s)

			if _, err := s.Do(command); err != nil && everything(s) != before {
				t.Fatalf("%v, but it changed:\n%s", err, script)
			}

			if !strings.HasPrefix(command, "receive") {
				for sku, n := range received(s) {
					if n != arrived[sku] {
						t.Fatalf("there were %s %s and are %s:\n%s", arrived[sku], sku, n, script)
					}
				}
			}
			for i, was := range closed {
				if now := body(s, i); now != was {
					t.Fatalf("order %d was\n%s\nand is\n%s:\n%s", i+1, was, now, script)
				}
			}
			for i, o := range s.orders {
				for _, l := range s.lines(o) {
					if l.discount < 0 || l.net() < 0 {
						t.Fatalf("order %d has %s off %s:\n%s", i+1, l.discount, l.cost(), script)
					}
				}
			}
			for i, o := range s.orders {
				for _, l := range o.lines {
					if l.returned > sent(o, l.sku) || l.refunded < 0 || l.refunded > l.charged() || l.returned == l.qty && l.refunded != l.charged() {
						t.Fatalf("order %d gave back %s for %s %s, of %s that cost %s:\n%s", i+1, l.refunded, l.returned, l.sku, l.qty, l.charged(), script)
					}
				}
			}
			if strings.HasPrefix(command, "place") && everything(s) != before {
				for customer, a := range s.accounts {
					if strings.Contains(before, a.balance(customer)) {
						continue // it was not theirs
					}
					if a.limit != nil && a.owes() > *a.limit {
						t.Fatalf("%s owes %s, over %s:\n%s", customer, a.owes(), *a.limit, script)
					}
				}
			}
			queued := map[*order]bool{}
			for _, o := range s.waiting {
				if _, short := s.lacks(o); !short || queued[o] {
					t.Fatalf("order %d goes on waiting:\n%s", o.number, script)
				}
				queued[o] = true
			}
			for _, o := range s.orders {
				if queued[o] != (o.state == Waiting) {
					t.Fatalf("order %d is %s:\n%s", o.number, o.state, script)
				}
			}
			reserved := map[SKU]amounts{}
			for sku := range s.products {
				reserved[sku] = amounts{}
			}
			for i, o := range s.orders {
				for _, l := range o.lines {
					reserved[l.sku].add(l.held)
					if active := o.state == Placed || o.state == Sending || o.state == Shipped; active && l.qty != l.held.total()+sent(o, l.sku) {
						t.Fatalf("order %d has %s %s, %s reserved and %s sent:\n%s", i+1, l.qty, l.sku, l.held.total(), sent(o, l.sku), script)
					}
				}
				if o.holds() != (o.state == Placed || o.state == Sending) || (len(o.parcels) > 0) != (o.state == Sending || o.state == Shipped) {
					t.Fatalf("order %d is %s:\n%s", i+1, o.state, script)
				}
			}
			for sku, p := range s.products {
				for _, w := range s.warehouses {
					if p.reserved[w] != reserved[sku][w] || p.reserved[w] < 0 || p.free(w) < 0 || !p.unit.allows(p.count[w]) || !p.unit.allows(p.reserved[w]) {
						t.Fatalf("%s has %s in %s, %s reserved, and the orders %s:\n%s", sku, p.count[w], w, p.reserved[w], reserved[sku][w], script)
					}
				}
			}
		}
	}
}
