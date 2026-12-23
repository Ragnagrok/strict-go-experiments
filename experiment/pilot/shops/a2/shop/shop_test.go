package shop

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strconv"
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

const twoProducts = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 10\nreceive PEN 1\n"

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# stock\n  #\"\nstock\norders", ""},
		{"the examples", twoProducts + `order "Ana Paz"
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
PEN 1 (1 reserved)
`},
		{"stock is by the code of each character", "product B b 1.00\nproduct A1 b 1.00\nproduct A-B b 1.00\nproduct A b 1.00\nstock\n",
			"A 0\nA-B 0\nA1 0\nB 0\n"},
		{"a product again keeps what there is", twoProducts + "product PEN Pen 0.05\nstock\n", "APPLE 10\nPEN 1\n"},
		{"lines add up, and go last when they come back", twoProducts +
			"order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 APPLE 2\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  3 x APPLE Red apple 1.50 = 4.50\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 6.50\n" +
				"order 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 3.50\n"},
		{"an empty order", "order Bo\nshow 1\nplace 1\ncancel 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\ntotal 0.00\nerror: order 1 is empty\norder 1 Bo: cancelled\ntotal 0.00\n"},
		{"ship and cancel", twoProducts + "order A\nadd 1 APPLE 4\nplace 1\norder B\nadd 2 APPLE 3\nplace 2\nstock\nship 1\nstock\ncancel 2\nstock\n",
			"order 1\norder 2\nAPPLE 10 (7 reserved)\nPEN 1\nparcel 1 from MAIN: 4 APPLE\nAPPLE 6 (3 reserved)\nPEN 1\nAPPLE 6\nPEN 1\n"},
		{"what is reserved is not free", twoProducts + "order A\nadd 1 PEN 1\nplace 1\norder B\nadd 2 APPLE 11\nadd 2 PEN 1\nplace 2\nreceive APPLE 1\nplace 2\nship 1\nplace 2\nreceive PEN 1\nplace 2\nstock\n",
			"order 1\norder 2\norder 2 waits for APPLE\nerror: order 2 is waiting\nparcel 1 from MAIN: 1 PEN\nerror: order 2 is waiting\norder 2 placed\nerror: order 2 is placed\nAPPLE 11 (11 reserved)\nPEN 1 (1 reserved)\n"},
		{"names and prices are of the moment", twoProducts +
			"order Draft\nadd 1 PEN 1\norder Placed\nadd 2 PEN 1\nplace 2\norder Cancelled\nadd 3 PEN 1\ncancel 3\n" +
			"product PEN Pen 3.00\nshow 1\nshow 2\nshow 3\ncancel 2\nshow 2\norders\n",
			"order 1\norder 2\norder 3\n" +
				"order 1 Draft: draft\n  1 x PEN Pen 3.00 = 3.00\ntotal 3.00\n" +
				"order 2 Placed: placed\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n" +
				"order 3 Cancelled: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n" +
				"order 2 Placed: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n" +
				"1 Draft draft 3.00\n2 Placed cancelled 2.00\n3 Cancelled cancelled 2.00\n"},
		{"no such thing", "receive PEN 1\nadd 7 PEN 1\nremove 7 PEN\nplace 7\nship 7\ncancel 7\nshow 7\norder Bo\nadd 1 PEN 1\nremove 1 PEN\n",
			"error: no product PEN\n" + strings.Repeat("error: no order 7\n", 6) + "order 1\nerror: no product PEN\nerror: order 1 has no PEN\n"},
		{"states that are not right, and the order of the errors", twoProducts +
			"order Bo\nadd 1 PEN 1\nship 1\nplace 1\nadd 1 PEN 1\nadd 1 NO 1\nremove 1 NO\nplace 1\nship 1\nship 1\ncancel 1\nplace 1\norder Al\ncancel 2\ncancel 2\nremove 2 PEN\n",
			"order 1\nerror: order 1 is draft\nerror: order 1 is placed\nerror: no product NO\nerror: order 1 is placed\n" +
				"error: order 1 is placed\nparcel 1 from MAIN: 1 PEN\nerror: order 1 is shipped\nerror: order 1 is shipped\nerror: order 1 is shipped\n" +
				"order 2\nerror: order 2 is cancelled\nerror: order 2 is cancelled\n"},
		{"large amounts", "product A a 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1999998 x A a 9999999.99 = 19999979980000.02\ntotal 19999979980000.02\n"},
		{"the example of taxes and discounts", `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 10 1.25
receive APPLE 20
receive PEN 1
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
		{"the bulk price is that of the largest quantity reached, and stays", "product A a 3.00\nbulk A 10 1.00\nbulk A 5 2.00\nbulk A 5 4.00\n" +
			"order Bo\nadd 1 A 4\nshow 1\nadd 1 A 1\nshow 1\nadd 1 A 5\nproduct A b 9.00\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  4 x A a 3.00 = 12.00\ntotal 12.00\n" +
				"order 1 Bo: draft\n  5 x A a 4.00 = 20.00\ntotal 20.00\n" +
				"order 1 Bo: draft\n  10 x A b 1.00 = 10.00\ntotal 10.00\n"},
		{"an amount goes from line to line, only of its products", "product A a 1.00\nproduct B b 2.00\nproduct C c 3.00\ncode X 3.50 A C\n" +
			"order Bo\nadd 1 C 1\nadd 1 B 1\nadd 1 A 1\nuse 1 X\nshow 1\ncode X 9.00 C A\nshow 1\ncode X 9.00\nshow 1\nuse 1 none\nshow 1\n",
			func() string {
				lines := "order 1 Bo: draft\n  1 x C c 3.00 = 3.00\n  1 x B b 2.00 = 2.00\n  1 x A a 1.00 = 1.00\n"
				return "order 1\n" + lines + "code X -3.50\nnet 2.50\ntotal 2.50\n" + lines + "code X -4.00\nnet 2.00\ntotal 2.00\n" +
					lines + "code X -6.00\nnet 0.00\ntotal 0.00\n" + lines + "total 6.00\n"
			}()},
		{"an amount is used up before the lines of another rate", "product A a 1.00 10%\nproduct B b 2.00 20%\ncode X 1.50\norder Bo\nadd 1 A 1\nadd 1 B 1\nuse 1 X\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 1.00 = 1.00\n  1 x B b 2.00 = 2.00\ncode X -1.50\nnet 1.50\ntax 10% 0.00\ntax 20% 0.30\ntotal 1.80\n"},
		{"discounts and taxes are rounded by line, a half up", "product A a 0.05 50%\nproduct B b 0.05 50%\nproduct C c 0.05 9%\nproduct D d 0.05\ncode H 10%\n" +
			"order Bo\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\nadd 1 D 1\nshow 1\nuse 1 H\nshow 1\n",
			func() string {
				lines := "order 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\n  1 x C c 0.05 = 0.05\n  1 x D d 0.05 = 0.05\n"
				return "order 1\n" + lines + "net 0.20\ntax 9% 0.00\ntax 50% 0.06\ntotal 0.26\n" +
					lines + "code H -0.04\nnet 0.16\ntax 9% 0.00\ntax 50% 0.04\ntotal 0.20\n"
			}()},
		{"a code that takes nothing", "product A a 1.00\nproduct B b 1.00\ncode X 10% A\norder Bo\nuse 1 X\nshow 1\nadd 1 B 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\ncode X -0.00\nnet 0.00\ntotal 0.00\n" +
				"order 1 Bo: draft\n  1 x B b 1.00 = 1.00\ncode X -0.00\nnet 1.00\ntotal 1.00\n"},
		{"taxes, bulk prices and codes are of the moment", "product A a 2.00 10%\nbulk A 2 1.00\nreceive A 9\ncode X 50%\n" +
			"order Draft\norder Placed\norder Cancelled\nadd 1 A 2\nadd 2 A 2\nadd 3 A 2\nuse 1 X\nuse 2 X\nuse 3 X\nplace 2\ncancel 3\n" +
			"product A b 5.00\nbulk A 2 3.00\ncode X 1.00\nshow 1\nshow 2\nship 2\nshow 3\norders\n",
			"order 1\norder 2\norder 3\n" +
				"order 1 Draft: draft\n  2 x A b 3.00 = 6.00\ncode X -1.00\nnet 5.00\ntotal 5.00\n" +
				"order 2 Placed: placed\n  2 x A a 1.00 = 2.00\ncode X -1.00\nnet 1.00\ntax 10% 0.10\ntotal 1.10\nparcel 1 from MAIN: 2 A\n" +
				"order 3 Cancelled: cancelled\n  2 x A a 1.00 = 2.00\ncode X -1.00\nnet 1.00\ntax 10% 0.10\ntotal 1.10\n" +
				"1 Draft draft 5.00\n2 Placed shipped 1.10\n3 Cancelled cancelled 1.10\n"},
		{"errors of taxes and discounts", "bulk A 1 1.00\ncode X 10% B A\nproduct B b 1.00\ncode X 10% B A C\nuse 1 X\norder Bo\nuse 1 X\ncancel 1\nuse 1 X\nuse 1 none\ncode X 1%\nuse 1 X\n",
			"error: no product A\nerror: no product B\nerror: no product A\nerror: no order 1\norder 1\nerror: no code X\n" +
				"error: no code X\nerror: order 1 is cancelled\nerror: order 1 is cancelled\n"},
		{"large amounts with taxes and discounts", "product A a 9999999.99 100%\ncode X 1%\norder Bo\n" + strings.Repeat("add 1 A 999999\n", 100) + "use 1 X\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  99999900 x A a 9999999.99 = 999998999000001.00\ncode X -9999989990000.01\n" +
				"net 989999009010000.99\ntax 100% 989999009010000.99\ntotal 1979998018020001.98\n"},
		{"stock of the warehouses", twoProducts + "warehouse SOUTH\nwarehouse EAST\nproduct NONE x 1.00\nreceive APPLE 4 EAST\nreceive PEN 2 SOUTH\nmove PEN 1 MAIN SOUTH\n" +
			"order Bo\nadd 1 APPLE 3\nplace 1\nstock\n",
			"order 1\nAPPLE 14 (3 reserved)\n  MAIN 10 (3 reserved)\n  EAST 4\nNONE 0\nPEN 3\n  SOUTH 3\n"},
		{"a line is reserved whole where it can be, and if not in parts", "product A a 1.00\nproduct B b 1.00\nwarehouse S\nwarehouse E\n" +
			"receive A 2\nreceive A 3 S\nreceive A 5 E\nreceive B 1 S\n" +
			"order Bo\nadd 1 B 1\nadd 1 A 4\nplace 1\nstock\norder Al\nadd 2 A 6\nplace 2\nstock\nship 1\nship 2\nstock\n",
			"order 1\nA 10 (4 reserved)\n  MAIN 2\n  S 3\n  E 5 (4 reserved)\nB 1 (1 reserved)\n  S 1 (1 reserved)\n" +
				"order 2\n" +
				"A 10 (10 reserved)\n  MAIN 2 (2 reserved)\n  S 3 (3 reserved)\n  E 5 (5 reserved)\nB 1 (1 reserved)\n  S 1 (1 reserved)\n" +
				"parcel 1 from S: 1 B\nparcel 2 from E: 4 A\nparcel 1 from MAIN: 2 A\nparcel 2 from S: 3 A\nparcel 3 from E: 1 A\nA 0\nB 0\n"},
		{"an order that leaves in parts", twoProducts + "warehouse SOUTH\nreceive APPLE 4 SOUTH\n" +
			"order Bo\nadd 1 APPLE 12\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\nship 1 SOUTH\norders sending\norders placed\nstock\nship 1\nshow 1\nship 1 SOUTH\n",
			"order 1\nparcel 1 from SOUTH: 2 APPLE\nerror: order 1 has nothing in SOUTH\n1 Bo sending 20.00\n" +
				"APPLE 12 (10 reserved)\n  MAIN 10 (10 reserved)\n  SOUTH 2\nPEN 1 (1 reserved)\n  MAIN 1 (1 reserved)\n" +
				"parcel 2 from MAIN: 10 APPLE, 1 PEN\n" +
				"order 1 Bo: shipped\n  12 x APPLE Red apple 1.50 = 18.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 20.00\n" +
				"parcel 1 from SOUTH: 2 APPLE\nparcel 2 from MAIN: 10 APPLE, 1 PEN\nerror: order 1 is shipped\n"},
		{"cancel an order that is sending", "product A a 3.00 10%\nproduct B b 2.00 20%\nproduct C c 1.00\nbulk A 5 1.00\nwarehouse S\n" +
			"receive A 4\nreceive A 2 S\nreceive B 1 S\nreceive C 1\ncode X 4.50\n" +
			"order Bo\nadd 1 B 1\nadd 1 A 6\nadd 1 C 1\nuse 1 X\nplace 1\ncode X 1%\nproduct A z 9.00\nshow 1\nship 1 MAIN\ncancel 1\nshow 1\nstock\ncancel 1\norders sending\norders shipped\n",
			"order 1\norder 1 Bo: placed\n  1 x B b 2.00 = 2.00\n  6 x A a 1.00 = 6.00\n  1 x C c 1.00 = 1.00\ncode X -4.50\nnet 4.50\ntax 10% 0.35\ntax 20% 0.00\ntotal 4.85\n" +
				"parcel 1 from MAIN: 4 A, 1 C\n" +
				"order 1 Bo: shipped\n  4 x A a 1.00 = 4.00\n  1 x C c 1.00 = 1.00\ncode X -4.50\nnet 0.50\ntax 10% 0.00\ntotal 0.50\nparcel 1 from MAIN: 4 A, 1 C\n" +
				"A 2\n  S 2\nB 1\n  S 1\nC 0\nerror: order 1 is shipped\n1 Bo shipped 0.50\n"},
		{"errors of warehouses", "warehouse MAIN\nwarehouse S\nwarehouse S\nreceive A 1 NO\nmove A 1 NO NO\nproduct A a 1.00\nreceive A 1 NO\nreceive A 3\n" +
			"move A 1 NO OTHER\nmove A 9 MAIN NO\nmove A 1 S MAIN\norder Bo\nadd 1 A 2\nship 2 NO\nship 1 NO\nship 1 S\nship 1\nplace 1\nmove A 2 MAIN S\nmove A 1 MAIN S\nmove A 2 S S\nmove A 1 S S\nship 1 S\ncancel 1\nship 1 S\nstock\n",
			"error: warehouse MAIN exists\nerror: warehouse S exists\nerror: no product A\nerror: no product A\nerror: no warehouse NO\n" +
				"error: no warehouse NO\nerror: no warehouse NO\nerror: not enough A in S\norder 1\nerror: no order 2\nerror: no warehouse NO\n" +
				"error: order 1 is draft\nerror: order 1 is draft\nerror: not enough A in MAIN\nerror: not enough A in S\nerror: order 1 has nothing in S\n" +
				"error: order 1 is cancelled\nA 3\n  MAIN 2\n  S 1\n"},
		{"returns", "product A a 1.00 10%\nproduct B b 2.00\nwarehouse S\nreceive A 3\nreceive B 2 S\ncode X 1.00 A\n" +
			"order Bo\nadd 1 B 2\nadd 1 A 3\nuse 1 X\nplace 1\nship 1 MAIN\nreturn 1 B 1\nreturn 1 A 1 S\ncancel 1\nship 1\ncancel 1\n" +
			"return 1 A 1\nreturn 1 B 1\nreturn 1 A 2\nreturn 1 A 1\nreturn 1 A 1\nstock\nshow 1\norders\nbalance Bo\n",
			// The line of A costs 3.00 - 1.00 + 0.20: 0.73, 1.47 and 2.20.
			"order 1\nparcel 1 from MAIN: 3 A\nerror: not enough B was sent\nrefund 0.73\nerror: order 1 has returns\nparcel 2 from S: 2 B\n" +
				"error: order 1 is shipped\nrefund 0.74\nrefund 2.00\nerror: not enough A was sent\nrefund 0.73\nerror: not enough A was sent\n" +
				"A 3\n  MAIN 2\n  S 1\nB 1\n  MAIN 1\n" +
				"order 1 Bo: shipped\n  2 x B b 2.00 = 4.00\n  3 x A a 1.00 = 3.00\ncode X -1.00\nnet 6.00\ntax 10% 0.20\ntotal 6.20\n" +
				"parcel 1 from MAIN: 3 A\nparcel 2 from S: 2 B\nreturned 1 B 2.00\nreturned 3 A 2.20\n1 Bo shipped 6.20\nBo owes 2.00\n"},
		{"errors of returns, in their order", twoProducts + "return 1 NO 1 NO\norder Bo\nadd 1 PEN 1\nreturn 1 NO 1 NO\nreturn 1 NO 1\nplace 1\nreturn 1 PEN 1\n" +
			"ship 1\nreturn 1 APPLE 1\nreturn 1 PEN 2\norder Al\ncancel 2\nreturn 2 PEN 1\n",
			"error: no order 1\norder 1\nerror: no warehouse NO\nerror: order 1 is draft\nerror: order 1 is placed\nparcel 1 from MAIN: 1 PEN\n" +
				"error: order 1 has no APPLE\nerror: not enough PEN was sent\norder 2\nerror: order 2 is cancelled\n"},
		{"the return of a large amount", "product A a 9999999.99 100%\nreceive A 999999\norder Bo\nadd 1 A 999999\nplace 1\nship 1\nreturn 1 A 999998\nreturn 1 A 1\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nrefund 19999999.98\nBo owes nothing\n"},
		{"what customers owe", twoProducts + "customers\nbalance \"Ana Paz\"\npay Bo 1.00\nlimit Bo none\norder \"Ana Paz\"\norder Zoe\norder Bo\norder \"Zoe\"\norder al\n" +
			"add 1 APPLE 2\nadd 2 PEN 1\nadd 4 APPLE 1\ncustomers\nplace 1\nplace 2\nplace 4\npay Bo 2.00\ncustomers\ncancel 2\nbalance Zoe\npay Zoe 1.50\nbalance Zoe\n",
			"error: no customer Ana Paz\nerror: no customer Bo\nerror: no customer Bo\norder 1\norder 2\norder 3\norder 4\norder 5\n" +
				"Ana Paz owes nothing\nBo owes nothing\nZoe owes nothing\nal owes nothing\n" +
				"Ana Paz owes 3.00\nBo is owed 2.00\nZoe owes 3.50\nal owes nothing\nZoe owes 1.50\nZoe owes nothing\n"},
		{"limits", twoProducts + "order Bo\norder Bo\norder Bo\nadd 1 APPLE 2\nadd 2 PEN 1\nadd 3 PEN 2\nlimit Bo 3.00\nplace 1\nplace 2\nplace 3\nstock\n" +
			"pay Bo 1.99\nplace 2\npay Bo 0.01\nplace 2\nlimit Bo 0.00\norder Bo\nadd 4 APPLE 1\nplace 4\nlimit Bo none\nplace 4\nbalance Bo\n",
			"order 1\norder 2\norder 3\nerror: Bo would owe 5.00, over 3.00\nerror: Bo would owe 7.00, over 3.00\nAPPLE 10 (2 reserved)\nPEN 1\n" +
				"error: Bo would owe 3.01, over 3.00\norder 4\nerror: Bo would owe 4.50, over 0.00\nBo owes 4.50\n"},
		{"the example of what is sold by the kilo", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 6.75
receive APPLE 2.750 SOUTH
receive PEN 2.0 SOUTH
order "Ana Paz"
add 1 APPLE 1
add 1 APPLE 0.25
add 1 PEN 2
place 1
ship 1 MAIN
return 1 APPLE 0.50
order Bo
add 2 APPLE 2
place 2
show 1
stock
`, `order 1
parcel 1 from MAIN: 1.25 kg APPLE
refund 0.75
order 2
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE
returned 0.5 kg APPLE 0.75
APPLE 8.75 kg (2 kg reserved)
  MAIN 6 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 2 (2 reserved)
  SOUTH 2 (2 reserved)
`},
		{"kilos in taxes, codes, bulk prices and parts", "product A a 1.00 10% kg\nproduct B b 0.04 kg\nbulk A 2.5 0.50\nwarehouse S\nreceive A 1.2\nreceive A 1.305 S\nreceive B 100\ncode X 10%\n" +
			"order Bo\nadd 1 A 2.499\nadd 1 B 0.125\nshow 1\nadd 1 A 0.006\nuse 1 X\nplace 1\nship 1\ncancel 1\nshow 1\nstock\n",
			"order 1\norder 1 Bo: draft\n  2.499 kg x A a 1.00 = 2.50\n  0.125 kg x B b 0.04 = 0.01\nnet 2.51\ntax 10% 0.25\ntotal 2.76\n" +
				"parcel 1 from MAIN: 1.2 kg A, 0.125 kg B\nparcel 2 from S: 1.305 kg A\nerror: order 1 is shipped\n" +
				"order 1 Bo: shipped\n  2.505 kg x A a 0.50 = 1.25\n  0.125 kg x B b 0.04 = 0.01\ncode X -0.13\nnet 1.13\ntax 10% 0.11\ntotal 1.24\n" +
				"parcel 1 from MAIN: 1.2 kg A, 0.125 kg B\nparcel 2 from S: 1.305 kg A\nA 0 kg\nB 99.875 kg\n  MAIN 99.875 kg\n"},
		{"a product is sold as it was", "product A a 1.00 kg\nproduct B b 1.00\nproduct A x 9.00 5%\nproduct B x 9.00 5% kg\norder Bo\nadd 1 A 1\nadd 1 B 1\nproduct A c 2.00 kg\nproduct B d 3.00\nshow 1\n",
			"error: A is sold by the kilo\nerror: B is sold by the unit\norder 1\norder 1 Bo: draft\n  1 kg x A c 2.00 = 2.00\n  1 x B d 3.00 = 3.00\ntotal 5.00\n"},
		{"where the error of a quantity that is not whole goes", "bulk B 1.5 1.00\nreceive B 1.5 NO\nadd 1 B 1.5\nproduct B b 1.00\nbulk B 1.5 1.00\nreceive B 1.5 NO\nreceive B 1.5\n" +
			"move B 1.5 MAIN NO\nmove B 1.5 MAIN MAIN\nadd 1 B 1.5\norder Bo\nadd 1 NO 1.5\nadd 1 B 1.5\nreturn 1 B 1.5\nadd 1 B 1\nreceive B 1.000\nplace 1\nadd 1 B 1.5\nadd 1 B 1\n" +
			"ship 1\nreturn 1 B 1.5 NO\nreturn 1 NO 1.5\nreturn 1 B 1.5\nreturn 1 B 2\n",
			"error: no product B\nerror: no product B\nerror: no order 1\nerror: B is sold by the unit\nerror: no warehouse NO\nerror: B is sold by the unit\n" +
				"error: no warehouse NO\nerror: B is sold by the unit\nerror: no order 1\norder 1\nerror: no product NO\nerror: B is sold by the unit\nerror: order 1 is draft\n" +
				"error: B is sold by the unit\nerror: order 1 is placed\nparcel 1 from MAIN: 1 B\nerror: no warehouse NO\nerror: order 1 has no NO\nerror: B is sold by the unit\nerror: not enough B was sent\n"},
		{"an order that waits is as if it was placed, but reserves nothing", twoProducts + "order Bo\nadd 1 PEN 1\nadd 1 APPLE 11\nplace 1\nproduct PEN Pen 9.00\nshow 1\nstock\nbalance Bo\n" +
			"ship 1\nadd 1 PEN 1\nremove 1 PEN\nuse 1 none\nreturn 1 PEN 1\norders waiting\norders placed\ncancel 1\nreceive APPLE 5\nshow 1\nbalance Bo\ncancel 1\n",
			"order 1\norder 1 waits for APPLE\norder 1 Bo: waiting\n  1 x PEN Blue pen 2.00 = 2.00\n  11 x APPLE Red apple 1.50 = 16.50\ntotal 18.50\n" +
				"APPLE 10\nPEN 1\nBo owes 18.50\n" + strings.Repeat("error: order 1 is waiting\n", 5) + "1 Bo waiting 18.50\n" +
				"order 1 Bo: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\n  11 x APPLE Red apple 1.50 = 16.50\ntotal 18.50\nBo owes nothing\nerror: order 1 is cancelled\n"},
		{"those that wait are looked at from the first that began to, after receive, return and cancel", "product A a 1.00\nproduct B b 1.00\nreceive A 3\n" +
			strings.Repeat("order Bo\n", 5) + "add 1 A 3\nadd 2 A 2\nadd 3 A 4\nadd 4 A 1\nadd 5 B 1\nadd 5 A 1\nplace 1\nplace 4\nplace 3\nplace 2\nplace 5\n" +
			"ship 1\nreturn 1 A 1\nreceive A 3\nreceive A 1\ncancel 2\nreceive B 1\ncancel 4\norders waiting\nstock\n",
			"order 1\norder 2\norder 3\norder 4\norder 5\norder 4 waits for A\norder 3 waits for A\norder 2 waits for A\norder 5 waits for B\n" +
				"parcel 1 from MAIN: 3 A\nrefund 1.00\norder 4 placed\norder 2 placed\norder 3 placed\norder 5 placed\nA 5 (5 reserved)\nB 1 (1 reserved)\n"},
		{"cancelling lets several go, over a limit put later", "product A a 1.00\nreceive A 5\norder Al\nadd 1 A 5\nplace 1\norder Bo\nadd 2 A 2\nplace 2\norder Bo\nadd 3 A 3\nplace 3\n" +
			"limit Bo 5.00\norder Bo\nadd 4 A 1\nplace 4\nlimit Bo 0.00\ncancel 1\norders\n",
			"order 1\norder 2\norder 2 waits for A\norder 3\norder 3 waits for A\norder 4\nerror: Bo would owe 6.00, over 5.00\norder 2 placed\norder 3 placed\n" +
				"1 Al cancelled 5.00\n2 Bo placed 2.00\n3 Bo placed 3.00\n4 Bo draft 1.00\n"},
		{"a long line", "order " + strings.Repeat("x", 100_000) + "\n", "order 1\n"},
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
		"stock", "  stock  ", "orders", "orders  cancelled", `order "a  b"`, `order " "`, "order #1", "order é",
		"product T-SHIRT2 x 0.05", "product A- x 9999999.99", `product A "x y"   1200.00`,
		"receive A 999999", "add 1 A 1", "remove 1 A", "place 999999", "ship 1", "cancel 1", "show 1",
		"product A x 1.00 0%", "product A x 1.00 100%", "bulk A 1 0.01", "code X-1 1%", "code X 100% A", "code X 0.01 A B-2 A", "use 1 X", "use 1 none",
		"warehouse S-1", "receive A 1 S", "move A 1 S S", "ship 1 S", "orders sending",
		"return 1 A 1", "return 1 A 1 S", "pay Bo 0.01", `pay "Ana Paz" 1.00`, "balance Bo", "customers", "limit Bo 0.00", "limit none none",
		"product A x 1.00 kg", "product A x 1.00 5% kg", "product A kg 1.00 kg", "receive A 1.0", "receive A 0.5", "receive A 0.001", "receive A 999999.999", "add 1 A 1.50",
		"bulk A 2.5 1.00", "move A 0.125 S T", "return 1 A 2.5 S", "orders waiting",
	}
	for _, line := range good {
		if _, ok := readCommand(line); !ok {
			t.Errorf("does not read %q", line)
		}
	}
	bad := []string{
		"what", "Stock", "stock 1", `"stock"`, "stock\t", "orders lost", "orders Draft", `orders "draft"`, "orders draft draft",
		"order", `order ""`, "order a b", `order "a`, `order a"`, `order a"b"`, `order "a"b`, `order "a""b"`, `order "a" "`,
		"product A x 0.00", "product A x 1", "product A x 1.5", "product A x 01.50", "product A x 00.50", "product A x .50",
		"product A x 1.500", "product A x 10000000.00", "product A x -1.00", `product A x "1.00"`, "product A x",
		"product a x 1.00", "product 1A x 1.00", "product -A x 1.00", "product A_B x 1.00", `product "A" x 1.00`, "product A x 1.00 y",
		"receive A 0", "receive A 01", "receive A 1000000", "receive A +1", "receive A", `receive A "1"`,
		"add 0 A 1", "add 1 A", "add 1 A 1 1", "remove 1", "remove A 1", "place", "place x", "ship 1 2", "cancel", "show", `show "1"`,
		"product A x 1.00 101%", "product A x 1.00 01%", "product A x 1.00 00%", "product A x 1.00 10", "product A x 1.00 1.5%", "product A x 1.00 -1%",
		`product A x 1.00 "1%"`, "product A x 1.00 %", "product A x 1.00 1% 1%", "product A x 10%",
		"bulk A 0 1.00", "bulk A 1", "bulk A 1 0.00", "bulk A 1 10%", "bulk A 1 1.00 1", "bulk a 1 1.00",
		"code", "code X", "code X 0%", "code X 101%", "code X 0.00", "code X 10", "code x 1%", "code none 1%", "code X A", "code X 1% a", `code X "1%"`, `code X 1% "A"`,
		"use 1", "use 1 x", "use X 1", "use 1 X Y", "use 1 None", `use 1 "none"`, `use 1 "X"`, "use 1 none none", "use none",
		"warehouse", "warehouse s", "warehouse S T", `warehouse "S"`, "receive A 1 s", "receive A 1 S T", "receive A S",
		"move A 1 S", "move A S T", "move A 0 S T", "move A 1 S T U", "ship 1 s", "ship S", "ship 1 S T", `ship 1 "S"`,
		"return 1 A", "return 1 A 0", "return A 1", "return 1 A 1 s", "return 1 A 1 S T", "pay Bo", "pay Bo 0.00", "pay Bo 1", "pay Bo none", "pay 1.00",
		"balance", "balance Ana Paz", "customers 1", "limit Bo", "limit Bo -1.00", "limit Bo None", `limit Bo "none"`, "limit Bo none 1.00",
		"product A x kg", "product A x 1.00 kg 5%", "product A x 1.00 KG", `product A x 1.00 "kg"`, "product A x 1.00 5% kg kg", "product A x 1.00 kg kg", "product A x 1.00 5% 5% kg",
		"receive A 0.0", "receive A 0.000", "receive A 1.", "receive A .5", "receive A 00.5", "receive A 01.5", "receive A 1.2345", "receive A 1000000.5", "receive A 1.5.5",
		"receive A 1,5", "receive A 1.5kg", "receive A 1.5 kg", `receive A "1.5"`, "add 1.5 A 1", "place 1.0",
	}
	for _, line := range bad {
		if c, ok := readCommand(line); ok {
			t.Errorf("reads %q as %#v", line, c)
		}
	}
}

