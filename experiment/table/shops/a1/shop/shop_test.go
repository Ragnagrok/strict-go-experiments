package shop

import (
	"fmt"
	"maps"
	"math/rand"
	"reflect"
	"slices"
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

// Two products, with 10 apples and 5 pens.
const stocked = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 5
`

// The same with taxes, a bulk price and a code.
const taxed = `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 100
receive PEN 5
bulk APPLE 10 1.25
code SPRING 10%
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# stock x\n  #\n", ""},
		{"no newline at the end", "order Bo", "order 1\n"},
		{"the example", stocked + `order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
place 1
show 1
order Bo
orders
orders draft
orders shipped
stock
`, `order 1
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
order 2
1 Ana Paz placed 5.00
2 Bo draft 0.00
2 Bo draft 0.00
APPLE 10 (2 reserved)
PEN 5 (1 reserved)
`},
		{"stock is in the order of the codes", "product B b 1.00\nproduct A1 a 1.00\nproduct A-1 a 1.00\nproduct A a 1.00\nstock\n",
			"A 0\nA-1 0\nA1 0\nB 0\n"},
		{"a product again keeps its stock", stocked + "product PEN Pen 3.00\nstock\n", "APPLE 10\nPEN 5\n"},
		{"add joins lines, and remove takes them out", stocked + `order Bo
add 1 PEN 1
add 1 APPLE 1
add 1 PEN 2
show 1
remove 1 PEN
add 1 PEN 1
show 1
`, `order 1
order 1 Bo: draft
  3 x PEN Blue pen 2.00 = 6.00
  1 x APPLE Red apple 1.50 = 1.50
total 7.50
order 1 Bo: draft
  1 x APPLE Red apple 1.50 = 1.50
  1 x PEN Blue pen 2.00 = 2.00
total 3.50
`},
		{"ship and cancel", stocked + `order Bo
add 1 PEN 2
place 1
ship 1
stock
order Bo
add 2 PEN 3
place 2
stock
cancel 2
stock
`, "order 1\nparcel 1 from MAIN: 2 PEN\nAPPLE 10\nPEN 3\norder 2\nAPPLE 10\nPEN 3 (3 reserved)\nAPPLE 10\nPEN 3\n"},
		{"prices of today in a draft, and later those of then", stocked + `order Placed
order Cancelled
order Draft
order Both
add 1 PEN 1
add 2 PEN 1
add 3 PEN 1
add 4 PEN 1
place 1
cancel 2
place 4
product PEN Pen 9.00
cancel 4
ship 1
orders
show 2
show 3
`, `order 1
order 2
order 3
order 4
parcel 1 from MAIN: 1 PEN
1 Placed shipped 2.00
2 Cancelled cancelled 2.00
3 Draft draft 9.00
4 Both cancelled 2.00
order 2 Cancelled: cancelled
  1 x PEN Blue pen 2.00 = 2.00
total 2.00
order 3 Draft: draft
  1 x PEN Pen 9.00 = 9.00
total 9.00
`},
		{"what is missing", "receive PEN 1\nadd 1 PEN 1\nremove 1 PEN\nplace 1\nship 1\ncancel 1\nshow 1\norder Bo\nadd 1 PEN 1\nremove 1 PEN\nplace 1\n",
			`error: no product PEN
error: no order 1
error: no order 1
error: no order 1
error: no order 1
error: no order 1
error: no order 1
order 1
error: no product PEN
error: order 1 has no PEN
error: order 1 is empty
`},
		{"the state it is in", stocked + `order Bo
ship 1
add 1 PEN 1
place 1
add 1 NONE 1
add 1 PEN 1
remove 1 NONE
place 1
ship 1
cancel 1
ship 1
order Al
cancel 2
cancel 2
place 2
`, `order 1
error: order 1 is draft
error: no product NONE
error: order 1 is placed
error: order 1 is placed
error: order 1 is placed
parcel 1 from MAIN: 1 PEN
error: order 1 is shipped
error: order 1 is shipped
order 2
error: order 2 is cancelled
error: order 2 is cancelled
`},
		{"not enough, and it waits with nothing reserved", stocked + `order Bo
add 1 APPLE 10
add 1 PEN 6
place 1
stock
order Al
add 2 PEN 1
add 2 APPLE 1
place 2
add 1 PEN 1
place 1
`, "order 1\norder 1 waits for PEN\nAPPLE 10\nPEN 5\norder 2\nerror: order 1 is waiting\nerror: order 1 is waiting\n"},
		{"large amounts", "product A a 9999999.99\norder Bo\n" + strings.Repeat("add 1 A 999999\n", 3) + "orders\n",
			"order 1\n1 Bo draft 29999969970000.03\n"},
		{"large amounts with a tax and a code", "product A a 9999999.99 100%\ncode C 100%\norder Bo\norder Al\nuse 2 C\n" +
			strings.Repeat("add 1 A 999999\nadd 2 A 999999\n", 90) + "orders\n",
			"order 1\norder 2\n1 Bo draft 1799998198200001.80\n2 Al draft 0.00\n"},
		{"the example of taxes and discounts", taxed + `order "Ana Paz"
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
		{"a tax without a code, and a code without a tax", `product A a 0.05 10%
product B b 1.00
product C c 0.04 10%
code TEN 10% A
order Bo
add 1 A 1
add 1 B 1
show 1
order Al
use 2 TEN
show 2
add 2 B 1
show 2
product A a 0.05
add 2 A 1
show 2
order Cy
add 3 C 1
show 3
`, `order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 1.00 = 1.00
net 1.05
tax 10% 0.01
total 1.06
order 2
order 2 Al: draft
code TEN -0.00
net 0.00
total 0.00
order 2 Al: draft
  1 x B b 1.00 = 1.00
code TEN -0.00
net 1.00
total 1.00
order 2 Al: draft
  1 x B b 1.00 = 1.00
  1 x A a 0.05 = 0.05
code TEN -0.01
net 1.04
total 1.04
order 3
order 3 Cy: draft
  1 x C c 0.04 = 0.04
net 0.04
tax 10% 0.00
total 0.04
`},
		{"the bulk price of the largest quantity reached", `product A a 1.00
bulk A 10 0.80
bulk A 5 0.90
order Bo
add 1 A 4
orders
add 1 A 1
orders
add 1 A 5
orders
bulk A 10 2.00
product A b 3.00
show 1
`, `order 1
1 Bo draft 4.00
1 Bo draft 4.50
1 Bo draft 8.00
order 1 Bo: draft
  10 x A b 2.00 = 20.00
total 20.00
`},
		{"an amount goes from line to line, by the order of the lines", `product A a 1.00 10%
product B b 2.00 20%
product C c 3.00
code FIVE 3.50 C A
order Bo
add 1 A 1
add 1 B 1
add 1 C 1
use 1 FIVE
show 1
code FIVE 9999999.99
show 1
use 1 none
orders
`, `order 1
order 1 Bo: draft
  1 x A a 1.00 = 1.00
  1 x B b 2.00 = 2.00
  1 x C c 3.00 = 3.00
code FIVE -3.50
net 2.50
tax 10% 0.00
tax 20% 0.40
total 2.90
order 1 Bo: draft
  1 x A a 1.00 = 1.00
  1 x B b 2.00 = 2.00
  1 x C c 3.00 = 3.00
code FIVE -6.00
net 0.00
tax 10% 0.00
tax 20% 0.00
total 0.00
1 Bo draft 6.50
`},
		{"the bill of when it left the draft", taxed + `order Placed
order Cancelled
order Draft
add 1 APPLE 10
add 2 APPLE 10
add 3 APPLE 10
use 1 SPRING
use 2 SPRING
use 3 SPRING
place 1
cancel 2
product APPLE Apple 3.00
bulk APPLE 10 2.00
code SPRING 1.00
orders
ship 1
show 1
show 3
`, `order 1
order 2
order 3
1 Placed placed 12.38
2 Cancelled cancelled 12.38
3 Draft draft 19.00
parcel 1 from MAIN: 10 APPLE
order 1 Placed: shipped
  10 x APPLE Red apple 1.25 = 12.50
code SPRING -1.25
net 11.25
tax 10% 1.13
total 12.38
parcel 1 from MAIN: 10 APPLE
order 3 Draft: draft
  10 x APPLE Apple 2.00 = 20.00
code SPRING -1.00
net 19.00
total 19.00
`},
		{"what is wrong with bulk, code and use", stocked + `bulk NONE 1 1.00
code SPRING 10% PEN NONE OTHER
order Bo
use 2 SPRING
use 1 SPRING
use 1 none
add 1 PEN 1
place 1
use 1 SPRING
use 1 none
code SPRING 10%
use 1 SPRING
`, `error: no product NONE
error: no product NONE
order 1
error: no order 2
error: no code SPRING
error: no code SPRING
error: order 1 is placed
error: order 1 is placed
`},
		{"the stock of each warehouse", stocked + `product NONE n 1.00
stock
warehouse SOUTH
warehouse EAST
receive APPLE 4 SOUTH
receive APPLE 1 MAIN
move APPLE 11 MAIN EAST
move PEN 2 MAIN MAIN
stock
`, `APPLE 10
NONE 0
PEN 5
APPLE 15
  SOUTH 4
  EAST 11
NONE 0
PEN 5
  MAIN 5
`},
		{"what is wrong with warehouses", stocked + `warehouse MAIN
receive NONE 1 SOUTH
receive APPLE 1 SOUTH
move NONE 1 SOUTH EAST
move APPLE 99 SOUTH EAST
move APPLE 99 MAIN EAST
warehouse SOUTH
warehouse SOUTH
move APPLE 11 MAIN SOUTH
order Bo
add 1 APPLE 8
ship 2 EAST
ship 1 EAST
ship 1 SOUTH
place 1
move APPLE 3 MAIN SOUTH
move APPLE 3 MAIN MAIN
move APPLE 2 MAIN SOUTH
ship 1 SOUTH
ship 1 MAIN
ship 1 MAIN
stock
`, `error: warehouse MAIN exists
error: no product NONE
error: no warehouse SOUTH
error: no product NONE
error: no warehouse SOUTH
error: no warehouse EAST
error: warehouse SOUTH exists
error: not enough APPLE in MAIN
order 1
error: no order 2
error: no warehouse EAST
error: order 1 is draft
error: not enough APPLE in MAIN
error: not enough APPLE in MAIN
error: order 1 has nothing in SOUTH
parcel 1 from MAIN: 8 APPLE
error: order 1 is shipped
APPLE 2
  SOUTH 2
PEN 5
  MAIN 5
`},
		{"a line is whole in one warehouse if it can, or else in parts", stocked + `warehouse SOUTH
warehouse EAST
receive APPLE 12 SOUTH
receive APPLE 3 EAST
order Whole
add 1 APPLE 11
place 1
order Parts
add 2 PEN 1
add 2 APPLE 12
place 2
stock
order TooMany
add 3 APPLE 3
place 3
ship 2
show 2
`, `order 1
order 2
APPLE 25 (23 reserved)
  MAIN 10 (10 reserved)
  SOUTH 12 (12 reserved)
  EAST 3 (1 reserved)
PEN 5 (1 reserved)
  MAIN 5 (1 reserved)
order 3
order 3 waits for APPLE
parcel 1 from MAIN: 1 PEN, 10 APPLE
parcel 2 from SOUTH: 1 APPLE
parcel 3 from EAST: 1 APPLE
order 2 Parts: shipped
  1 x PEN Blue pen 2.00 = 2.00
  12 x APPLE Red apple 1.50 = 18.00
total 20.00
parcel 1 from MAIN: 1 PEN, 10 APPLE
parcel 2 from SOUTH: 1 APPLE
parcel 3 from EAST: 1 APPLE
`},
		{"an order that is sending", stocked + `warehouse SOUTH
receive APPLE 4 SOUTH
order Bo
add 1 APPLE 12
add 1 PEN 1
place 1
ship 1 SOUTH
orders sending
orders placed
add 1 PEN 1
place 1
ship 1 SOUTH
stock
ship 1
orders sending
show 1
`, `order 1
parcel 1 from SOUTH: 2 APPLE
1 Bo sending 20.00
error: order 1 is sending
error: order 1 is sending
error: order 1 has nothing in SOUTH
APPLE 12 (10 reserved)
  MAIN 10 (10 reserved)
  SOUTH 2
PEN 5 (1 reserved)
  MAIN 5 (1 reserved)
parcel 2 from MAIN: 10 APPLE, 1 PEN
order 1 Bo: shipped
  12 x APPLE Red apple 1.50 = 18.00
  1 x PEN Blue pen 2.00 = 2.00
total 20.00
parcel 1 from SOUTH: 2 APPLE
parcel 2 from MAIN: 10 APPLE, 1 PEN
`},
		{"cancel what has not left, at the prices, the code and the taxes of when it was placed", taxed + `warehouse SOUTH
receive APPLE 20 SOUTH
order Bo
add 1 PEN 1
add 1 APPLE 110
use 1 SPRING
place 1
ship 1 SOUTH
product APPLE Apple 9.00 50%
bulk APPLE 10 8.00
code SPRING 50%
cancel 1
show 1
stock
cancel 1
ship 1
`, `order 1
parcel 1 from SOUTH: 10 APPLE
order 1 Bo: shipped
  10 x APPLE Red apple 1.25 = 12.50
code SPRING -1.25
net 11.25
tax 10% 1.13
total 12.38
parcel 1 from SOUTH: 10 APPLE
APPLE 110
  MAIN 100
  SOUTH 10
PEN 5
  MAIN 5
error: order 1 is shipped
error: order 1 is shipped
`},
		{"fewer than those of the bulk price keep it, and an amount is taken again", `product A a 1.00
product B b 1.00
bulk A 5 0.50
code TWO 2.00
warehouse W
receive A 3
receive A 2 W
receive B 9 W
order Bo
add 1 A 5
add 1 B 2
use 1 TWO
place 1
show 1
ship 1 MAIN
cancel 1
show 1
`, `order 1
order 1 Bo: placed
  5 x A a 0.50 = 2.50
  2 x B b 1.00 = 2.00
code TWO -2.00
net 2.50
total 2.50
parcel 1 from MAIN: 3 A
order 1 Bo: shipped
  3 x A a 0.50 = 1.50
code TWO -1.50
net 0.00
total 0.00
parcel 1 from MAIN: 3 A
`},
		{"the tax is rounded in each line", `product A a 0.05 10%
product B b 0.05 10%
product C c 0.04 10%
order Bo
add 1 A 1
add 1 B 1
add 1 C 1
show 1
orders
`, `order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.04 = 0.04
net 0.14
tax 10% 0.02
total 0.16
1 Bo draft 0.16
`},
		{"returns give back all that the line cost, in parts", `product A a 1.00 10%
product B b 5.00
code TEN 10% A
warehouse W
receive A 3
receive B 1
order Bo
add 1 B 1
add 1 A 3
use 1 TEN
place 1
ship 1
product A x 9.00
return 1 A 1
return 1 B 1 W
return 1 A 1
return 1 A 2
return 1 A 1 W
return 1 A 1
show 1
orders
stock
balance Bo
order Al
add 2 B 1
place 2
`, `order 1
parcel 1 from MAIN: 1 B, 3 A
refund 0.99
refund 5.00
refund 0.99
error: not enough A was sent
refund 0.99
error: not enough A was sent
order 1 Bo: shipped
  1 x B b 5.00 = 5.00
  3 x A a 1.00 = 3.00
code TEN -0.30
net 7.70
tax 10% 0.27
total 7.97
parcel 1 from MAIN: 1 B, 3 A
returned 1 B 5.00
returned 3 A 2.97
1 Bo shipped 7.97
A 3
  MAIN 2
  W 1
B 1
  W 1
Bo owes nothing
order 2
`},
		{"each refund is what is due less what was given back", `product A a 0.05
bulk A 3 0.01
product B b 0.01
code ONE 0.01 B
receive A 3
receive B 3
order Bo
add 1 B 3
use 1 ONE
place 1
ship 1
return 1 B 1
return 1 B 1
return 1 B 1
show 1
`, `order 1
parcel 1 from MAIN: 3 B
refund 0.01
refund 0.00
refund 0.01
order 1 Bo: shipped
  3 x B b 0.01 = 0.03
code ONE -0.01
net 0.02
total 0.02
parcel 1 from MAIN: 3 B
returned 3 B 0.02
`},
		{"what is wrong with returns", stocked + `warehouse W
receive PEN 5 W
return 1 NONE 1 NONE
order Bo
add 1 APPLE 2
add 1 PEN 7
return 1 NONE 1 NONE
return 1 NONE 1
place 1
return 1 APPLE 1
ship 1 W
return 1 NONE 1
return 1 APPLE 1
return 1 PEN 3
return 1 PEN 1
cancel 1
ship 1
cancel 1
order Al
cancel 2
return 2 PEN 1
`, `error: no order 1
order 1
error: no warehouse NONE
error: order 1 is draft
error: order 1 is placed
parcel 1 from W: 2 PEN
error: order 1 has no NONE
error: not enough APPLE was sent
error: not enough PEN was sent
refund 2.00
error: order 1 has returns
parcel 2 from MAIN: 2 APPLE, 5 PEN
error: order 1 is shipped
order 2
error: order 2 is cancelled
`},
		{"a refund of large amounts", "product A a 9999999.99 100%\n" + strings.Repeat("receive A 999999\n", 90) + "order Bo\n" +
			strings.Repeat("add 1 A 999999\n", 90) + "place 1\nship 1\n" + strings.Repeat("return 1 A 999999\n", 2) + "balance Bo\n",
			"order 1\nparcel 1 from MAIN: 89999910 A\nrefund 19999979980000.02\nrefund 19999979980000.02\nBo owes 1759998238240001.76\n"},
		{"what customers owe", stocked + `balance Bo
pay Bo 1.00
limit Bo none
customers
order Bo
order "Ana Paz"
order bo
order "Bo"
add 1 PEN 1
add 4 APPLE 1
balance "Bo"
place 1
balance Bo
place 4
balance Bo
pay Bo 5.00
pay "Ana Paz" 0.05
customers
cancel 4
balance Bo
`, `error: no customer Bo
error: no customer Bo
error: no customer Bo
order 1
order 2
order 3
order 4
Bo owes nothing
Bo owes 2.00
Bo owes 3.50
Ana Paz is owed 0.05
Bo is owed 1.50
bo owes nothing
Bo is owed 3.00
`},
		{"cancelling what has not left is no longer owed", stocked + `warehouse W
receive PEN 1 W
order Bo
add 1 PEN 6
place 1
balance Bo
ship 1 W
balance Bo
cancel 1
balance Bo
`, "order 1\nBo owes 12.00\nparcel 1 from W: 1 PEN\nBo owes 12.00\nBo owes 2.00\n"},
		{"the limit", stocked + `order "Ana Paz"
order "Ana Paz"
add 1 PEN 2
add 2 PEN 9
limit "Ana Paz" 3.99
place 2
place 1
stock
limit "Ana Paz" 4.00
place 1
remove 2 PEN
add 2 APPLE 1
place 2
pay "Ana Paz" 1.49
place 2
pay "Ana Paz" 0.01
place 2
limit "Ana Paz" 0.00
order "Ana Paz"
add 3 APPLE 1
place 3
limit "Ana Paz" none
place 3
balance "Ana Paz"
`, `order 1
order 2
error: Ana Paz would owe 18.00, over 3.99
error: Ana Paz would owe 4.00, over 3.99
APPLE 10
PEN 5
error: Ana Paz would owe 5.50, over 4.00
error: Ana Paz would owe 4.01, over 4.00
order 3
error: Ana Paz would owe 5.50, over 0.00
Ana Paz owes 5.50
`},
		{"the example of the kilo", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 7.25
receive APPLE 2.750 SOUTH
receive PEN 3.0
order "Ana Paz"
add 1 APPLE 1
add 1 APPLE 0.25
add 1 PEN 2
place 1
ship 1
return 1 APPLE 0.5
order Bo
add 2 APPLE 2.00
place 2
move APPLE 0.5 MAIN SOUTH
move APPLE 0.5 SOUTH MAIN
show 1
stock
`, `order 1
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 2
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 1
  MAIN 1
`},
		{"what is wrong with units", `product A a 1.00 kg
product P p 1.00 10%
product A b 2.00 5%
product P q 2.00 kg
bulk NONE 1.5 1.00
bulk P 1.5 1.00
receive NONE 1.5 NONE
receive P 1.5 NONE
receive P 1.5
receive P 4
move P 1.5 MAIN NONE
move P 9.5 MAIN MAIN
order Bo
add 2 P 1.5
add 1 NONE 1.5
add 1 P 1.5
add 1 P 2
show 1
return 1 P 1.5
place 1
add 1 P 1.5
return 1 P 1.5
ship 1
return 1 A 1.5
return 1 P 9.5
return 1 P 9
stock
`, `error: A is sold by the kilo
error: P is sold by the unit
error: no product NONE
error: P is sold by the unit
error: no product NONE
error: no warehouse NONE
error: P is sold by the unit
error: no warehouse NONE
error: P is sold by the unit
order 1
error: no order 2
error: no product NONE
error: P is sold by the unit
order 1 Bo: draft
  2 x P p 1.00 = 2.00
net 2.00
tax 10% 0.20
total 2.20
error: order 1 is draft
error: P is sold by the unit
error: order 1 is placed
parcel 1 from MAIN: 2 P
error: order 1 has no A
error: P is sold by the unit
error: not enough P was sent
A 0 kg
P 2
`},
		{"kilos with bulk, code and tax, and refunds that add up to all", `product A a 0.99 10% kg
bulk A 2.5 0.33
code C 10%
receive A 10
order Bo
add 1 A 2.499
show 1
add 1 A 0.001
use 1 C
place 1
ship 1
return 1 A 0.833
return 1 A 0.833
return 1 A 0.835
return 1 A 0.834
show 1
`, `order 1
order 1 Bo: draft
  2.499 kg x A a 0.99 = 2.47
net 2.47
tax 10% 0.25
total 2.72
parcel 1 from MAIN: 2.5 kg A
refund 0.28
refund 0.27
error: not enough A was sent
refund 0.28
order 1 Bo: shipped
  2.5 kg x A a 0.33 = 0.83
code C -0.08
net 0.75
tax 10% 0.08
total 0.83
parcel 1 from MAIN: 2.5 kg A
returned 2.5 kg A 0.83
`},
		{"orders that wait are placed from the first to wait, and one that cannot does not stop the next", stocked + `order Bo
order Al
order Cy
order Di
add 1 APPLE 1
add 1 PEN 6
add 2 APPLE 30
add 2 PEN 30
add 3 PEN 7
add 4 PEN 5
place 3
place 2
place 1
place 4
orders waiting
ship 3
add 3 PEN 1
use 3 none
return 3 PEN 1
place 3
receive PEN 1
cancel 4
stock
receive PEN 7
receive APPLE 1 NONE
ship 4
cancel 3
cancel 3
receive PEN 100
receive APPLE 21
orders
`, `order 1
order 2
order 3
order 4
order 3 waits for PEN
order 2 waits for APPLE
order 1 waits for PEN
1 Bo waiting 13.50
2 Al waiting 105.00
3 Cy waiting 14.00
error: order 3 is waiting
error: order 3 is waiting
error: order 3 is waiting
error: order 3 is waiting
error: order 3 is waiting
order 1 placed
APPLE 10 (1 reserved)
PEN 6 (6 reserved)
order 3 placed
error: no warehouse NONE
error: order 4 is cancelled
error: order 3 is cancelled
order 2 placed
1 Bo placed 13.50
2 Al placed 105.00
3 Cy cancelled 14.00
4 Di cancelled 10.00
`},
		{"what a return and a cancelled sending order leave is for those that wait", stocked + `warehouse W
receive PEN 1 W
order Bo
add 1 PEN 5
place 1
ship 1
order Al
add 2 PEN 2
place 2
return 1 PEN 1
order Cy
add 3 PEN 3
place 3
receive APPLE 2 W
order Di
add 4 APPLE 12
place 4
order Ed
add 5 APPLE 2
place 5
ship 4 MAIN
cancel 4
show 2
ship 2
`, `order 1
parcel 1 from MAIN: 5 PEN
order 2
order 2 waits for PEN
refund 2.00
order 2 placed
order 3
order 3 waits for PEN
order 4
order 5
order 5 waits for APPLE
parcel 1 from MAIN: 10 APPLE
order 5 placed
order 2 Al: placed
  2 x PEN Blue pen 2.00 = 4.00
total 4.00
parcel 1 from MAIN: 1 PEN
parcel 2 from W: 1 PEN
`},
		{"an order that waits has the bill of then, and is owed", taxed + `order Bo
add 1 PEN 6
use 1 SPRING
limit Bo 13.06
place 1
limit Bo 13.07
place 1
product PEN Pen 9.00
code SPRING 50%
balance Bo
order Bo
add 2 APPLE 1
place 2
limit Bo 0.00
receive PEN 1
show 1
cancel 1
balance Bo
show 1
`, `order 1
error: Bo would owe 13.07, over 13.06
order 1 waits for PEN
Bo owes 13.07
order 2
error: Bo would owe 14.72, over 13.07
order 1 placed
order 1 Bo: placed
  6 x PEN Blue pen 2.00 = 12.00
code SPRING -1.20
net 10.80
tax 21% 2.27
total 13.07
Bo owes nothing
order 1 Bo: cancelled
  6 x PEN Blue pen 2.00 = 12.00
code SPRING -1.20
net 10.80
tax 21% 2.27
total 13.07
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestReadsCommands(t *testing.T) {
	for line, want := range map[string]Command{
		`  product   T-SHIRT2  "A  # b"  0.05  `: SetProduct{SKU: "T-SHIRT2", Name: "A  # b", Price: 5, Unit: ByUnit},
		`product A "a" 1200.00`:                  SetProduct{SKU: "A", Name: "a", Price: 120000, Unit: ByUnit},
		`product A a 1.00 0%`:                    SetProduct{SKU: "A", Name: "a", Price: 100, Tax: 0, Unit: ByUnit},
		`product A a 1.00 100%`:                  SetProduct{SKU: "A", Name: "a", Price: 100, Tax: 100, Unit: ByUnit},
		`product A a 1.00 kg`:                    SetProduct{SKU: "A", Name: "a", Price: 100, Tax: 0, Unit: ByKilo},
		`product A kg 1.00 5% kg`:                SetProduct{SKU: "A", Name: "kg", Price: 100, Tax: 5, Unit: ByKilo},
		`bulk A 2.50 0.01`:                       SetBulk{SKU: "A", From: 2500, Price: 1},
		`add 1 A 0.5`:                            Add{Order: 1, SKU: "A", Qty: 500},
		`add 1 A 999999.999`:                     Add{Order: 1, SKU: "A", Qty: 999999999},
		`return 1 A 0.001`:                       Return{Order: 1, SKU: "A", Qty: 1, Warehouse: "MAIN"},
		`receive A 3.000 W`:                      Receive{SKU: "A", Qty: 3 * one, Warehouse: "W"},
		`move A 0.125 W V`:                       Move{SKU: "A", Qty: 125, From: "W", To: "V"},
		`orders waiting`:                         Orders{Only: Waiting},
		`bulk A 10 0.01`:                         SetBulk{SKU: "A", From: 10 * one, Price: 1},
		`code X-1 1%`:                            SetCode{Code: "X-1", Discount: Percent(1), SKUs: nil},
		`code X 1.00 B A`:                        SetCode{Code: "X", Discount: Money(100), SKUs: []string{"B", "A"}},
		`use 1 X`:                                Use{Order: 1, Code: "X"},
		`use 1 none`:                             Use{Order: 1, Code: ""},
		`order " "`:                              NewOrder{Customer: " "},
		`order #1`:                               NewOrder{Customer: "#1"},
		`add 999999 A 100000`:                    Add{Order: 999999, SKU: "A", Qty: 100000 * one},
		`orders`:                                 Orders{Only: ""},
		`orders sending`:                         Orders{Only: Sending},
		`warehouse W-1`:                          NewWarehouse{Name: "W-1"},
		`receive A 1`:                            Receive{SKU: "A", Qty: 1 * one, Warehouse: "MAIN"},
		`receive A 1 W`:                          Receive{SKU: "A", Qty: 1 * one, Warehouse: "W"},
		`move A 1 W V`:                           Move{SKU: "A", Qty: 1 * one, From: "W", To: "V"},
		`ship 1`:                                 Ship{Order: 1, Warehouse: ""},
		`ship 1 W`:                               Ship{Order: 1, Warehouse: "W"},
		`orders cancelled`:                       Orders{Only: Cancelled},
		`return 1 A 2`:                           Return{Order: 1, SKU: "A", Qty: 2 * one, Warehouse: "MAIN"},
		`return 1 A 2 W`:                         Return{Order: 1, SKU: "A", Qty: 2 * one, Warehouse: "W"},
		`pay "Ana Paz" 0.01`:                     Pay{Customer: "Ana Paz", Amount: 1},
		`limit Ana 0.00`:                         SetLimit{Customer: "Ana", Most: new(Money(0))},
		`limit none none`:                        SetLimit{Customer: "none", Most: nil},
		`balance Ana`:                            Balance{Customer: "Ana"},
		`customers`:                              Customers{},
	} {
		if got, ok := readCommand(line); !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %#v, %v, want %#v", line, got, ok, want)
		}
	}
}

