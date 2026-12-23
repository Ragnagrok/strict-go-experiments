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

const twoProducts = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
`

const taxed = `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 20
receive PEN 20
`

const warehouses = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 6
receive PEN 1 MAIN
receive PEN 2 SOUTH
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blanks and comments", "\n   \n# \"stock\n  #x\n", ""},
		{"the example", twoProducts + `receive PEN 1
order "Ana Paz"
order Bo
add 1 APPLE 2
add 1 PEN 1
place 1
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
		{"stock goes by the code of each character",
			"product B x 1.00\nproduct A1 x 1.00\nproduct A-B x 1.00\nproduct A x 1.00\nproduct AA x 1.00\nstock\n",
			"A 0\nA-B 0\nA1 0\nAA 0\nB 0\n"},
		{"a new name and price keep the stock", twoProducts + "product APPLE Apple 3.00\nstock\n", "APPLE 10\nPEN 0\n"},
		{"lines add up, and one removed comes back last",
			twoProducts + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 APPLE 2\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  3 x APPLE Red apple 1.50 = 4.50\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 6.50\n" +
				"order 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 3.50\n"},
		{"ship", twoProducts + "order Bo\nadd 1 APPLE 4\nplace 1\nship 1\nstock\norders\n",
			"order 1\nparcel 1 from MAIN: 4 APPLE\nAPPLE 6\nPEN 0\n1 Bo shipped 6.00\n"},
		{"cancel frees what is reserved", twoProducts + "order Bo\nadd 1 APPLE 10\nplace 1\ncancel 1\nstock\norders cancelled\n",
			"order 1\nAPPLE 10\nPEN 0\n1 Bo cancelled 15.00\n"},
		{"a draft follows the prices, and what is placed or cancelled does not",
			twoProducts + "order A\norder B\norder C\norder D\nadd 1 APPLE 1\nadd 2 APPLE 1\nadd 3 APPLE 1\nadd 4 APPLE 1\n" +
				"product APPLE Apple 2.00\nplace 2\ncancel 3\nplace 4\nproduct APPLE Pear 3.00\ncancel 4\norders\nshow 1\nshow 3\n",
			"order 1\norder 2\norder 3\norder 4\n1 A draft 3.00\n2 B placed 2.00\n3 C cancelled 2.00\n4 D cancelled 2.00\n" +
				"order 1 A: draft\n  1 x APPLE Pear 3.00 = 3.00\ntotal 3.00\n" +
				"order 3 C: cancelled\n  1 x APPLE Apple 2.00 = 2.00\ntotal 2.00\n"},
		{"no product, no order", "receive X 1\nadd 7 X 1\nremove 7 X\nplace 7\nship 7\ncancel 7\nshow 7\norder Bo\nadd 1 X 1\nremove 1 X\n",
			"error: no product X\n" + strings.Repeat("error: no order 7\n", 6) + "order 1\nerror: no product X\nerror: order 1 has no X\n"},
		{"not in that state", twoProducts + "order Bo\nplace 1\nship 1\nadd 1 APPLE 1\nplace 1\nadd 1 NONE 1\nadd 1 PEN 1\n" +
			"remove 1 NONE\nplace 1\nship 1\nship 1\ncancel 1\norder Cy\ncancel 2\ncancel 2\nplace 2\n",
			"order 1\nerror: order 1 is empty\nerror: order 1 is draft\nerror: no product NONE\nerror: order 1 is placed\n" +
				"error: order 1 is placed\nerror: order 1 is placed\nparcel 1 from MAIN: 1 APPLE\nerror: order 1 is shipped\nerror: order 1 is shipped\n" +
				"order 2\nerror: order 2 is cancelled\nerror: order 2 is cancelled\n"},
		{"not enough, and nothing is reserved", twoProducts + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nplace 1\nstock\n" +
			"order Cy\nadd 2 APPLE 10\nplace 2\nplace 1\n",
			"order 1\norder 1 waits for PEN\nAPPLE 10\nPEN 0\norder 2\nerror: order 1 is waiting\n"},
		{"the example of the taxes", taxed + "bulk APPLE 12 1.25\ncode SPRING 10%\norder \"Ana Paz\"\nadd 1 APPLE 12\nadd 1 PEN 1\n" +
			"use 1 SPRING\nplace 1\nshow 1\norders\n",
			`order 1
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
		{"a tax without a code, and the product loses it", taxed + "order Bo\nadd 1 PEN 1\nshow 1\nproduct PEN Pen 2.00\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\nnet 2.00\ntax 21% 0.42\ntotal 2.42\n" +
				"order 1 Bo: draft\n  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n"},
		{"the largest bulk that is reached, that stays with a new price",
			"product A x 5.00\nbulk A 10 3.00\nbulk A 5 4.50\nbulk A 5 4.00\norder Bo\nadd 1 A 4\norders\nadd 1 A 1\norders\n" +
				"add 1 A 5\norders\nproduct A x 6.00\norders\nremove 1 A\nadd 1 A 1\norders\nbulk A 1 7.00\norders\n",
			"order 1\n1 Bo draft 20.00\n1 Bo draft 20.00\n1 Bo draft 30.00\n1 Bo draft 30.00\n1 Bo draft 6.00\n1 Bo draft 7.00\n"},
		{"an amount is used up line by line, only on those that it is for",
			"product A x 1.00 10%\nproduct B x 2.00\nproduct C x 3.00 21%\ncode FIVE 3.50 C A\norder Bo\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\n" +
				"use 1 FIVE\nshow 1\ncode FIVE 9999999.99\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A x 1.00 = 1.00\n  1 x B x 2.00 = 2.00\n  1 x C x 3.00 = 3.00\n" +
				"code FIVE -3.50\nnet 2.50\ntax 10% 0.00\ntax 21% 0.11\ntotal 2.61\n" +
				"order 1 Bo: draft\n  1 x A x 1.00 = 1.00\n  1 x B x 2.00 = 2.00\n  1 x C x 3.00 = 3.00\n" +
				"code FIVE -6.00\nnet 0.00\ntax 10% 0.00\ntax 21% 0.00\ntotal 0.00\n"},
		{"a percent and a tax are rounded in each line",
			"product A x 0.05 10%\nproduct B x 0.05 10%\norder Bo\nadd 1 A 1\nadd 1 B 1\norders\ncode TEN 10%\nuse 1 TEN\nshow 1\n",
			"order 1\n1 Bo draft 0.12\norder 1 Bo: draft\n  1 x A x 0.05 = 0.05\n  1 x B x 0.05 = 0.05\n" +
				"code TEN -0.02\nnet 0.08\ntax 10% 0.00\ntotal 0.08\n"},
		{"a code that takes nothing, another and none",
			twoProducts + "code P 50% PEN\ncode Q 50%\norder Bo\nadd 1 APPLE 1\nuse 1 P\nshow 1\nuse 1 Q\norders\nuse 1 none\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x APPLE Red apple 1.50 = 1.50\ncode P -0.00\nnet 1.50\ntotal 1.50\n1 Bo draft 0.75\n" +
				"order 1 Bo: draft\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 1.50\n"},
		{"all is of today in a draft, and of its moment after that",
			"product A x 10.00 10%\nreceive A 9\ncode C 1.00\n" +
				strings.Repeat("order Bo\n", 3) + "add 1 A 2\nadd 2 A 2\nadd 3 A 2\nuse 1 C\nuse 2 C\nuse 3 C\nplace 2\ncancel 3\n" +
				"product A y 20.00 50%\nbulk A 2 15.00\ncode C 10%\norders\nship 2\nshow 2\n",
			"order 1\norder 2\norder 3\n1 Bo draft 40.50\n2 Bo placed 20.90\n3 Bo cancelled 20.90\nparcel 1 from MAIN: 2 A\n" +
				"order 2 Bo: shipped\n  2 x A x 10.00 = 20.00\ncode C -1.00\nnet 19.00\ntax 10% 1.90\ntotal 20.90\nparcel 1 from MAIN: 2 A\n"},
		{"what is wrong with bulk, code and use",
			twoProducts + "bulk X 1 1.00\ncode C 1% PEN Y X\nuse 1 C\norder Bo\nuse 1 C\nuse 1 none\nuse 2 none\ncode C 1%\n" +
				"add 1 APPLE 1\nplace 1\nuse 1 D\nuse 1 C\nuse 1 none\n",
			"error: no product X\nerror: no product Y\nerror: no order 1\norder 1\nerror: no code C\nerror: no order 2\n" +
				"error: no code D\nerror: order 1 is placed\nerror: order 1 is placed\n"},
		{"stock by warehouse, once there are two", warehouses + "stock\nmove APPLE 4 MAIN SOUTH\nmove APPLE 2 MAIN MAIN\nstock\n",
			"APPLE 6\n  MAIN 6\nPEN 3\n  MAIN 1\n  SOUTH 2\nAPPLE 6\n  MAIN 2\n  SOUTH 4\nPEN 3\n  MAIN 1\n  SOUTH 2\n"},
		{"what is wrong with warehouses", warehouses + "warehouse MAIN\nwarehouse SOUTH\nreceive X 1 Y\nreceive PEN 1 Y\n" +
			"move X 1 Y Z\nmove PEN 9 Y Z\nmove PEN 9 MAIN Z\nmove PEN 3 SOUTH MAIN\n" +
			"ship 1 Y\norder Bo\nship 1 Y\nship 1 MAIN\nadd 1 APPLE 6\nplace 1\nship 1 SOUTH\nmove APPLE 1 MAIN SOUTH\norders\n",
			"error: warehouse MAIN exists\nerror: warehouse SOUTH exists\nerror: no product X\nerror: no warehouse Y\n" +
				"error: no product X\nerror: no warehouse Y\nerror: no warehouse Z\nerror: not enough PEN in SOUTH\n" +
				"error: no order 1\norder 1\nerror: no warehouse Y\nerror: order 1 is draft\nerror: order 1 has nothing in SOUTH\n" +
				"error: not enough APPLE in MAIN\n1 Bo placed 9.00\n"},
		{"a line is reserved whole where it can, or else in parts", warehouses + "warehouse NORTH\nreceive APPLE 7 NORTH\nreceive PEN 1 NORTH\n" +
			"order Bo\nadd 1 APPLE 7\nadd 1 PEN 4\nplace 1\nstock\nadd 1 PEN 1\nship 1\nshow 1\nstock\n",
			"order 1\nAPPLE 13 (7 reserved)\n  MAIN 6\n  NORTH 7 (7 reserved)\n" +
				"PEN 4 (4 reserved)\n  MAIN 1 (1 reserved)\n  SOUTH 2 (2 reserved)\n  NORTH 1 (1 reserved)\nerror: order 1 is placed\n" +
				"parcel 1 from MAIN: 1 PEN\nparcel 2 from SOUTH: 2 PEN\nparcel 3 from NORTH: 7 APPLE, 1 PEN\n" +
				"order 1 Bo: shipped\n  7 x APPLE Red apple 1.50 = 10.50\n  4 x PEN Blue pen 2.00 = 8.00\ntotal 18.50\n" +
				"parcel 1 from MAIN: 1 PEN\nparcel 2 from SOUTH: 2 PEN\nparcel 3 from NORTH: 7 APPLE, 1 PEN\n" +
				"APPLE 6\n  MAIN 6\nPEN 0\n"},
		{"not enough in all of them together", warehouses + "order Bo\nadd 1 PEN 4\nplace 1\nstock\n",
			"order 1\norder 1 waits for PEN\nAPPLE 6\n  MAIN 6\nPEN 3\n  MAIN 1\n  SOUTH 2\n"},
		{"an order in two parts", warehouses + "order Bo\nadd 1 PEN 3\nplace 1\nship 1 SOUTH\nship 1 SOUTH\nuse 1 none\norders sending\n" +
			"ship 1\nship 1 SOUTH\norders sending\norders shipped\n",
			"order 1\nparcel 1 from SOUTH: 2 PEN\nerror: order 1 has nothing in SOUTH\nerror: order 1 is sending\n1 Bo sending 6.00\n" +
				"parcel 2 from MAIN: 1 PEN\nerror: order 1 is shipped\n1 Bo shipped 6.00\n"},
		{"what was sent of a cancelled order is billed again, with the prices and the code it had",
			"product A x 1.00 10%\nproduct B y 2.00 21%\nproduct C z 5.00 5%\nbulk B 3 1.50\nwarehouse SOUTH\n" +
				"receive A 1\nreceive B 1\nreceive B 2 SOUTH\nreceive C 1\ncode OFF 3.00\n" +
				"order Bo\nadd 1 A 1\nadd 1 B 3\nadd 1 C 1\nuse 1 OFF\nplace 1\nshow 1\nship 1 SOUTH\n" +
				"product B new 9.00\nbulk B 1 8.00\ncode OFF 50%\ncancel 1\nshow 1\nstock\ncancel 1\nship 1\n",
			"order 1\norder 1 Bo: placed\n  1 x A x 1.00 = 1.00\n  3 x B y 1.50 = 4.50\n  1 x C z 5.00 = 5.00\n" +
				"code OFF -3.00\nnet 7.50\ntax 5% 0.25\ntax 10% 0.00\ntax 21% 0.53\ntotal 8.28\nparcel 1 from SOUTH: 2 B\n" +
				"order 1 Bo: shipped\n  2 x B y 1.50 = 3.00\ncode OFF -3.00\nnet 0.00\ntax 21% 0.00\ntotal 0.00\nparcel 1 from SOUTH: 2 B\n" +
				"A 1\n  MAIN 1\nB 1\n  MAIN 1\nC 1\n  MAIN 1\nerror: order 1 is shipped\nerror: order 1 is shipped\n"},
		{"returns give back the discount and the tax, and in the end all that was paid",
			"product A x 1.00 10%\nproduct B y 0.35\nwarehouse SOUTH\nreceive A 3\nreceive B 1\ncode C 0.29 A\norder Bo\nadd 1 B 1\nadd 1 A 3\n" +
				"use 1 C\nplace 1\nship 1\nreturn 1 A 1\nreturn 1 A 1 SOUTH\nbalance Bo\nreturn 1 A 1 MAIN\nreturn 1 B 1\nshow 1\nstock\nbalance Bo\n" +
				"order Bo\nadd 2 A 3\nplace 2\nstock\n",
			// A costs 2.71 and 0.27 of tax: 2.98, of which one is 0.99 and two are 1.99
			"order 1\nparcel 1 from MAIN: 1 B, 3 A\nrefund 0.99\nrefund 1.00\nBo owes 1.34\nrefund 0.99\nrefund 0.35\n" +
				"order 1 Bo: shipped\n  1 x B y 0.35 = 0.35\n  3 x A x 1.00 = 3.00\ncode C -0.29\nnet 3.06\ntax 10% 0.27\ntotal 3.33\n" +
				"parcel 1 from MAIN: 1 B, 3 A\nreturned 1 B 0.35\nreturned 3 A 2.98\n" +
				"A 3\n  MAIN 2\n  SOUTH 1\nB 1\n  MAIN 1\nBo owes nothing\n" +
				"order 2\nA 3 (3 reserved)\n  MAIN 2 (2 reserved)\n  SOUTH 1 (1 reserved)\nB 1\n  MAIN 1\n"},
		{"what is wrong with return", warehouses + "return 1 X 1 Y\norder Bo\nreturn 1 X 1 Y\nreturn 1 X 1\nadd 1 PEN 3\nadd 1 APPLE 1\nplace 1\nreturn 1 PEN 1\n" +
			"ship 1 SOUTH\nreturn 1 X 1\nreturn 1 APPLE 1\nreturn 1 PEN 3\nreturn 1 PEN 1\nreturn 1 PEN 2\ncancel 1\nship 1\ncancel 1\nreturn 1 PEN 2\nreturn 1 PEN 1\n",
			"error: no order 1\norder 1\nerror: no warehouse Y\nerror: order 1 is draft\nerror: order 1 is placed\n" +
				"parcel 1 from SOUTH: 2 PEN\nerror: order 1 has no X\nerror: not enough APPLE was sent\nerror: not enough PEN was sent\n" +
				"refund 2.00\nerror: not enough PEN was sent\nerror: order 1 has returns\nparcel 2 from MAIN: 1 PEN, 1 APPLE\n" +
				"error: order 1 is shipped\nrefund 4.00\nerror: not enough PEN was sent\n"},
		{"what comes back of an order cancelled in the middle is paid as it was billed again",
			warehouses + "code C 1.00\norder Bo\nadd 1 PEN 3\nuse 1 C\nplace 1\nship 1 SOUTH\nbalance Bo\ncancel 1\nbalance Bo\nreturn 1 PEN 1\nreturn 1 PEN 1\n",
			"order 1\nparcel 1 from SOUTH: 2 PEN\nBo owes 5.00\nBo owes 3.00\nrefund 1.50\nrefund 1.50\n"},
		{"a refund of a great amount", "product A x 9999999.99\nreceive A 999999\norder Bo\nadd 1 A 999999\nplace 1\nship 1\nreturn 1 A 999998\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 999999 A\nrefund 9999979990000.02\nBo owes 9999999.99\n"},
		{"accounts", twoProducts + "customers\norder \"Bo B\"\norder Bo\norder \"Bo\"\norder Ana\norder ana\nadd 2 APPLE 2\nadd 3 APPLE 1\nadd 4 APPLE 1\ncustomers\n" +
			"place 2\nplace 3\nplace 4\nbalance \"Bo\"\npay Bo 4.00\nbalance Bo\nship 2\nreturn 2 APPLE 1\nbalance Bo\ncancel 4\npay ana 0.05\ncustomers\n",
			"order 1\norder 2\norder 3\norder 4\norder 5\nAna owes nothing\nBo owes nothing\nBo B owes nothing\nana owes nothing\n" +
				"Bo owes 4.50\nBo owes 0.50\nparcel 1 from MAIN: 2 APPLE\nrefund 1.50\nBo is owed 1.00\n" +
				"Ana owes nothing\nBo is owed 1.00\nBo B owes nothing\nana is owed 0.05\n"},
		{"no customer", "pay \"Ana Paz\" 1.00\nbalance Bo\nlimit Bo 0.00\nlimit Bo none\n",
			"error: no customer Ana Paz\nerror: no customer Bo\nerror: no customer Bo\nerror: no customer Bo\n"},
		{"limits", twoProducts + strings.Repeat("order \"Ana Paz\"\n", 2) + "add 1 APPLE 2\nadd 2 APPLE 9\nlimit \"Ana Paz\" 0.00\nplace 1\nstock\n" +
			"limit \"Ana Paz\" 3.00\nplace 1\nplace 2\nremove 2 APPLE\nadd 2 APPLE 1\nplace 2\npay \"Ana Paz\" 1.49\nplace 2\npay \"Ana Paz\" 0.01\nplace 2\n" +
			"cancel 2\nlimit \"Ana Paz\" none\norder \"Ana Paz\"\nadd 3 APPLE 8\nplace 3\ncustomers\n",
			"order 1\norder 2\nerror: Ana Paz would owe 3.00, over 0.00\nAPPLE 10\nPEN 0\nerror: Ana Paz would owe 16.50, over 3.00\n" +
				"error: Ana Paz would owe 4.50, over 3.00\nerror: Ana Paz would owe 3.01, over 3.00\norder 3\nAna Paz owes 13.50\n"},
		{"the example of the kilos", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 7.25
receive APPLE 2.750 SOUTH
receive PEN 1
receive PEN 1.0 SOUTH
order "Ana Paz"
add 1 APPLE 1
add 1 APPLE 0.25
add 1 PEN 2.000
place 1
ship 1 MAIN
return 1 APPLE 0.5
order Bo
add 2 APPLE 2
place 2
show 1
stock
`, `order 1
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
refund 0.75
order 2
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
`},
		{"a product is always sold by the same", "product A x 1.00 5% kg\nproduct B x 1.00\nproduct A y 2.00\nproduct B y 2.00 kg\nproduct A y 3.00 kg\n" +
			"bulk A 0.5 2.50\nbulk A 1.5 2.00\norder Bo\nadd 1 A 0.499\nadd 1 B 1\nshow 1\nadd 1 A 0.001\norders\nadd 1 A 1\norders\nstock\n",
			"error: A is sold by the kilo\nerror: B is sold by the unit\norder 1\norder 1 Bo: draft\n  0.499 kg x A y 3.00 = 1.50\n  1 x B x 1.00 = 1.00\n" +
				"total 2.50\n1 Bo draft 2.25\n1 Bo draft 4.00\nA 0 kg\nB 0\n"},
		{"where the error of what is sold by the unit comes", warehouses + "receive X 0.5 Y\nreceive PEN 0.5 Y\nreceive PEN 0.5\nmove PEN 9.5 MAIN Y\nmove PEN 9.5 MAIN SOUTH\n" +
			"bulk X 0.5 1.00\nbulk PEN 0.5 1.00\nadd 1 PEN 0.5\norder Bo\nadd 1 X 0.5\nadd 1 PEN 1\nplace 1\nadd 1 PEN 0.5\nreturn 2 PEN 0.5 Y\n" +
			"return 1 PEN 0.5 Y\nreturn 1 PEN 0.5\nship 1\nreturn 1 APPLE 0.5\nreturn 1 PEN 9.5\nreturn 1 PEN 9\n",
			"error: no product X\nerror: no warehouse Y\nerror: PEN is sold by the unit\nerror: no warehouse Y\nerror: PEN is sold by the unit\n" +
				"error: no product X\nerror: PEN is sold by the unit\nerror: no order 1\norder 1\nerror: no product X\nerror: PEN is sold by the unit\nerror: no order 2\n" +
				"error: no warehouse Y\nerror: order 1 is placed\nparcel 1 from MAIN: 1 PEN\nerror: order 1 has no APPLE\nerror: PEN is sold by the unit\nerror: not enough PEN was sent\n"},
		{"a line of kilos is billed again for what left", "product A x 0.99 10% kg\nwarehouse SOUTH\nreceive A 0.5\nreceive A 0.505 SOUTH\n" +
			"order Bo\nadd 1 A 1.005\nplace 1\nship 1 SOUTH\ncancel 1\nshow 1\nstock\n",
			"order 1\nparcel 1 from SOUTH: 0.505 kg A\norder 1 Bo: shipped\n  0.505 kg x A x 0.99 = 0.50\nnet 0.50\ntax 10% 0.05\ntotal 0.55\n" +
				"parcel 1 from SOUTH: 0.505 kg A\nA 0.5 kg\n  MAIN 0.5 kg\n"},
		{"a refund of more kilos than fit in one add", "product A x 9999999.99 kg\n" + strings.Repeat("receive A 999999.999\n", 9) + "order Bo\n" +
			strings.Repeat("add 1 A 999999.999\n", 9) + "place 1\nship 1\nreturn 1 A 999999.999\n",
			"order 1\nparcel 1 from MAIN: 8999999.991 kg A\nrefund 9999999980000.00\n"},
		{"an order waits with the prices it had, is owed, and is placed when there is enough",
			twoProducts + "order Bo\nadd 1 APPLE 11\nadd 1 PEN 1\nplace 1\nproduct APPLE x 9.00\nbalance Bo\nship 1\nadd 1 PEN 1\nuse 1 none\nreturn 1 PEN 1\n" +
				"orders waiting\nreceive APPLE 1\nstock\nreceive PEN 1\norders waiting\nshow 1\nship 1\n",
			"order 1\norder 1 waits for APPLE\nBo owes 18.50\n" + strings.Repeat("error: order 1 is waiting\n", 4) + "1 Bo waiting 18.50\nAPPLE 11\nPEN 0\norder 1 placed\n" +
				"order 1 Bo: placed\n  11 x APPLE Red apple 1.50 = 16.50\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 18.50\nparcel 1 from MAIN: 11 APPLE, 1 PEN\n"},
		{"those that wait go from the one that began first, and one does not stop the next",
			"product A x 1.00\n" + strings.Repeat("order Bo\n", 4) + "add 1 A 2\nadd 2 A 5\nadd 3 A 1\nadd 4 A 4\nplace 2\nplace 3\nplace 1\nplace 4\n" +
				"receive A 4\norders\ncancel 4\ncancel 2\nbalance Bo\nreceive A 5\nstock\n",
			"order 1\norder 2\norder 3\norder 4\norder 2 waits for A\norder 3 waits for A\norder 1 waits for A\norder 4 waits for A\norder 3 placed\norder 1 placed\n" +
				"1 Bo placed 2.00\n2 Bo waiting 5.00\n3 Bo placed 1.00\n4 Bo waiting 4.00\nBo owes 3.00\nA 9 (3 reserved)\n"},
		{"a return and a cancel also bring what is waited for", "product A x 1.00\nreceive A 4\n" + strings.Repeat("order Bo\n", 4) +
			"add 1 A 2\nadd 2 A 2\nadd 3 A 1\nadd 4 A 2\nplace 1\nplace 2\nship 1\nplace 3\nplace 4\nreturn 1 A 1\ncancel 2\n",
			"order 1\norder 2\norder 3\norder 4\nparcel 1 from MAIN: 2 A\norder 3 waits for A\norder 4 waits for A\nrefund 1.00\norder 3 placed\norder 4 placed\n"},
		{"the limit counts what waits, and comes before waiting", "product A x 1.00\norder Bo\norder Bo\nadd 1 A 2\nadd 2 A 1\nlimit Bo 1.99\nplace 1\norders\n" +
			"limit Bo 2.00\nplace 1\nplace 2\nlimit Bo 0.00\nreceive A 9\n",
			"order 1\norder 2\nerror: Bo would owe 2.00, over 1.99\n1 Bo draft 2.00\n2 Bo draft 1.00\norder 1 waits for A\nerror: Bo would owe 3.00, over 2.00\norder 1 placed\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestForms(t *testing.T) {
	good := []string{
		`product T-SHIRT2 x 0.05`, `product A x 1200.00`, `product A x 9999999.99`, `  product   A  " a  #b "   0.50  `, `product A- ñ 1.00`,
		`receive A 999999`, `stock`, `order "stock"`, `order #1`, `add 1 A 1`, `remove 1 A`, `place 1`, `ship 1`, `cancel 1`, `show 999999`,
		`product A x 1.00 0%`, `product A x 1.00 9%`, `product A x 1.00 100%`, `product A 10% 1.00`, `bulk A 1 0.01`,
		`code A 1%`, `code A-1 100% A B`, `code A 0.01 A A`, `use 1 A-1`, `use 1 none`, `use 1 NONE`,
		`orders`, `orders draft`, `orders placed`, `orders shipped`, `orders cancelled`, `orders sending`, `orders waiting`,
		`product A x 1.00 kg`, `product A x 1.00 5% kg`, `product A kg 1.00 kg`, `receive A 0.5`, `receive A 0.001`, `receive A 1.50`,
		`receive A 999999.999`, `add 1 A 2.5`, `move A 2.5 W W`, `return 1 A 2.5`, `bulk A 2.5 1.00`,
		`return 1 A 1`, `return 1 A 1 W`, `pay Bo 0.01`, `pay "Ana Paz" 9999999.99`, `balance Bo`, `balance "Ana Paz"`,
		`customers`, `limit Bo 0.00`, `limit Bo 1.00`, `limit "none" none`, `limit none none`, `warehouse W-1`, `receive A 1 W`, `move A 1 W W`, `ship 1 W`,
	}
	bad := []string{
		`product A x 1.00 kg 5%`, `product A x 1.00 kg kg`, `product A x 1.00 "kg"`, `product A x 1.00 KG`, `product A x kg`, `product A x 1.00 unit`,
		`receive A 0.0`, `receive A 0.000`, `receive A 00.5`, `receive A 01.5`, `receive A .5`, `receive A 1.`, `receive A 1.0000`, `receive A 1000000.0`,
		`receive A 1,5`, `receive A "1.5"`, `receive A 1.5kg`, `receive A 1.5 kg`, `add 1.0 A 1`, `show 1.0`,
		`product A x 0.00`, `product A x 00.05`, `product A x 01.00`, `product A x 1`, `product A x 1.5`, `product A x .50`, `product A x 1.500`,
		`product A x 10000000.00`, `product A x -1.00`, `product A x +1.00`, `product A x "1.00"`, `product a x 1.00`, `product 1A x 1.00`,
		`product -A x 1.00`, `product "A" x 1.00`, `product A "" 1.00`, `product A "x 1.00`, `product A x" 1.00`, `product A "x"1.00`,
		`product A "x""y" 1.00`, `product A x y 1.00`, `product A x`, `product A x 1.00 2`,
		`product A x 1.00 00%`, `product A x 1.00 05%`, `product A x 1.00 101%`, `product A x 1.00 %`, `product A x 1.00 5`,
		`product A x 1.00 +5%`, `product A x 1.00 1.5%`, `product A x 1.00 "5%"`, `product A x 1.00 5% 5%`, `product A x 1.00 5%%`,
		`product A x 5%`, `bulk A 0 1.00`, `bulk A 1 0.00`, `bulk A 1`, `bulk A 1 1.00 1`, `bulk a 1 1.00`, `bulk A 1 5%`,
		`code A`, `code A 0%`, `code A 101%`, `code A 0.00`, `code A 5`, `code a 5%`, `code none 5%`, `code A 5% b`, `code A 5% "B"`,
		`code "A" 5%`, `code A "5%"`, `use 1`, `use A`, `use 1 a`, `use 1 "none"`, `use 1 "A"`, `use 1 none A`, `use 1 A B`, `use 0 A`,
		`receive A 0`, `receive A 01`, `receive A 1000000`, `receive A +1`, `receive A`, `receive A 1 1`, `receive A 1 W W`, `receive A 1 "W"`, `receive A W`,
		`warehouse`, `warehouse w`, `warehouse "W"`, `warehouse A B`, `move A 1 W`, `move A W W`, `move A 1 W w`, `move A 0 W W`,
		`move A 1 W W W`, `ship`, `ship 1 2`, `ship 1 "W"`, `ship 1 W W`, `ship W`,
		`return 1 A`, `return 1 A 0`, `return 1 a 1`, `return A 1`, `return 1 A 1 w`, `return 1 A 1 "W"`, `return 1 A 1 W W`,
		`pay Bo`, `pay Bo 0.00`, `pay Bo 1`, `pay Bo "1.00"`, `pay Ana Paz 1.00`, `pay Bo 1.00 1.00`, `balance`, `balance Ana Paz`, `balance ""`,
		`customers Bo`, `limit Bo`, `limit Bo "none"`, `limit Bo None`, `limit Bo 1`, `limit Bo 1.00 none`, `limit Bo none none`, `limit none`,
		`stock A`, `"stock"`, `Stock`, `stock "`, `order`, `order Ana Paz`, `order ""`, `add 1 A`, `add A 1 1`, `add 0 A 1`,
		`remove 1`, `place`, `place 1 2`, `place "1"`, `ship x`, `cancel`, `show`, `orders open`, `orders Draft`, `orders "draft"`,
		`orders draft placed`, `sell A`,
	}
	for _, l := range good {
		if _, ok := readCommand(l); !ok {
			t.Errorf("%s: is a command", l)
		}
	}
	for _, l := range bad {
		if got := answers(t, l+"\n"); got != "error: bad command\n" {
			t.Errorf("%s: says %q", l, got)
		}
	}
}