func randomCommand() string {
	skus := []string{"A", "B", "C"}
	sku, order, qty := skus[rand.Intn(len(skus))], 1+rand.Intn(5), 1+rand.Intn(9)
	code := []string{"X", "Y"}[rand.Intn(2)]
	// C is sold by the kilo, and the others, which are not, are sometimes asked for as if they were.
	amount, unit := strconv.Itoa(qty), ""
	if sku == "C" || rand.Intn(10) == 0 {
		amount = fmt.Sprintf("%d.%d", rand.Intn(9), 1+rand.Intn(999))
	}
	if sku == "C" {
		unit = " kg"
	}
	warehouse := func() string { return []string{"MAIN", "S", "E"}[rand.Intn(3)] }
	customer := []string{"Al", "Bo"}[rand.Intn(2)]
	switch rand.Intn(28) {
	case 22, 23, 24:
		return fmt.Sprintf("return %d %s %s %s", order, sku, amount, warehouse())
	case 25:
		return fmt.Sprintf("pay %s %d.%d7", customer, qty, qty)
	case 26:
		return fmt.Sprintf("limit %s %d.00", customer, qty*20)
	case 27:
		return fmt.Sprintf("limit %s none", customer)
	case 17:
		return "warehouse " + warehouse()
	case 18:
		return fmt.Sprintf("move %s %s %s %s", sku, amount, warehouse(), warehouse())
	case 19:
		return fmt.Sprintf("receive %s %s %s", sku, amount, warehouse())
	case 20, 21:
		return fmt.Sprintf("ship %d %s", order, warehouse())
	case 0:
		return fmt.Sprintf("product %s n%d %d.%d5 %d%%%s", sku, qty, qty, qty, rand.Intn(3)*7, unit)
	case 12:
		return fmt.Sprintf("bulk %s %s 0.%d3", sku, amount, qty)
	case 13:
		return fmt.Sprintf("code %s %d%% %s", code, 1+rand.Intn(100), sku)
	case 14:
		return fmt.Sprintf("code %s %d.%d1", code, qty*3, qty)
	case 15:
		return fmt.Sprintf("use %d %s", order, code)
	case 16:
		return fmt.Sprintf("use %d none", order)
	case 1, 2:
		return fmt.Sprintf("receive %s %s", sku, amount)
	case 3:
		return "order " + customer
	case 4, 5, 6:
		return fmt.Sprintf("add %d %s %s", order, sku, amount)
	case 7:
		return fmt.Sprintf("remove %d %s", order, sku)
	case 8, 9:
		return fmt.Sprintf("place %d", order)
	case 10:
		return fmt.Sprintf("ship %d", order)
	default:
		return fmt.Sprintf("cancel %d", order)
	}
}