func TestBadCommands(t *testing.T) {
	for _, line := range []string{
		`sell`, `Stock`, `"stock"`, `stock now`, `stock #`, "stock\t",
		`product`, `product A a`, `product A a 1.00 b`, `product a a 1.00`, `product 1A a 1.00`, `product "A" a 1.00`,
		`product A a 0.00`, `product A a 1`, `product A a 1.5`, `product A a 1.500`, `product A a .50`, `product A a 00.50`,
		`product A a 01.00`, `product A a 12345678.00`, `product A a -1.00`, `product A a "1.00"`,
		`product A a 1.00 10`, `product A a 1.00 05%`, `product A a 1.00 00%`, `product A a 1.00 101%`, `product A a 1.00 %`,
		`product A a 1.00 -1%`, `product A a 1.00 1.5%`, `product A a 1.00 "10%"`, `product A a 1.00 10% b`, `product A a 10%`,
		`product A a 1.00 Kg`, `product A a 1.00 "kg"`, `product A a 1.00 kg 10%`, `product A a 1.00 kg kg`, `product A a kg`, `product A kg`,
		`receive A 0.0`, `receive A 0.000`, `receive A 1.`, `receive A .5`, `receive A 00.5`, `receive A 01.5`, `receive A 1.2345`,
		`receive A 1000000.5`, `receive A 1.5.5`, `receive A 1,5`, `receive A -0.5`, `receive A "0.5"`, `receive A 1.5kg`, `receive A 1.5 kg`,
		`add 1.0 A 1`, `place 1.0`, `bulk A 0.0 1.00`, `move A 0.0 W V`, `return 1 A 0.0`,
		`bulk A 1`, `bulk A 0 1.00`, `bulk A 1 0.00`, `bulk A 1 10%`, `bulk A 1 1.00 1`, `bulk a 1 1.00`,
		`code X`, `code x 10%`, `code none 10%`, `code X 0%`, `code X 101%`, `code X 010%`, `code X 0.00`, `code X 10`,
		`code X "10%"`, `code X 10% a`, `code X 10% "A"`, `code "X" 10%`,
		`use 1`, `use X`, `use 1 x`, `use 1 None`, `use 1 "none"`, `use 1 "X"`, `use 1 X Y`, `use 0 X`,
		`receive A 0`, `receive A 01`, `receive A 1000000`, `receive A +1`, `receive A "1"`, `receive A`, `receive A 1 w`, `receive A 1 "W"`, `receive A 1 W V`,
		`warehouse`, `warehouse w`, `warehouse "W"`, `warehouse W V`,
		`move A 1`, `move A 1 W`, `move A 0 W V`, `move A 1 W v`, `move A 1 W V U`, `move a 1 W V`,
		`order`, `order Ana Paz`, `order ""`, `order "Ana`, `order Ana"`, `order A"n"a`, `order "Ana"Paz`, `order "Ana""Paz"`,
		`add 1 A`, `add 0 A 1`, `add A 1 1`, `remove 1`, `remove 1 A 1`, `place`, `place x`, `ship 1 1`, `ship W`, `ship 1 W V`, `ship 1 "W"`, `cancel 01`, `show`,
		`return 1 A`, `return 1 A 0`, `return 1 A 1 w`, `return 1 A 1 W V`, `return A 1`, `return 1 "A" 1`,
		`pay Ana`, `pay Ana 0.00`, `pay Ana 1`, `pay Ana Paz 1.00`, `pay 1.00`, `pay Ana 1.00 2.00`, `pay Ana none`,
		`limit Ana`, `limit Ana None`, `limit Ana "none"`, `limit Ana 1`, `limit Ana 1.00 none`, `limit none`,
		`balance`, `balance Ana Paz`, `balance ""`, `customers Ana`,
		`orders open`, `orders "placed"`, `orders placed draft`,
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%s: got %q", line, got)
		}
	}
}