// With random commands, what is reserved of each product in each warehouse is what the orders have there, what there is is
// what came, also in a return, and has not left in a parcel, what a customer owes is what was billed less what was paid and
// given back, and never over the limit after placing an order, the bill of what is not a draft changes only when an order is cancelled in the
// middle, no order waits for what there is, and a command that fails changes nothing. C is sold by the kilo.
func TestRandomCommands(t *testing.T) {
	setProduct := func(sku string, price, tax int) string {
		command := fmt.Sprintf("product %s x %d.35 %d%%", sku, price, tax)
		if sku == "C" {
			command += " kg"
		}
		return command
	}
	skus, places := []string{"A", "B", "C"}, []string{"MAIN", "SOUTH", "NORTH"}
	cancelledInTheMiddle, returns, waits, placedLater := 0, 0, 0, 0
	for range 300 {
		s, input := New(), strings.Builder{}
		received := map[string]Quantity{}
		given, limits := map[string]Money{}, map[string]Money{} // by customer: what they paid and got back, and their limits
		agreed := map[int]string{}
		look := func() string {
			all := slices.Concat(s.stock(), s.balances())
			for _, o := range s.orders {
				all = append(all, o.show()...)
			}
			return strings.Join(all, "\n")
		}
		start := []string{"warehouse SOUTH"} // so that most orders go far
		for _, sku := range skus {
			start = append(start, setProduct(sku, 1, 10), "receive "+sku+" 6", "receive "+sku+" 6 SOUTH")
			received[sku] = 12 * one
		}
		for n := 1; n <= 5; n++ {
			start = append(start, "order "+[]string{"Bo", "Ana"}[n%2])
			for _, sku := range skus {
				start = append(start, fmt.Sprintf("add %d %s %d", n, sku, 1+rand.Intn(9)))
			}
		}
		for _, command := range start {
			fmt.Fprintln(&input, command)
			if _, err := s.Do(command); err != nil {
				t.Fatal(err)
			}
		}
		for range 150 {
			n, sku, digit := 1+rand.Intn(5), skus[rand.Intn(len(skus))], 1+rand.Intn(9)
			quantity, back := Quantity(digit)*one, Quantity(1+digit/3)*one
			if sku == "C" || rand.Intn(20) == 0 { // some, of what is sold by the unit
				quantity, back = Quantity(1+rand.Intn(9000)), Quantity(1+rand.Intn(3000))
			}
			from, to := places[rand.Intn(3)], places[rand.Intn(3)]
			who, amount := []string{"Bo", "Ana"}[rand.Intn(2)], Money(1+rand.Intn(9999))
			commands := []string{
				setProduct(sku, digit, 7*rand.Intn(3)), fmt.Sprintf("bulk %s %v %d.15", sku, quantity, n),
				fmt.Sprintf("code %s %d%% %s", skus[rand.Intn(3)], 11*digit, sku), fmt.Sprintf("code %s %d.99", sku, digit),
				fmt.Sprintf("use %d %s", n, sku), fmt.Sprintf("use %d none", n),
				fmt.Sprintf("receive %s %v", sku, 3*quantity), fmt.Sprintf("receive %s %v %s", sku, 3*quantity, to), "order " + who,
				fmt.Sprintf("return %d %s %v", n, sku, back), fmt.Sprintf("return %d %s %v %s", n, sku, back, to),
				fmt.Sprintf("pay %s %v", who, amount), fmt.Sprintf("limit %s %v", who, 5*amount), fmt.Sprintf("limit %s none", who),
				"warehouse " + to, fmt.Sprintf("move %s %v %s %s", sku, quantity, from, to),
				fmt.Sprintf("add %d %s %v", n, sku, quantity), fmt.Sprintf("add %d %s %v", n, sku, quantity),
				fmt.Sprintf("remove %d %s", n, sku), fmt.Sprintf("place %d", n), fmt.Sprintf("place %d", n), fmt.Sprintf("place %d", n), fmt.Sprintf("place %d", n),
				fmt.Sprintf("ship %d", n), fmt.Sprintf("ship %d %s", n, from), fmt.Sprintf("ship %d %s", n, to), fmt.Sprintf("cancel %d", n),
			}
			command := commands[rand.Intn(len(commands))]
			fmt.Fprintln(&input, command)
			before := look()
			inTheMiddle := strings.HasPrefix(command, "cancel") && n <= len(s.orders) && s.orders[n-1].state == Sending
			answer, err := s.Do(command)
			if err != nil && look() != before {
				t.Fatalf("%v, but it changes something:\n%s", err, input.String())
			}
			if err == nil && strings.HasPrefix(command, "receive") {
				received[sku] += 3 * quantity
			}
			if err == nil {
				switch strings.Fields(command)[0] {
				case "pay":
					given[who] += amount
				case "limit":
					delete(limits, who)
					if !strings.HasSuffix(command, "none") {
						limits[who] = 5 * amount
					}
				case "place":
					if (s.orders[n-1].state == Waiting) != (len(answer) == 1) {
						t.Fatalf("order %d is %s, and says %q:\n%s", n, s.orders[n-1].state, answer, input.String())
					}
					waits += len(answer)
					placed := s.orders[n-1].customer
					if limit, ok := limits[placed.name]; ok && placed.owes() > limit {
						t.Fatalf("%s, over %v:\n%s", placed.balance(), limit, input.String())
					}
				case "return":
					refund, ok := readMoney(strings.TrimPrefix(answer[0], "refund "))
					if !ok {
						t.Fatalf("%q:\n%s", answer, input.String())
					}
					returns++
					received[sku] += back
					given[s.orders[n-1].customer.name] += refund
				}
			}
			for _, a := range answer {
				if strings.HasPrefix(a, "order") && strings.HasSuffix(a, " placed") {
					placedLater++
				}
			}
			if inTheMiddle && err == nil {
				cancelledInTheMiddle++
				delete(agreed, n)
			}
			owed := map[string]Money{}
			reserved, sent := map[string]Quantity{}, map[string]Quantity{} // by warehouse and SKU, and by SKU
			for _, o := range s.orders {
				if o.state != Draft && o.state != Cancelled {
					owed[o.customer.name] += o.bill().total()
				}
				bill := strings.Join(o.bill().lines(), "\n")
				if old, ok := agreed[o.number]; ok && old != bill {
					t.Fatalf("the bill was\n%s\nand is\n%s\nafter:\n%s", old, bill, input.String())
				}
				if o.state != Draft {
					agreed[o.number] = bill
				}
				inParcels, left := map[string]Quantity{}, Quantity(0)
				for _, p := range o.parcels {
					for _, i := range p.items {
						inParcels[i.sku] += i.quantity
						sent[i.sku] += i.quantity
					}
				}
				for _, l := range o.lines {
					left += l.left()
					for w, n := range l.reserved {
						reserved[w+" "+l.product.sku] += n
					}
				}
				if (left > 0) != (o.state == Placed || o.state == Sending) || (len(o.parcels) > 0) != (o.state == Sending || o.state == Shipped) {
					t.Fatalf("order %d is %s, with %v left and %d parcels:\n%s", o.number, o.state, left, len(o.parcels), input.String())
				}
				if _, lacks := o.lacks(); o.state == Waiting && !lacks || slices.Contains(s.waiting, o) != (o.state == Waiting) {
					t.Fatalf("order %d is %s, and %d wait:\n%s", o.number, o.state, len(s.waiting), input.String())
				}
				for i, c := range o.bill().charges {
					if l := o.lines[i]; l.refunded < 0 || l.returned > inParcels[c.sku] || (l.returned == c.quantity && l.refunded != c.total()) {
						t.Fatalf("%+v came back as %+v:\n%s", c, l, input.String())
					}
					if c.discount < 0 || c.net() < 0 || c.quantity != o.lines[i].quantity {
						t.Fatalf("%+v:\n%s", c, input.String())
					}
					if o.state != Draft && o.state != Waiting && o.state != Cancelled && c.quantity != inParcels[c.sku]+o.lines[i].left() {
						t.Fatalf("%+v, with %v sent:\n%s", c, inParcels[c.sku], input.String())
					}
				}
			}
			for name, c := range s.customers {
				if c.owes() != owed[name]-given[name] {
					t.Fatalf("%s, with %v billed and %v given:\n%s", c.balance(), owed[name], given[name], input.String())
				}
			}
			for _, p := range s.products {
				if p.total().present != received[p.sku]-sent[p.sku] {
					t.Fatalf("%v, with %v received and %v sent:\n%s", p.stock(s.warehouses), received[p.sku], sent[p.sku], input.String())
				}
				for _, w := range places {
					if a := p.in[w]; a.reserved != reserved[w+" "+p.sku] || a.free() < 0 {
						t.Fatalf("%v, with %v reserved in %s:\n%s", p.stock(s.warehouses), reserved[w+" "+p.sku], w, input.String())
					}
				}
			}
		}
	}
	t.Logf("%d cancelled in the middle, %d returns, %d waits, %d placed later", cancelledInTheMiddle, returns, waits, placedLater)
	if waits == 0 || placedLater == 0 {
		t.Error("no order waited, or none was placed after it")
	}
	if cancelledInTheMiddle == 0 {
		t.Error("no order was cancelled in the middle")
	}
	if returns == 0 {
		t.Error("nothing was returned")
	}
}