// all is everything that can be seen of the shop.
func all(s *Shop) string {
	var b strings.Builder
	b.WriteString(s.stock())
	fmt.Fprintln(&b, s.codes)
	b.WriteString(s.balances())
	for _, name := range slices.Sorted(maps.Keys(s.customers)) {
		fmt.Fprintln(&b, s.customers[name].limit)
	}
	for _, o := range s.orders {
		shown, err := s.show(Show{Order: o.number})
		fmt.Fprint(&b, shown, err)
	}
	return b.String()
}

// Whatever the commands, what each warehouse has reserved is what the orders have to send from it, there is enough for it, and an
// error changes nothing. Of what is sold by the unit all is whole. The orders that wait are those of which there is not enough. What has left and what has to leave is what the order has.
// What an order costs no longer changes when it is not a draft, but when it is cancelled with a part sent; no line costs less than
// nothing, and it all adds up.
func TestRandomCommands(t *testing.T) {
	for range 300 {
		s := New()
		var script []string
		closed := map[int]string{}
		for range 80 {
			command, before := randomCommand(), all(s)
			script = append(script, command)
			sending := map[int]bool{}
			for _, o := range s.orders {
				sending[o.number] = o.state == Sending
			}
			_, err := s.Do(command)
			if after := all(s); err != nil && after != before {
				t.Fatalf("%v, and it changed:\n%s\nto:\n%s\nafter:\n%s", err, before, after, strings.Join(script, "\n"))
			}
			type place struct {
				sku SKU
				at  Warehouse
			}
			reserved := map[place]Qty{}
			for _, o := range s.orders {
				if waits := o.state == Waiting; waits != slices.Contains(s.waiting, o) {
					t.Fatalf("order %d is %s, and among those that wait: %t, after:\n%s", o.number, o.state, !waits, strings.Join(script, "\n"))
				}
				if o.state != Waiting {
					continue
				}
				if _, _, enough := s.parcelsFor(o.lines); enough {
					t.Fatalf("order %d waits, and there is enough, after:\n%s", o.number, strings.Join(script, "\n"))
				}
			}
			for _, o := range s.orders {
				b := s.bill(o)
				if was, ok := closed[o.number]; ok && was != b.String() && !(sending[o.number] && command == fmt.Sprintf("cancel %d", o.number)) {
					t.Fatalf("order %d was:\n%s\nand is:\n%s\nafter:\n%s", o.number, was, b, strings.Join(script, "\n"))
				}
				if o.state != Draft {
					closed[o.number] = b.String()
				}
				var costs Money
				for _, l := range b.lines {
					costs += l.cost()
					if l.taken < 0 || l.net() < 0 {
						t.Fatalf("the code takes %d of %+v after:\n%s", l.taken, l, strings.Join(script, "\n"))
					}
				}
				if costs != b.net()+b.taken() {
					t.Fatalf("it does not add up:\n%s\nafter:\n%s", b, strings.Join(script, "\n"))
				}
				parts := map[SKU]Qty{}
				for _, p := range o.sent {
					for _, l := range p.lines {
						parts[l.sku] += l.qty
					}
				}
				for _, p := range o.toSend {
					for _, l := range p.lines {
						parts[l.sku] += l.qty
						reserved[place{l.sku, p.from}] += l.qty
					}
				}
				var want State
				switch {
				case len(o.toSend) > 0 && len(o.sent) > 0:
					want = Sending
				case len(o.toSend) > 0:
					want = Placed
				case len(o.sent) > 0:
					want = Shipped
				default: // it has no parts
					if o.state != Draft && o.state != Waiting && o.state != Cancelled {
						t.Fatalf("order %d is %s without parcels after:\n%s", o.number, o.state, strings.Join(script, "\n"))
					}
					continue
				}
				has := map[SKU]Qty{}
				for _, l := range b.lines {
					has[l.sku] = l.qty
				}
				if o.state != want || !maps.Equal(parts, has) {
					t.Fatalf("order %d is %s with %v, and its parcels, %v, after:\n%s", o.number, o.state, has, parts, strings.Join(script, "\n"))
				}
			}
			for sku, p := range s.products {
				for _, w := range s.warehouses {
					if there := *p.at(w); there.reserved != reserved[place{sku, w}] || there.free() < 0 || p.unit.allows(sku, there.there) != nil {
						t.Fatalf("%s in %s: %+v, but the orders reserve %d, after:\n%s", sku, w, there, reserved[place{sku, w}], strings.Join(script, "\n"))
					}
				}
			}
		}
	}
}