// With random commands, what is reserved in each warehouse is what the orders have to send from it, there is never more of it
// than stock, nothing is lost, no order waits for what there is, and a command that fails changes nothing.
func TestNothingIsLost(t *testing.T) {
	skus, names := []string{"A", "B", "C"}, []string{firstWarehouse, "W1", "W2"}
	seen := map[State]int{}
	for range 300 {
		s, received := New(), map[string]Qty{}
		for range 300 {
			sku, n, qty := skus[rand.Intn(len(skus))], 1+rand.Intn(8), Qty(1+rand.Intn(9))*one
			if rand.Intn(4) == 0 {
				qty /= 8
			}
			unit := []Unit{ByUnit, ByKilo}[rand.Intn(2)] // what counts is the first that each product has
			w, to := names[rand.Intn(len(names))], names[rand.Intn(len(names))]
			name := []string{"Bo", "Al"}[rand.Intn(2)]
			commands := []Command{
				SetProduct{SKU: sku, Name: "n", Price: Money(qty / 100), Tax: Percent(n), Unit: unit}, NewOrder{Customer: name}, NewWarehouse{Name: w},
				Receive{SKU: sku, Qty: qty, Warehouse: w}, Move{SKU: sku, Qty: qty, From: w, To: to},
				Add{Order: n, SKU: sku, Qty: qty}, Add{Order: n, SKU: sku, Qty: qty}, Remove{Order: n, SKU: sku},
				Place{Order: n}, Place{Order: n}, Ship{Order: n, Warehouse: ""}, Ship{Order: n, Warehouse: w}, Ship{Order: n, Warehouse: w},
				Cancel{Order: n}, SetBulk{SKU: sku, From: qty, Price: Money(n)},
				SetCode{Code: sku, Discount: Percent(n), SKUs: []string{sku, "B"}}, Use{Order: n, Code: sku}, Use{Order: n, Code: ""},
				Return{Order: n, SKU: sku, Qty: qty, Warehouse: w}, Return{Order: n, SKU: sku, Qty: one, Warehouse: w},
				Pay{Customer: name, Amount: Money(qty / 100)}, SetLimit{Customer: name, Most: new(Money(n * 100))}, SetLimit{Customer: name, Most: nil},
			}
			c := commands[rand.Intn(len(commands))]
			before := picture(s)
			_, err := s.Do(c)
			if err != nil && picture(s) != before {
				t.Fatalf("%#v fails with %v, and changes\n%s\nto\n%s", c, err, before, picture(s))
			}
			if r, ok := c.(Receive); ok && err == nil {
				received[r.SKU] += r.Qty
			}
			type place struct{ warehouse, sku string }
			toSend, there := map[place]Qty{}, map[string]Qty{} // there: in the warehouses, or sent
			for _, o := range s.orders {
				seen[o.state]++
				ofOrder := o.sent()
				for sku, qty := range ofOrder {
					there[sku] += qty - o.returns[sku].qty
				}
				checkReturns(t, o)
				for _, l := range o.toSend {
					toSend[place{l.in.name, l.sku}] += l.qty
					ofOrder[l.sku] += l.qty
				}
				if (o.state == Placed || o.state == Sending) != (len(o.toSend) > 0) ||
					(o.state == Sending || o.state == Shipped) != (len(o.parcels) > 0) {
					t.Fatalf("after %#v, order %d is %s with %v to send and %v sent", c, o.n, o.state, o.toSend, o.parcels)
				}
				if slices.Contains(s.waiting, o) != (o.state == Waiting) {
					t.Fatalf("after %#v, order %d is %s, and those that wait are %v", c, o.n, o.state, s.waiting)
				}
				if o.state == Waiting {
					if _, lacks := allotAll(o.sold.lines(), s.warehouses); lacks == "" {
						t.Fatalf("after %#v, order %d waits for nothing", c, o.n)
					}
				}
				if o.state == Draft || o.state == Waiting || o.state == Cancelled {
					continue
				}
				sold := map[string]Qty{}
				for _, l := range o.sold.charges {
					if err := s.products[l.sku].unit.allows(l.sku, l.qty); err != nil {
						t.Fatalf("after %#v, order %d has %v: %v", c, o.n, l.qty, err)
					}
					sold[l.sku] = l.qty
				}
				if !maps.Equal(sold, ofOrder) {
					t.Fatalf("after %#v, order %d sold %v, and sent or has to send %v", c, o.n, sold, ofOrder)
				}
			}
			for _, w := range s.warehouses {
				for sku, has := range w.has {
					there[sku] += has.stock
					if has.reserved != toSend[place{w.name, sku}] || has.free() < 0 {
						t.Fatalf("after %#v, %s has %v of %s, and %v to send", c, w.name, has, sku, toSend[place{w.name, sku}])
					}
				}
			}
			if !maps.Equal(there, received) {
				t.Fatalf("after %#v, there are %v of the %v received", c, there, received)
			}
		}
	}
	for _, state := range []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled} {
		if seen[state] == 0 {
			t.Errorf("no order was %s", state)
		}
	}
}

