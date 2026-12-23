package shop

import (
	"fmt"
	"math/rand"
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

// stocked has 10 APPLE, 5 PEN, and the draft order 1 with 2 APPLE and 1 PEN.
const stocked = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 5
order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
`

// taxed has the draft order 1 with 12 APPLE, of 10% and with a bulk price, and 1 PEN, of 21%.
const taxed = `product APPLE "Red apple" 1.50 10%
bulk APPLE 10 1.25
product PEN "Blue pen" 2.00 21%
receive APPLE 20
receive PEN 5
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
`

// spread has the draft order 1 with 6 APPLE and 1 PEN, and 4 APPLE in MAIN, 4 in SOUTH, 5 in NORTH, and 1 PEN in SOUTH.
const spread = `product APPLE "Red apple" 1.50 10%
bulk APPLE 6 1.25
product PEN "Blue pen" 2.00 21%
warehouse SOUTH
warehouse NORTH
receive APPLE 4
receive APPLE 4 SOUTH
receive APPLE 5 NORTH
receive PEN 1 SOUTH
order "Ana Paz"
add 1 APPLE 6
add 1 PEN 1
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# x \"\n  #stock\n", ""},
		{"no newline at the end, and many spaces", "  order   Ana  ", "order 1\n"},
		{"nothing to list", "stock\norders\norders draft\n", ""},
		{"show", stocked + "place 1\nshow 1\n", `order 1
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
`},
		{"show an empty order", "order Bo\nshow 1\n", "order 1\norder 1 Bo: draft\ntotal 0.00\n"},
		{"orders", stocked + "place 1\norder Bo\norders\norders placed\norders shipped\n",
			"order 1\norder 2\n1 Ana Paz placed 5.00\n2 Bo draft 0.00\n1 Ana Paz placed 5.00\n"},
		{"stock, by the code of each character", "product B b 1.00\nproduct A1 a 1.00\nproduct A-1 a 1.00\nproduct A a 1.00\nproduct AA a 1.00\nstock\n",
			"A 0\nA-1 0\nA1 0\nAA 0\nB 0\n"},
		{"reserved, shipped", stocked + "place 1\nstock\nship 1\nstock\n",
			"order 1\nAPPLE 10 (2 reserved)\nPEN 5 (1 reserved)\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nAPPLE 8\nPEN 4\n"},
		{"reserved, cancelled", stocked + "place 1\ncancel 1\nstock\n", "order 1\nAPPLE 10\nPEN 5\n"},
		{"add to a line, and remove", stocked + "add 1 APPLE 3\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n", `order 1
order 1 Ana Paz: draft
  5 x APPLE Red apple 1.50 = 7.50
  1 x PEN Blue pen 2.00 = 2.00
total 9.50
order 1 Ana Paz: draft
  1 x PEN Blue pen 2.00 = 2.00
  1 x APPLE Red apple 1.50 = 1.50
total 3.50
`},
		{"names and prices of today in a draft", stocked + "product PEN Pen 0.05\nshow 1\n", `order 1
order 1 Ana Paz: draft
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Pen 0.05 = 0.05
total 3.05
`},
		{"of when it was placed, also if it is then cancelled",
			stocked + "place 1\nproduct PEN Pen 9.00\norders\ncancel 1\norders\n",
			"order 1\n1 Ana Paz placed 5.00\n1 Ana Paz cancelled 5.00\n"},
		{"of when the draft was cancelled", stocked + "product PEN Pen 3.00\ncancel 1\nproduct PEN Pen 9.00\norders\n",
			"order 1\n1 Ana Paz cancelled 6.00\n"},
		{"another name leaves the stock", stocked + "product PEN Pen 9.00\nstock\n", "order 1\nAPPLE 10\nPEN 5\n"},
		{"cannot be found", "receive X 1\nadd 7 X 1\nremove 7 X\nplace 7\nship 7\ncancel 7\nshow 7\norder Bo\nadd 1 X 1\nremove 1 X\n",
			"error: no product X\n" + strings.Repeat("error: no order 7\n", 6) +
				"order 1\nerror: no product X\nerror: order 1 has no X\n"},
		{"placed", stocked + "place 1\nadd 1 X 1\nadd 1 PEN 1\nremove 1 X\nplace 1\n",
			"order 1\nerror: no product X\n" + strings.Repeat("error: order 1 is placed\n", 3)},
		{"shipped", stocked + "ship 1\nplace 1\nship 1\nship 1\nplace 1\ncancel 1\n",
			"order 1\nerror: order 1 is draft\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nerror: order 1 is shipped\nerror: order 1 is shipped\nerror: order 1 is shipped\n"},
		{"cancelled", stocked + "cancel 1\ncancel 1\nship 1\n",
			"order 1\nerror: order 1 is cancelled\nerror: order 1 is cancelled\n"},
		{"empty", "order Bo\nplace 1\n", "order 1\nerror: order 1 is empty\n"},
		{"not enough, the first added", stocked + "order Bo\nadd 2 PEN 5\nadd 2 APPLE 9\nplace 1\nplace 2\nstock\nremove 2 PEN\nplace 2\ncancel 1\nplace 2\n",
			"order 1\norder 2\norder 2 waits for PEN\nAPPLE 10 (2 reserved)\nPEN 5 (1 reserved)\nerror: order 2 is waiting\nerror: order 2 is waiting\norder 2 placed\nerror: order 2 is placed\n"},
		{"the largest numbers", "product A a 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\norders\n",
			"order 1\n1 Bo draft 19999979980000.02\n"},
		{"taxes and discounts, the example", taxed + "code SPRING 10%\nuse 1 SPRING\nplace 1\nshow 1\norders\n", `order 1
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
		{"a tax without a code, and one of nothing", "product A a 0.01 1%\nproduct B b 1.00\norder Bo\nadd 1 A 1\nadd 1 B 1\nshow 1\nproduct A a 0.01\nshow 1\n", `order 1
order 1 Bo: draft
  1 x A a 0.01 = 0.01
  1 x B b 1.00 = 1.00
net 1.01
tax 1% 0.00
total 1.01
order 1 Bo: draft
  1 x A a 0.01 = 0.01
  1 x B b 1.00 = 1.00
total 1.01
`},
		{"the tax is of each line, and half a cent goes up",
			"product A a 0.10 5%\nproduct B b 0.10 5%\norder Bo\nadd 1 A 1\nadd 1 B 1\nshow 1\nproduct A a 0.09 5%\norders\n", `order 1
order 1 Bo: draft
  1 x A a 0.10 = 0.10
  1 x B b 0.10 = 0.10
net 0.20
tax 5% 0.02
total 0.22
1 Bo draft 0.20
`},
		{"bulk, the largest reached", "product A a 5.00\nbulk A 10 3.00\nbulk A 5 4.00\nbulk A 10 3.50\norder Bo\nadd 1 A 4\norders\nadd 1 A 1\norders\nadd 1 A 4\norders\nadd 1 A 1\norders\nproduct A b 9.00\norders\n",
			"order 1\n1 Bo draft 20.00\n1 Bo draft 20.00\n1 Bo draft 36.00\n1 Bo draft 35.00\n1 Bo draft 35.00\n"},
		{"a percent is rounded in each line, half a cent up", stocked + "product APPLE a 0.05\nproduct PEN p 0.05\nadd 1 PEN 2\ncode C 10%\nuse 1 C\nshow 1\n", `order 1
order 1 Ana Paz: draft
  2 x APPLE a 0.05 = 0.10
  3 x PEN p 0.05 = 0.15
code C -0.03
net 0.22
total 0.22
`},
		{"an amount, in the order of the lines", taxed + "code C 16.00 PEN APPLE\nuse 1 C\nshow 1\n", `order 1
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code C -16.00
net 1.00
tax 10% 0.00
tax 21% 0.21
total 1.21
`},
		{"an amount, no more than the lines it is for", taxed + "code C 16.00 PEN\nuse 1 C\nshow 1\n", `order 1
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code C -2.00
net 15.00
tax 10% 1.50
tax 21% 0.00
total 16.50
`},
		{"a code for nothing in the order, another, and none", stocked + "product X x 1.00\ncode C 50% X\ncode D 100%\nuse 1 C\nshow 1\nuse 1 D\norders\nuse 1 none\nshow 1\n", `order 1
order 1 Ana Paz: draft
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
code C -0.00
net 5.00
total 5.00
1 Ana Paz draft 0.00
order 1 Ana Paz: draft
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
`},
		{"all of today in a draft, and of when it was placed after", stocked + "code C 1.00\nuse 1 C\norders\ncode C 50%\nbulk PEN 1 1.00\nproduct APPLE a 1.50 10%\norders\nplace 1\ncode C 100%\nbulk PEN 1 9.00\nproduct APPLE a 1.50 90%\norders\ncancel 1\norders\n",
			"order 1\n1 Ana Paz draft 4.00\n1 Ana Paz draft 2.15\n1 Ana Paz placed 2.15\n1 Ana Paz cancelled 2.15\n"},
		{"of when the draft was cancelled, with its code", stocked + "code C 1.00\nuse 1 C\ncancel 1\ncode C 2.00\norders\n",
			"order 1\n1 Ana Paz cancelled 4.00\n"},
		{"errors of bulk, code and use", stocked + "bulk X 1 1.00\ncode C 10% PEN Y X\nuse 7 C\nuse 7 none\nuse 1 C\nplace 1\nuse 1 C\ncode C 10%\nuse 1 C\nuse 1 none\n",
			"order 1\nerror: no product X\nerror: no product Y\nerror: no order 7\nerror: no order 7\nerror: no code C\nerror: no code C\nerror: order 1 is placed\nerror: order 1 is placed\n"},
		{"stock in each warehouse, by when they were made", spread + "product X x 1.00\nplace 1\nstock\n", `order 1
APPLE 13 (6 reserved)
  MAIN 4 (4 reserved)
  SOUTH 4 (2 reserved)
  NORTH 5
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
X 0
`},
		{"a line whole in the first warehouse that has it", spread + "remove 1 APPLE\nadd 1 APPLE 5\nplace 1\nship 1\n",
			"order 1\nparcel 1 from SOUTH: 1 PEN\nparcel 2 from NORTH: 5 APPLE\n"},
		{"in parts, skipping where there is none free", spread + "move APPLE 4 MAIN NORTH\nadd 1 APPLE 6\nplace 1\nship 1\nstock\n", `order 1
parcel 1 from SOUTH: 4 APPLE, 1 PEN
parcel 2 from NORTH: 8 APPLE
APPLE 1
  NORTH 1
PEN 0
`},
		{"not enough in all of them", spread + "add 1 APPLE 8\nplace 1\nstock\n",
			"order 1\norder 1 waits for APPLE\nAPPLE 13\n  MAIN 4\n  SOUTH 4\n  NORTH 5\nPEN 1\n  SOUTH 1\n"},
		{"sent in parts", spread + "place 1\nship 1 NORTH\nship 1 SOUTH\nship 1 SOUTH\norders sending\nshow 1\nship 1\nship 1 MAIN\nshow 1\n", `order 1
error: order 1 has nothing in NORTH
parcel 1 from SOUTH: 2 APPLE, 1 PEN
error: order 1 has nothing in SOUTH
1 Ana Paz sending 10.67
order 1 Ana Paz: sending
  6 x APPLE Red apple 1.25 = 7.50
  1 x PEN Blue pen 2.00 = 2.00
net 9.50
tax 10% 0.75
tax 21% 0.42
total 10.67
parcel 1 from SOUTH: 2 APPLE, 1 PEN
parcel 2 from MAIN: 4 APPLE
error: order 1 is shipped
order 1 Ana Paz: shipped
  6 x APPLE Red apple 1.25 = 7.50
  1 x PEN Blue pen 2.00 = 2.00
net 9.50
tax 10% 0.75
tax 21% 0.42
total 10.67
parcel 1 from SOUTH: 2 APPLE, 1 PEN
parcel 2 from MAIN: 4 APPLE
`},
		{"cancelled when a part has left, with the prices, the code and the taxes of when it was placed",
			spread + "code C 6.00 APPLE\nuse 1 C\nplace 1\nship 1 MAIN\ncode C 50%\nproduct APPLE a 9.00\nbulk APPLE 1 8.00\nshow 1\ncancel 1\nshow 1\nstock\ncancel 1\nship 1\n", `order 1
parcel 1 from MAIN: 4 APPLE
order 1 Ana Paz: sending
  6 x APPLE Red apple 1.25 = 7.50
  1 x PEN Blue pen 2.00 = 2.00
code C -6.00
net 3.50
tax 10% 0.15
tax 21% 0.42
total 4.07
parcel 1 from MAIN: 4 APPLE
order 1 Ana Paz: shipped
  4 x APPLE Red apple 1.25 = 5.00
code C -5.00
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from MAIN: 4 APPLE
APPLE 9
  SOUTH 4
  NORTH 5
PEN 1
  SOUTH 1
error: order 1 is shipped
error: order 1 is shipped
`},
		{"a sending order takes no changes", spread + "code C 1%\nplace 1\nship 1 MAIN\nadd 1 PEN 1\nremove 1 PEN\nuse 1 C\nplace 1\n",
			"order 1\nparcel 1 from MAIN: 4 APPLE\n" + strings.Repeat("error: order 1 is sending\n", 4)},
		{"what is reserved does not move", spread + "place 1\nmove APPLE 1 MAIN SOUTH\nmove APPLE 3 SOUTH MAIN\nmove APPLE 2 SOUTH MAIN\nmove APPLE 5 NORTH NORTH\nmove APPLE 6 NORTH NORTH\nstock\n", `order 1
error: not enough APPLE in MAIN
error: not enough APPLE in SOUTH
error: not enough APPLE in NORTH
APPLE 13 (6 reserved)
  MAIN 6 (4 reserved)
  SOUTH 2 (2 reserved)
  NORTH 5
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
`},
		{"errors of warehouses", stocked + "warehouse MAIN\nwarehouse S\nwarehouse S\nreceive X 1 Y\nreceive PEN 1 Y\nmove X 1 Y Z\nmove PEN 1 Y Z\nmove PEN 99 MAIN Z\nship 7 Y\nship 1 Y\nship 1 S\n", `order 1
error: warehouse MAIN exists
error: warehouse S exists
error: no product X
error: no warehouse Y
error: no product X
error: no warehouse Y
error: no warehouse Z
error: no order 7
error: no warehouse Y
error: order 1 is draft
`},
		{"returns, with the discount and the tax, until all has come back",
			"product A a 1.00 10%\nproduct B b 1.00\nwarehouse S\nreceive A 3\nreceive B 1\norder Bo\nadd 1 B 1\nadd 1 A 3\ncode C 0.25 A\nuse 1 C\nplace 1\nship 1\n" +
				"return 1 A 1\nreturn 1 A 1 S\nreturn 1 B 1\nshow 1\nreturn 1 A 1 S\nstock\nreturn 1 A 1\nshow 1\nbalance Bo\n", `order 1
parcel 1 from MAIN: 1 B, 3 A
refund 1.01
refund 1.01
refund 1.00
order 1 Bo: shipped
  1 x B b 1.00 = 1.00
  3 x A a 1.00 = 3.00
code C -0.25
net 3.75
tax 10% 0.28
total 4.03
parcel 1 from MAIN: 1 B, 3 A
returned 1 B 1.00
returned 2 A 2.02
refund 1.01
A 3
  MAIN 1
  S 2
B 1
  MAIN 1
error: not enough A was sent
order 1 Bo: shipped
  1 x B b 1.00 = 1.00
  3 x A a 1.00 = 3.00
code C -0.25
net 3.75
tax 10% 0.28
total 4.03
parcel 1 from MAIN: 1 B, 3 A
returned 1 B 1.00
returned 3 A 3.03
Bo owes nothing
`},
		{"half a cent of a refund goes up, and the next gives less", "product A a 0.05\nbulk A 2 0.01\nproduct B b 0.01\nreceive A 2\norder Bo\nadd 1 A 2\ncode C 0.01\nuse 1 C\nplace 1\nship 1\nreturn 1 A 1\nreturn 1 A 1\n",
			"order 1\nparcel 1 from MAIN: 2 A\nrefund 0.01\nrefund 0.00\n"},
		{"the largest refund", "product A a 9999999.99 100%\n" + strings.Repeat("receive A 999999\n", 9) + "order Bo\n" + strings.Repeat("add 1 A 999999\n", 9) + "place 1\nship 1\nreturn 1 A 999999\n",
			"order 1\nparcel 1 from MAIN: 8999991 A\nrefund 19999979980000.02\n"},
		{"errors of return", spread + "return 7 X 1 Z\nreturn 1 X 1 Z\nreturn 1 X 1\nplace 1\nreturn 1 X 1\nship 1 MAIN\nreturn 1 X 1\nreturn 1 PEN 1\nreturn 1 APPLE 5\nreturn 1 APPLE 4\ncancel 1\nship 1\ncancel 1\norder Bo\ncancel 2\nreturn 2 X 1\n", `order 1
error: no order 7
error: no warehouse Z
error: order 1 is draft
error: order 1 is placed
parcel 1 from MAIN: 4 APPLE
error: order 1 has no X
error: not enough PEN was sent
error: not enough APPLE was sent
refund 5.50
error: order 1 has returns
parcel 2 from SOUTH: 2 APPLE, 1 PEN
error: order 1 is shipped
order 2
error: order 2 is cancelled
`},
		{"returns after a cancel, of what was left in the order", spread + "place 1\nship 1 MAIN\ncancel 1\nreturn 1 PEN 1\nreturn 1 APPLE 1 NORTH\nbalance \"Ana Paz\"\n", `order 1
parcel 1 from MAIN: 4 APPLE
error: order 1 has no PEN
refund 1.38
Ana Paz owes 4.12
`},
		{"accounts", "customers\n" + stocked + "balance \"Ana Paz\"\nplace 1\nbalance \"Ana Paz\"\norder Bo\norder \"Ana Paz\"\nadd 3 PEN 1\norder Al\norder al\n" +
			"pay \"Ana Paz\" 1.00\npay Bo 2.00\ncustomers\nplace 3\nbalance \"Ana Paz\"\ncancel 1\ncustomers\nship 3\npay \"Ana Paz\" 1.00\nbalance \"Ana Paz\"\nreturn 3 PEN 1\nbalance \"Ana Paz\"\n", `order 1
Ana Paz owes nothing
Ana Paz owes 5.00
order 2
order 3
order 4
order 5
Al owes nothing
Ana Paz owes 4.00
Bo is owed 2.00
al owes nothing
Ana Paz owes 6.00
Al owes nothing
Ana Paz owes 1.00
Bo is owed 2.00
al owes nothing
parcel 1 from MAIN: 1 PEN
Ana Paz owes nothing
refund 2.00
Ana Paz is owed 2.00
`},
		{"limits", stocked + "limit \"Ana Paz\" 4.99\nplace 1\nstock\norders\nlimit \"Ana Paz\" 5.00\nplace 1\norder \"Ana Paz\"\nadd 2 PEN 1\nplace 2\npay \"Ana Paz\" 2.00\nplace 2\n" +
			"limit \"Ana Paz\" 0.00\norder \"Ana Paz\"\nadd 3 PEN 1\nplace 3\nlimit \"Ana Paz\" none\nplace 3\nbalance \"Ana Paz\"\n", `order 1
error: Ana Paz would owe 5.00, over 4.99
APPLE 10
PEN 5
1 Ana Paz draft 5.00
order 2
error: Ana Paz would owe 7.00, over 5.00
order 3
error: Ana Paz would owe 7.00, over 0.00
Ana Paz owes 7.00
`},
		{"errors of accounts", "pay Bo 1.00\nbalance Bo\nlimit Bo 1.00\nlimit \"Bo B\" none\n",
			strings.Repeat("error: no customer Bo\n", 3) + "error: no customer Bo B\n"},
		{"by the kilo", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 7.250
receive APPLE 2.75 SOUTH
receive PEN 2.0
order "Ana Paz"
add 1 APPLE 1.00
add 1 APPLE 0.25
add 1 PEN 2
place 1
ship 1
return 1 APPLE 0.5
order Bo
add 2 APPLE 2
place 2
show 1
stock
move APPLE 0.125 SOUTH MAIN
receive APPLE 0.375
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
PEN 0
APPLE 9.625 kg (2 kg reserved)
  MAIN 7 kg (2 kg reserved)
  SOUTH 2.625 kg
PEN 0
`},
		{"bulk by the kilo, the tax, the code, and refunds until all is back", "product A a 1.99 10% kg\nstock\nbulk A 2.5 1.01\nreceive A 3\ncode C 50%\norder Bo\nadd 1 A 2.499\nuse 1 C\nshow 1\nadd 1 A 0.001\nplace 1\nship 1\nshow 1\nreturn 1 A 0.001\nreturn 1 A 1.249\nreturn 1 A 1.25\nreturn 1 A 0.001\n", `A 0 kg
order 1
order 1 Bo: draft
  2.499 kg x A a 1.99 = 4.97
code C -2.49
net 2.48
tax 10% 0.25
total 2.73
parcel 1 from MAIN: 2.5 kg A
order 1 Bo: shipped
  2.5 kg x A a 1.01 = 2.53
code C -1.27
net 1.26
tax 10% 0.13
total 1.39
parcel 1 from MAIN: 2.5 kg A
refund 0.00
refund 0.70
refund 0.69
error: not enough A was sent
`},
		{"sold as it was", "product A a 1.00 5% kg\nproduct B b 1.00\nproduct A x 2.00\nproduct B x 2.00 kg\norder Bo\nadd 1 A 1\nadd 1 B 1\nshow 1\nproduct A x 2.00 kg\norders\n", `error: A is sold by the kilo
error: B is sold by the unit
order 1
order 1 Bo: draft
  1 kg x A a 1.00 = 1.00
  1 x B b 1.00 = 1.00
net 2.00
tax 5% 0.05
total 2.05
1 Bo draft 3.00
`},
		{"only whole units, and when it is said", stocked + "bulk X 1.5 1.00\nbulk PEN 1.5 1.00\nreceive X 1.5\nreceive PEN 1.5 S\nreceive PEN 1.5\nmove PEN 99.5 MAIN S\nmove PEN 99.5 MAIN MAIN\n" +
			"add 7 PEN 1.5\nadd 1 X 1.5\nadd 1 PEN 1.5\nreturn 1 PEN 1.5\nplace 1\nadd 1 PEN 1.5\nadd 1 PEN 1.0\nship 1\nreturn 1 PEN 9.5 S\nreturn 1 X 9.5\nreturn 1 PEN 9.5\nstock\n", `order 1
error: no product X
error: PEN is sold by the unit
error: no product X
error: no warehouse S
error: PEN is sold by the unit
error: no warehouse S
error: PEN is sold by the unit
error: no order 7
error: no product X
error: PEN is sold by the unit
error: order 1 is draft
error: PEN is sold by the unit
error: order 1 is placed
parcel 1 from MAIN: 2 APPLE, 1 PEN
error: no warehouse S
error: order 1 has no X
error: PEN is sold by the unit
APPLE 8
PEN 4
`},
		{"the largest refund by the kilo", "product A a 9999999.99 100% kg\n" + strings.Repeat("receive A 999999.999\n", 9) + "order Bo\n" + strings.Repeat("add 1 A 999999.999\n", 9) + "place 1\nship 1\nreturn 1 A 999999.999\n",
			"order 1\nparcel 1 from MAIN: 8999999.991 kg A\nrefund 19999999960000.00\n"},
		{"an order that waits, at the prices of when it began", stocked + "add 1 APPLE 10\nplace 1\nproduct APPLE a 9.00\nstock\nshow 1\norders waiting\nbalance \"Ana Paz\"\n" +
			"add 1 PEN 1\nremove 1 PEN\nuse 1 none\nplace 1\nship 1\nreturn 1 PEN 1\nreceive APPLE 1\nreceive APPLE 1\nshow 1\nbalance \"Ana Paz\"\n", `order 1
order 1 waits for APPLE
APPLE 10
PEN 5
order 1 Ana Paz: waiting
  12 x APPLE Red apple 1.50 = 18.00
  1 x PEN Blue pen 2.00 = 2.00
total 20.00
1 Ana Paz waiting 20.00
Ana Paz owes 20.00
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
order 1 placed
order 1 Ana Paz: placed
  12 x APPLE Red apple 1.50 = 18.00
  1 x PEN Blue pen 2.00 = 2.00
total 20.00
Ana Paz owes 20.00
`},
		{"from the one that began to wait first, with others going on waiting", "product A a 1.00\nproduct B b 1.00\norder Al\norder Bo\norder Cy\norder Di\n" +
			"add 1 A 2\nadd 2 A 5\nadd 3 A 1\nadd 4 B 1\nadd 4 A 1\nplace 3\nplace 4\nplace 2\nplace 1\nreceive A 4\norders waiting\nreceive B 1\nship 3\nreceive A 1\nreturn 3 A 1\ncancel 1\ncancel 4\ncancel 2\norders\n", `order 1
order 2
order 3
order 4
order 3 waits for A
order 4 waits for B
order 2 waits for A
order 1 waits for A
order 3 placed
order 1 placed
2 Bo waiting 5.00
4 Di waiting 2.00
order 4 placed
parcel 1 from MAIN: 1 A
refund 1.00
order 2 placed
1 Al cancelled 2.00
2 Bo cancelled 5.00
3 Cy shipped 1.00
4 Di cancelled 2.00
`},
		{"a return is written before what it places", "product A a 1.00\nreceive A 1\norder Al\nadd 1 A 1\nplace 1\nship 1\norder Bo\nadd 2 A 1\nplace 2\nreturn 1 A 1\n",
			"order 1\nparcel 1 from MAIN: 1 A\norder 2\norder 2 waits for A\nrefund 1.00\norder 2 placed\n"},
		{"cancelled while it waits", "product A a 1.00\norder Al\nadd 1 A 1\nplace 1\ncancel 1\nproduct A a 2.00\nreceive A 1\nstock\norders\nbalance Al\ncancel 1\n",
			"order 1\norder 1 waits for A\nA 1\n1 Al cancelled 1.00\nAl owes nothing\nerror: order 1 is cancelled\n"},
		{"the limit is before the wait, and counts what waits", "product A a 1.00\norder Al\norder Al\nadd 1 A 2\nadd 2 A 1\nlimit Al 1.99\nplace 1\norders\nlimit Al 2.00\nplace 1\nplace 2\nlimit Al 0.00\nreceive A 2\n", `order 1
order 2
error: Al would owe 2.00, over 1.99
1 Al draft 2.00
2 Al draft 1.00
order 1 waits for A
error: Al would owe 3.00, over 2.00
order 1 placed
`},
		{"a long line", "order " + strings.Repeat("x", 200000) + "\n", "order 1\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestReadCommand(t *testing.T) {
	for _, line := range []string{
		`product T-SHIRT2 x 0.05`, `product A- " " 1200.00`, `product A "#" 9999999.99`, `product A 'x' 1.00`,
		`receive A 999999`, `order #1`, `order "a  b"  `, `orders cancelled`,
		`product A x 1.00 0%`, `product A x 1.00 7%`, `product A x 1.00 100%`, `bulk A 1 0.01`, `code A-1 1%`, `code A 100% A B A`,
		`code A 0.01 B`, `use 1 A`, `use 1 none`,
		`warehouse SOUTH-2`, `receive A 1 MAIN`, `move A 1 B C`, `ship 1`, `ship 1 MAIN`, `orders sending`,
		`return 1 A 1`, `return 1 A 1 B`, `pay "Ana Paz" 0.01`, `balance Ana`, `customers`, `limit Ana 0.00`, `limit none none`,
		`product A x 1.00 kg`, `product A x 1.00 10% kg`, `product A kg 1.00`, `receive A 0.5`, `receive A 0.001`, `receive A 999999.999`,
		`add 1 A 1.50`, `move A 2.5 B C`, `bulk A 0.125 1.00`, `return 1 A 3.0`, `orders waiting`,
	} {
		if _, ok := readCommand(line); !ok {
			t.Errorf("%s: is a command", line)
		}
	}
	for _, line := range []string{
		`shelve`, `Stock`, `stock x`, `"stock"`, "stock\t",
		`product A x`, `product A x 0.00`, `product A x 00.05`, `product A x 01.00`, `product A x 1.5`, `product A x 1`,
		`product A x .50`, `product A x 10000000.00`, `product A x -1.00`, `product A x "1.00"`, `product A x 1.00 y`,
		`product a x 1.00`, `product 1A x 1.00`, `product -A x 1.00`, `product "A" x 1.00`, `product A "" 1.00`,
		`product A "x"y 1.00`, `product A x"y" 1.00`, `product A "x 1.00`, `product A "x""y" 1.00`, `product A Blue pen 1.00`,
		`receive A 0`, `receive A 01`, `receive A 1000000`, `receive A +1`, `receive A`,
		`order`, `order Ana Paz`, `order "`, `add 1 A`, `add 0 A 1`, `add 1 A 1 1`, `add 1 "A" 1`, `remove 1`, `remove 1 a`,
		`place`, `place x`, `place 1 1`, `ship 1.0`, `cancel -1`, `show "1"`, `orders lost`, `orders Placed`,
		`orders draft placed`, `orders "draft"`,
		`product A x 1.00 00%`, `product A x 1.00 07%`, `product A x 1.00 101%`, `product A x 1.00 7`, `product A x 1.00 %`,
		`product A x 1.00 "7%"`, `product A x 1.00 1.5%`, `product A x 1.00 7% 7%`, `product A x 0.00 7%`,
		`bulk A 1`, `bulk A 0 1.00`, `bulk A 1 0.00`, `bulk A 1 10%`, `bulk A 1 1.00 1`,
		`code A`, `code a 1%`, `code A 0%`, `code A 0.00`, `code A 101%`, `code A 5`, `code A 1% b`, `code A 1% "B"`, `code none 1%`,
		`code A "1%"`, `use 1`, `use 1 a`, `use 1 "none"`, `use 1 None`, `use 1 none A`, `use A`, `use 1 A B`,
		`warehouse`, `warehouse south`, `warehouse "SOUTH"`, `warehouse A B`, `receive A 1 b`, `receive A 1 "B"`, `receive A 1 B C`,
		`move A 1 B`, `move A 0 B C`, `move A 1 B c`, `move A 1 B C D`, `ship 1 a`, `ship 1 A B`, `ship A`, `ship 1 "A"`,
		`return 1 A`, `return 1 A 0`, `return 1 a 1`, `return 1 A 1 b`, `return 1 A 1 B C`, `return A 1`,
		`pay Ana`, `pay Ana 0.00`, `pay Ana 1`, `pay Ana Paz 1.00`, `pay Ana 1.00 1.00`, `pay Ana none`,
		`balance`, `balance Ana Paz`, `customers Ana`, `limit Ana`, `limit Ana 1`, `limit Ana "none"`, `limit Ana None`, `limit Ana 1.00 none`,
		`product A x 1.00 kg 10%`, `product A x 1.00 "kg"`, `product A x 1.00 10% "kg"`, `product A x 1.00 Kg`, `product A x 1.00 kg kg`,
		`product A x 1.00 10% 5`, `product A x 0.00 kg`, `product A x kg`,
		`receive A 0.0`, `receive A 0.000`, `receive A .5`, `receive A 1.`, `receive A 1.0000`, `receive A 00.5`, `receive A 01.5`,
		`receive A 1000000.5`, `receive A 1.5.5`, `receive A 1,5`, `receive A 1.5 kg`, `receive A -0.5`, `receive A "1.5"`, `place 1.0`, `add 1.0 A 1`,
	} {
		if c, ok := readCommand(line); ok {
			t.Errorf("%s: is not a command, and it reads %#v", line, c)
		}
	}
}

// opening is how each random script starts, so that its orders have what to place, send and return.
const opening = `product A a 1.15 10%
product B b 0.35 21%
product C c 2.00 kg
product D d 0.05 10%
warehouse S
receive A 8
receive B 4
receive B 8 S
receive C 8.75 S
receive D 9
order Al
order Bo
order Al
add 1 A 3
add 1 B 6
add 2 C 2.125
add 2 D 3
add 3 B 2
`

// randomLine is any command. C is sold by the kilo, and at times it is asked for as if it was not, or another as if it was.
func randomLine() string {
	sku := func() string { return string(rune('A' + rand.Intn(4))) }
	n := func() int { return 1 + rand.Intn(6) }
	often := func(yes bool) bool { return yes != (rand.Intn(10) == 0) }
	some := func() string { // a SKU and how much of it
		if sku := sku(); often(sku == "C") {
			return fmt.Sprintf("%s %d.%d", sku, rand.Intn(5), 1+rand.Intn(999))
		} else {
			return fmt.Sprintf("%s %d", sku, n())
		}
	}
	product := func(price string) string {
		sku, unit := sku(), ""
		if often(sku == "C") {
			unit = " kg"
		}
		return fmt.Sprintf("product %s n%d %s%s", sku, n(), price, unit)
	}
	order := func() int { return 1 + rand.Intn(4) }
	warehouse := func() string { return []string{"MAIN", "S", "T"}[rand.Intn(3)] }
	customer := func() string { return []string{"Al", "Bo"}[rand.Intn(2)] }
	switch rand.Intn(28) {
	case 0:
		return product(fmt.Sprintf("%d.00", n()))
	case 1:
		return "receive " + some()
	case 2:
		return "order " + customer()
	case 3, 4:
		return fmt.Sprintf("add %d %s", order(), some())
	case 5:
		return fmt.Sprintf("remove %d %s", order(), sku())
	case 6:
		return fmt.Sprintf("place %d", order())
	case 7:
		return fmt.Sprintf("ship %d", order())
	case 8:
		return product(fmt.Sprintf("0.%d5 %d%%", n(), n()))
	case 9:
		return fmt.Sprintf("bulk %s 0.%d3", some(), n())
	case 10:
		return fmt.Sprintf("code %s %d%% %s", sku(), 10*n(), sku())
	case 11:
		return fmt.Sprintf("code %s %d.00", sku(), n())
	case 12:
		return fmt.Sprintf("use %d %s", order(), sku())
	case 13:
		return "warehouse " + warehouse()
	case 14, 15:
		return fmt.Sprintf("receive %s %s", some(), warehouse())
	case 16:
		return fmt.Sprintf("move %s %s %s", some(), warehouse(), warehouse())
	case 17, 18:
		return fmt.Sprintf("ship %d %s", order(), warehouse())
	case 19, 20, 21:
		return fmt.Sprintf("return %d %s %s", order(), some(), warehouse())
	case 22:
		return fmt.Sprintf("pay %s %d.50", customer(), n())
	case 23:
		return fmt.Sprintf("limit %s %d.00", customer(), 5*n())
	case 24:
		return fmt.Sprintf("limit %s none", customer())
	case 25, 26:
		return fmt.Sprintf("place %d", order())
	default:
		return fmt.Sprintf("cancel %d", order())
	}
}

// all is everything that the shop shows.
func all(s *Shop) string {
	var out strings.Builder
	out.WriteString(s.stock() + s.balances())
	for _, o := range s.orders {
		out.WriteString(o.details())
	}
	return out.String()
}

// With random commands: what is reserved in each warehouse is what the orders have there, and there is that much; what
// arrived is there or in a parcel; what an order has is in its parcels or still to send; an error changes nothing; an order
// that is not a draft keeps its bill, unless it is cancelled while sending; what each bill says adds up; what was given back
// is the part of what was paid; what is placed is within the limit; and an order waits only while there is not enough.
func TestAlwaysHolds(t *testing.T) {
	for range 300 {
		s, script, arrived := New(), "", map[string]Qty{}
		lines := strings.Split(strings.TrimSpace(opening), "\n")
		for range 80 {
			lines = append(lines, randomLine())
		}
		for _, line := range lines {
			script += line + "\n"
			before, agreed := all(s), map[*order]string{}
			for _, o := range s.orders {
				if o.state != Draft && !(o.state == Sending && line == fmt.Sprintf("cancel %d", o.number)) {
					agreed[o] = o.bill().String()
				}
			}
			if _, err := s.Do(line); err != nil {
				if all(s) != before {
					t.Fatalf("%v, and it changed:\n%s", err, script)
				}
			} else if c, _ := readCommand(line); c != nil {
				switch c := c.(type) {
				case Receive:
					arrived[c.SKU] += c.Qty
				case Place:
					if k := s.orders[c.Order-1].customer; k.limit != nil && k.owes() > *k.limit {
						t.Fatalf("%s owes %v, over %v:\n%s", k.name, k.owes(), *k.limit, script)
					}
				}
			}
			for o, bill := range agreed {
				if o.bill().String() != bill {
					t.Fatalf("the bill of %d was\n%v, and is\n%v:\n%s", o.number, bill, o.bill(), script)
				}
			}
			for _, o := range s.orders {
				b, costs, totals := o.bill(), Money(0), Money(0)
				for i, l := range b.lines {
					costs += l.cost()
					totals += l.total()
					back := o.lines[i]
					if want := (2*l.total()*Money(back.returned) + Money(l.qty)) / Money(2*l.qty); back.refunded != want {
						t.Fatalf("order %d: %v given back for %d %s, and not %v:\n%s", o.number, back.refunded, back.returned, l.sku, want, script)
					}
				}
				if b.total() != totals || b.net != costs-b.taken || b.net < 0 || b.taken < 0 || b.total() < b.net {
					t.Fatalf("the bill of %d does not add up:\n%v:\n%s", o.number, b, script)
				}
			}
			checkStock(t, s, arrived, script)
			checkWaiting(t, s, script)
		}
	}
}

func checkWaiting(t *testing.T, s *Shop, script string) {
	t.Helper()
	for _, o := range s.orders {
		if (o.state == Waiting) != slices.Contains(s.waiting, o) {
			t.Fatalf("order %d is %v, and of those that wait there are %d:\n%s", o.number, o.state, len(s.waiting), script)
		}
		if _, lacking := s.allocateAll(o); o.state == Waiting && lacking == nil {
			t.Fatalf("order %d waits, and there is enough:\n%s", o.number, script)
		}
	}
}

func checkStock(t *testing.T, s *Shop, arrived map[string]Qty, script string) {
	t.Helper()
	type place struct {
		warehouse *warehouse
		product   *product
	}
	reserved, sent, returned := map[place]Qty{}, map[string]Qty{}, map[string]Qty{}
	for _, o := range s.orders {
		left := map[string]Qty{}
		for _, p := range o.parcels {
			for _, i := range p.items {
				left[i.sku] += i.qty
				sent[i.sku] += i.qty
			}
		}
		anySent, anyUnsent := len(o.parcels) > 0, false
		for i, l := range o.lines {
			returned[l.product.sku] += l.returned
			if l.returned > left[l.product.sku] {
				t.Fatalf("order %d: %d %s sent, and %d returned:\n%s", o.number, left[l.product.sku], l.product.sku, l.returned, script)
			}
			for _, r := range l.reserved {
				reserved[place{r.from, l.product}] += r.qty
				anyUnsent = true
			}
			if ordered := o.state == Placed || o.state == Sending || o.state == Shipped; ordered && l.qty != left[l.product.sku]+l.unsent() {
				t.Fatalf("order %d, %v, has %d %s, and %d sent:\n%s", o.number, o.state, l.qty, l.product.sku, left[l.product.sku], script)
			}
			if b := o.bill().lines[i]; b.sku != l.product.sku || b.qty != l.qty {
				t.Fatalf("order %d has %d %s, and its bill %v:\n%s", o.number, l.qty, l.product.sku, b, script)
			}
		}
		if anySent != (o.state == Sending || o.state == Shipped) || anyUnsent != (o.state == Placed || o.state == Sending) {
			t.Fatalf("order %d is %v, sent %v, to send %v:\n%s", o.number, o.state, anySent, anyUnsent, script)
		}
	}
	for sku, p := range s.products {
		units := Qty(0)
		for _, w := range s.warehouses {
			here := w.shelves[p]
			units += here.units
			if here.reserved != reserved[place{w, p}] || here.free() < 0 {
				t.Fatalf("%s in %s: %v, and orders have %d:\n%s", sku, w.name, here, reserved[place{w, p}], script)
			}
		}
		if units != arrived[sku]-sent[sku]+returned[sku] {
			t.Fatalf("%s: %d arrived, %d sent, %d returned, and there are %d:\n%s", sku, arrived[sku], sent[sku], returned[sku], units, script)
		}
	}
}