// Whatever the prices, the discount and the parts in which it comes back, all that comes back gives back all that was paid.
func TestReturningAllGivesBackAll(t *testing.T) {
	for range 500 {
		var script strings.Builder
		fmt.Fprintf(&script, "code X %d%%\norder Bo\nuse 1 X\n", 1+rand.Intn(100))
		left := map[string]Qty{}
		for _, sku := range []string{"A", "B", "C"} {
			left[sku] = Qty(1+rand.Intn(20)) * one
			unit := ""
			if sku == "C" {
				left[sku], unit = Qty(1+rand.Intn(20_000)), " kg"
			}
			fmt.Fprintf(&script, "product %s x %d.%02d %d%%%s\nreceive %s %s\nadd 1 %s %s\n",
				sku, rand.Intn(5), 1+rand.Intn(99), rand.Intn(101), unit, sku, left[sku], sku, left[sku])
		}
		script.WriteString("place 1\nship 1\n")
		for sku, n := range left {
			for n > 0 {
				back := Qty(1 + rand.Intn(int(n)))
				if sku != "C" {
					back = (back + one - 1) / one * one
				}
				fmt.Fprintf(&script, "return 1 %s %s\n", sku, back)
				n -= back
			}
		}
		got := answers(t, script.String()+"balance Bo\nstock\n")
		want := fmt.Sprintf("Bo owes nothing\nA %s\nB %s\nC %s kg\n", left["A"], left["B"], left["C"])
		if !strings.HasSuffix(got, want) || strings.Contains(got, "error") {
			t.Fatalf("got:\n%s\nafter:\n%s", got, script.String())
		}
	}
}