// checkReturns says if what came back of an order is more than what was sent, or is not what was given back for it.
func checkReturns(t *testing.T, o *order) {
	t.Helper()
	for sku, r := range o.returns {
		c, ok := o.sold.find(sku)
		if !ok || r.qty > o.sent()[sku] || r.refund > c.total() || r.qty == c.qty && r.refund != c.total() {
			t.Fatalf("order %d has %+v returned of %+v", o.n, r, c)
		}
	}
}

// With random commands, what a customer owes changes by what each command says, and place never takes it over the limit.
func TestAccounts(t *testing.T) {
	seen := map[string]int{}
	for range 300 {
		s := New()
		for _, c := range []Command{
			SetProduct{SKU: "A", Name: "a", Price: 33, Tax: 21, Unit: ByKilo}, SetProduct{SKU: "B", Name: "b", Price: 107, Tax: 10, Unit: ByUnit},
			SetCode{Code: "C", Discount: Percent(15), SKUs: nil}, Receive{SKU: "A", Qty: 12 * one, Warehouse: firstWarehouse},
			Receive{SKU: "B", Qty: 12 * one, Warehouse: firstWarehouse}, NewOrder{Customer: "Bo"},
		} {
			if _, err := s.Do(c); err != nil {
				t.Fatal(err)
			}
		}
		bo := s.customers["Bo"]
		for range 100 {
			sku, n, qty := []string{"A", "B"}[rand.Intn(2)], 1+rand.Intn(8), Qty(1+rand.Intn(5))*one
			if sku == "A" {
				qty -= Qty(rand.Intn(1000))
			}
			commands := []Command{
				NewOrder{Customer: "Bo"}, Add{Order: n, SKU: sku, Qty: qty}, Use{Order: n, Code: "C"}, Place{Order: n},
				Ship{Order: n, Warehouse: ""}, Cancel{Order: n}, Return{Order: n, SKU: sku, Qty: qty, Warehouse: firstWarehouse},
				Pay{Customer: "Bo", Amount: Money(n * 50)}, SetLimit{Customer: "Bo", Most: new(Money(n * 200))},
			}
			c := commands[rand.Intn(len(commands))]
			before, was := bo.owes(), Draft
			if n <= len(s.orders) {
				was = s.orders[n-1].state
			}
			answer, err := s.Do(c)
			want := before
			if err == nil {
				seen[fmt.Sprintf("%T", c)]++
				switch c := c.(type) {
				case Place:
					want += s.orders[n-1].sold.total
					if bo.limit != nil && want > *bo.limit {
						t.Fatalf("placed for %v, over %v", want, *bo.limit)
					}
				case Cancel:
					if was == Placed || was == Waiting {
						want -= s.orders[n-1].sold.total
					}
				case Pay:
					want -= c.Amount
				case Return:
					var units, cents Money
					if _, err := fmt.Sscanf(answer, "refund %d.%d\n", &units, &cents); err != nil {
						t.Fatalf("%q: %v", answer, err)
					}
					want -= units*100 + cents
				}
			}
			if got := bo.owes(); got != want {
				t.Fatalf("after %#v (%v), owes %v, want %v", c, err, got, want)
			}
		}
	}
	for _, c := range []Command{Place{}, Cancel{}, Pay{}, Return{}} {
		if seen[fmt.Sprintf("%T", c)] == 0 {
			t.Errorf("no %T went well", c)
		}
	}
}

// With random sales and codes, the parts of a bill add up, and a code never takes more than what it is for costs.
func TestBillsAddUp(t *testing.T) {
	for range 2000 {
		var sales []sale
		var cost, ofCode Money
		c := &code{name: "C", discount: Percent(1 + rand.Intn(100)), skus: []string{"A", "C"}}
		if rand.Intn(2) == 0 {
			c.discount = Money(1 + rand.Intn(3000))
		}
		for _, sku := range []string{"A", "B", "C", "D"} {
			s := sale{line: line{sku: sku, qty: Qty(1 + rand.Intn(9000)), unit: ByKilo}, name: "n", price: Money(1 + rand.Intn(300)), rate: Percent(rand.Intn(3) * 50)}
			sales = append(sales, s)
			cost += s.cost()
			if c.isFor(sku) {
				ofCode += s.cost()
			}
		}
		b := newBill(sales, c)
		total := b.net
		for _, t := range b.taxes {
			total += t.amount
		}
		var lines Money
		for _, c := range b.charges {
			lines += c.total()
		}
		if lines != b.total || b.net != cost-b.taken || b.total != total || b.taken < 0 || b.taken > ofCode {
			t.Fatalf("of %v, %+v:\n%v", cost, *c, b)
		}
		if m, ok := c.discount.(Money); ok && b.taken != min(m, ofCode) {
			t.Fatalf("%v takes %v of %v", m, b.taken, ofCode)
		}
	}
}