// cents reads an amount as it is written.
func cents(t *testing.T, amount string) Money {
	t.Helper()
	n, err := strconv.ParseInt(strings.Replace(strings.TrimSpace(amount), ".", "", 1), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return Money(n)
}

// Whatever the commands, what each customer owes is the total of their orders that count, less all the refunds that were written
// and all that they paid; and placing an order never takes them over their limit.
func TestWhatCustomersOwe(t *testing.T) {
	for range 300 {
		s := New()
		var script []string
		settled := map[string]Money{} // refunds and payments
		for range 120 {
			command := randomCommand()
			script = append(script, command)
			answer, err := s.Do(command)
			if err != nil {
				continue
			}
			words := strings.Fields(command)
			switch words[0] {
			case "return":
				n, _ := strconv.Atoi(words[1])
				settled[s.orders[n-1].customer] += cents(t, strings.TrimPrefix(strings.SplitN(answer, "\n", 2)[0], "refund "))
			case "pay":
				settled[words[1]] += cents(t, words[2])
			case "place":
				n, _ := strconv.Atoi(words[1])
				if c := s.customers[s.orders[n-1].customer]; c.owes() > c.limit {
					t.Fatalf("%s owes %s, over %s, after:\n%s", c.name, c.owes(), c.limit, strings.Join(script, "\n"))
				}
			}
			want := map[string]Money{}
			for _, o := range s.orders {
				if o.state == Waiting || o.state == Placed || o.state == Sending || o.state == Shipped {
					want[o.customer] += s.bill(o).total()
				}
			}
			for name, c := range s.customers {
				if c.owes() != want[name]-settled[name] {
					t.Fatalf("%s owes %d, and not %d, after:\n%s", name, c.owes(), want[name]-settled[name], strings.Join(script, "\n"))
				}
			}
		}
	}
}