func TestPercentRoundsHalfUp(t *testing.T) {
	for p := range Percent(101) {
		for m := range Money(1000) {
			if got, want := p.of(m), (2*m*Money(p)+100)/200; got != want {
				t.Fatalf("%v of %v: got %v, want %v", p, m, got, want)
			}
		}
	}
}

func TestTimesRoundsHalfUp(t *testing.T) {
	for _, c := range []struct {
		price Money
		qty   Qty
		want  Money
	}{{150, 1250, 188}, {1, 499, 0}, {1, 500, 1}, {1, 1499, 1}, {3, 1500, 5}, {200, 2 * one, 400}, {999999999, 999999999, 999999998000000}} {
		if got := c.price.times(c.qty); got != c.want {
			t.Errorf("%v of %v: got %v, want %v", c.qty, c.price, got, c.want)
		}
	}
}

func TestQtyIsWrittenWithoutZerosAtTheEnd(t *testing.T) {
	for q, want := range map[Qty]string{0: "0", 1: "0.001", 125: "0.125", 500: "0.5", 1050: "1.05", 3000: "3", 100000: "100", 2500: "2.5"} {
		if got := q.String(); got != want {
			t.Errorf("%d: got %s, want %s", int64(q), got, want)
		}
	}
}

func TestPartRoundsHalfUp(t *testing.T) {
	for n := Qty(1); n < 30; n++ {
		for x := range n + 1 {
			for m := range Money(200) {
				// The most cents that are not above the exact part and a half.
				want := Money(0)
				for 2*want*Money(n) <= 2*m*Money(x)+Money(n) {
					want++
				}
				if got := m.part(x, n); got != want-1 {
					t.Fatalf("%v of %v for %v: got %v, want %v", x, n, m, got, want-1)
				}
			}
		}
	}
}

// picture is all that the shop can say.
func picture(s *Shop) string {
	var b strings.Builder
	b.WriteString(s.stock())
	b.WriteString(s.listCustomers())
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		if limit := s.customers[name].limit; limit != nil {
			fmt.Fprintln(&b, name, *limit)
		}
	}
	for _, o := range s.orders {
		shown, err := s.show(Show{Order: o.n})
		fmt.Fprintln(&b, shown, err)
	}
	return b.String()
}
