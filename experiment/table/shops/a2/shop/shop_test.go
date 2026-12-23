package shop

import (
	"fmt"
	"math/rand"
	"reflect"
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

// amount reads what the shop writes of some money.
func amount(t *testing.T, s string) cents {
	t.Helper()
	n, err := strconv.ParseInt(strings.Replace(s, ".", "", 1), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return cents(n)
}

// two products, with 10 apples and 5 pens.
const goods = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 5
`

// those two, with 6 apples in MAIN, 4 in SOUTH and 3 in NORTH, and 5 pens in SOUTH.
const spread = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
warehouse SOUTH
warehouse NORTH
receive APPLE 6
receive APPLE 4 SOUTH
receive APPLE 3 NORTH
receive PEN 5 SOUTH
`

// those two, with taxes and a bulk price, 20 more apples, and a code.
const taxed = goods + `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 20
bulk APPLE 10 1.25
code SPRING 10%
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"lines that are nothing", "\n   \n# stock\n  #x \"\n", ""},
		{"no end of the last line", "order Bo", "order 1\n"},
		{"show and orders", goods + "order \"Ana Paz\"\norder Bo\nadd 1 APPLE 2\nadd 1 PEN 1\nplace 1\nshow 1\nshow 2\norders\norders placed\norders shipped\n",
			"order 1\norder 2\norder 1 Ana Paz: placed\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 5.00\n" +
				"order 2 Bo: draft\ntotal 0.00\n1 Ana Paz placed 5.00\n2 Bo draft 0.00\n1 Ana Paz placed 5.00\n"},
		{"stock, by the code of each character", "product B x 1.00\nproduct AB x 1.00\nproduct A1 x 1.00\nproduct A-B x 1.00\nproduct A x 1.00\nstock\n",
			"A 0\nA-B 0\nA1 0\nAB 0\nB 0\n"},
		{"another name and price keep the stock", goods + "product PEN Pen 0.05\nstock\n", "APPLE 10\nPEN 5\n"},
		{"reserve and ship", goods + "order Bo\nadd 1 APPLE 3\nplace 1\nstock\nship 1\nstock\n",
			"order 1\nAPPLE 10 (3 reserved)\nPEN 5\nparcel 1 from MAIN: 3 APPLE\nAPPLE 7\nPEN 5\n"},
		{"cancel ends what is reserved", goods + "order Bo\nadd 1 APPLE 3\nplace 1\ncancel 1\nstock\norders\n",
			"order 1\nAPPLE 10\nPEN 5\n1 Bo cancelled 4.50\n"},
		{"the same SKU is one line, and a removed one goes to the end", goods +
			"order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 APPLE 2\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  3 x APPLE Red apple 1.50 = 4.50\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 6.50\n" +
				"order 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 3.50\n"},
		{"names and prices stay when it is no longer a draft", goods +
			"order Draft\norder Placed\norder Cancelled\norder Both\nadd 1 PEN 1\nadd 2 PEN 1\nadd 3 PEN 1\nadd 4 PEN 1\nplace 2\ncancel 3\nplace 4\n" +
			"product PEN New 3.00\ncancel 4\nship 2\norders\nshow 1\nshow 3\n",
			"order 1\norder 2\norder 3\norder 4\nparcel 1 from MAIN: 1 PEN\n1 Draft draft 3.00\n2 Placed shipped 2.00\n3 Cancelled cancelled 2.00\n4 Both cancelled 2.00\n" +
				"order 1 Draft: draft\n  1 x PEN New 3.00 = 3.00\ntotal 3.00\n" +
				"order 3 Cancelled: cancelled\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n"},
		{"no order, before the rest", "add 7 APPLE 1\nremove 7 APPLE\nplace 7\nship 7\ncancel 7\nshow 7\n", strings.Repeat("error: no order 7\n", 6)},
		{"no product, before the state", goods + "receive X 1\norder Bo\nadd 1 X 1\ncancel 1\nadd 1 X 1\nadd 1 PEN 1\n",
			"error: no product X\norder 1\nerror: no product X\nerror: no product X\nerror: order 1 is cancelled\n"},
		{"not in its state", goods + "order Bo\nship 1\nplace 1\nremove 1 PEN\nadd 1 PEN 1\nplace 1\nplace 1\nremove 1 X\nadd 1 PEN 1\nship 1\nship 1\ncancel 1\nplace 1\n",
			"order 1\nerror: order 1 is draft\nerror: order 1 is empty\nerror: order 1 has no PEN\nerror: order 1 is placed\nerror: order 1 is placed\n" +
				"error: order 1 is placed\nparcel 1 from MAIN: 1 PEN\nerror: order 1 is shipped\nerror: order 1 is shipped\nerror: order 1 is shipped\n"},
		{"not enough, the first in the order of the lines", goods + "order A\nadd 1 APPLE 8\nplace 1\norder B\nadd 2 PEN 5\nadd 2 APPLE 3\nplace 2\norder C\nadd 3 PEN 6\nadd 3 APPLE 3\nplace 3\nstock\n",
			"order 1\norder 2\norder 2 waits for APPLE\norder 3\norder 3 waits for PEN\nAPPLE 10 (8 reserved)\nPEN 5\n"},
		{"the largest amounts", "product A x 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\norders\n", "order 1\n1 Bo draft 19999979980000.02\n"},
		{"taxes, bulk and a code", taxed + "order \"Ana Paz\"\nadd 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\nshow 1\norders\n",
			"order 1\norder 1 Ana Paz: placed\n  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n1 Ana Paz placed 17.03\n"},
		{"a tax with no code, and one that is left out is 0%", taxed + "order Bo\nadd 1 PEN 1\nadd 1 APPLE 1\nproduct APPLE a 1.00\nshow 1\nproduct PEN p 1.00\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE a 1.00 = 1.00\nnet 3.00\ntax 21% 0.42\ntotal 3.42\n" +
				"order 1 Bo: draft\n  1 x PEN p 1.00 = 1.00\n  1 x APPLE a 1.00 = 1.00\ntotal 2.00\n"},
		{"a code that takes nothing, and none", taxed + "order Bo\nuse 1 SPRING\nshow 1\nuse 1 none\nshow 1\n",
			"order 1\norder 1 Bo: draft\ncode SPRING -0.00\nnet 0.00\ntotal 0.00\norder 1 Bo: draft\ntotal 0.00\n"},
		{"the bulk of the largest quantity reached, which product keeps", "product A a 5.00\nbulk A 10 3.00\nbulk A 5 4.00\nbulk A 20 9.00\nbulk A 10 2.00\nproduct A a 6.00\n" +
			"order Bo\nadd 1 A 4\norders\nadd 1 A 1\norders\nadd 1 A 5\norders\nadd 1 A 10\norders\n",
			"order 1\n1 Bo draft 24.00\n1 Bo draft 20.00\n1 Bo draft 20.00\n1 Bo draft 180.00\n"},
		{"an amount goes through its lines in the order they were added", "product A a 1.00 10%\nproduct B b 2.00 20%\nproduct C c 3.00 30%\ncode X 2.50 A C\n" +
			"order Bo\nadd 1 C 1\nadd 1 B 1\nadd 1 A 1\nuse 1 X\nshow 1\ncode X 3.50 A C\nshow 1\ncode X 9.00 A C\nshow 1\n",
			"order 1\n" + strings.Join([]string{"",
				"code X -2.50\nnet 3.50\ntax 10% 0.10\ntax 20% 0.40\ntax 30% 0.15\ntotal 4.15\n",
				"code X -3.50\nnet 2.50\ntax 10% 0.05\ntax 20% 0.40\ntax 30% 0.00\ntotal 2.95\n",
				"code X -4.00\nnet 2.00\ntax 10% 0.00\ntax 20% 0.40\ntax 30% 0.00\ntotal 2.40\n",
			}, "order 1 Bo: draft\n  1 x C c 3.00 = 3.00\n  1 x B b 2.00 = 2.00\n  1 x A a 1.00 = 1.00\n")},
		{"a percent and a tax are rounded in each line", "product A a 0.05 10%\nproduct B b 0.05 10%\ncode X 10%\norder Bo\nadd 1 A 1\nadd 1 B 1\nshow 1\nuse 1 X\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\nnet 0.10\ntax 10% 0.02\ntotal 0.12\n" +
				"order 1 Bo: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\ncode X -0.02\nnet 0.08\ntax 10% 0.00\ntotal 0.08\n"},
		{"all of the bill stays when it is no longer a draft", taxed + "order A\norder B\norder C\n" +
			"add 1 APPLE 10\nadd 2 APPLE 10\nadd 3 APPLE 10\nuse 1 SPRING\nuse 2 SPRING\nuse 3 SPRING\nplace 2\ncancel 3\n" +
			"product APPLE a 9.00 50%\nbulk APPLE 10 2.00\ncode SPRING 1.00 PEN\norders\n",
			"order 1\norder 2\norder 3\n1 A draft 30.00\n2 B placed 12.38\n3 C cancelled 12.38\n"},
		{"what is wrong with bulk, code and use", "bulk X 1 1.00\ncode C 5% X Y\n" + goods + "code C 5% APPLE Y X\nuse 1 C\norder Bo\nuse 1 C\ncancel 1\nuse 1 C\ncode C 5%\nuse 1 C\nuse 1 none\n",
			"error: no product X\nerror: no product X\nerror: no product Y\nerror: no order 1\norder 1\nerror: no code C\nerror: no code C\n" +
				"error: order 1 is cancelled\nerror: order 1 is cancelled\n"},
		{"the largest amounts, with a tax", "product A x 9999999.99 100%\norder Bo\n" + strings.Repeat("add 1 A 999999\n", 200) + "orders\n", "order 1\n1 Bo draft 3999995996000004.00\n"},
		{"stock in each warehouse that has some, in the order they were made", spread + "product X x 1.00\nmove APPLE 4 SOUTH NORTH\nstock\n",
			"APPLE 13\n  MAIN 6\n  NORTH 7\nPEN 5\n  SOUTH 5\nX 0\n"},
		{"a line is reserved whole in the first warehouse that can", "product A a 1.00\nwarehouse W\nwarehouse V\nreceive A 2 MAIN\nreceive A 5 W\nreceive A 9 V\n" +
			"order Bo\nadd 1 A 3\nplace 1\nstock\norder Bo\nadd 2 A 3\nplace 2\nstock\n",
			"order 1\nA 16 (3 reserved)\n  MAIN 2\n  W 5 (3 reserved)\n  V 9\norder 2\nA 16 (6 reserved)\n  MAIN 2\n  W 5 (3 reserved)\n  V 9 (3 reserved)\n"},
		{"else in all that have some, and it leaves in parts", spread + "order Bo\nadd 1 PEN 1\nadd 1 APPLE 8\nplace 1\nstock\nship 1 NORTH\nship 1 SOUTH\nstock\nship 1 SOUTH\norders sending\norders shipped\n" +
			"ship 1\nshow 1\nship 1 MAIN\ncancel 1\nstock\n",
			"order 1\nAPPLE 13 (8 reserved)\n  MAIN 6 (6 reserved)\n  SOUTH 4 (2 reserved)\n  NORTH 3\nPEN 5 (1 reserved)\n  SOUTH 5 (1 reserved)\n" +
				"error: order 1 has nothing in NORTH\nparcel 1 from SOUTH: 1 PEN, 2 APPLE\n" +
				"APPLE 11 (6 reserved)\n  MAIN 6 (6 reserved)\n  SOUTH 2\n  NORTH 3\nPEN 4\n  SOUTH 4\n" +
				"error: order 1 has nothing in SOUTH\n1 Bo sending 14.00\nparcel 2 from MAIN: 6 APPLE\n" +
				"order 1 Bo: shipped\n  1 x PEN Blue pen 2.00 = 2.00\n  8 x APPLE Red apple 1.50 = 12.00\ntotal 14.00\n" +
				"parcel 1 from SOUTH: 1 PEN, 2 APPLE\nparcel 2 from MAIN: 6 APPLE\n" +
				"error: order 1 is shipped\nerror: order 1 is shipped\nAPPLE 5\n  SOUTH 2\n  NORTH 3\nPEN 4\n  SOUTH 4\n"},
		{"ship sends a parcel from each warehouse", spread + "order Bo\nadd 1 APPLE 13\nadd 1 PEN 2\nplace 1\nship 1\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nparcel 2 from SOUTH: 4 APPLE, 2 PEN\nparcel 3 from NORTH: 3 APPLE\n"},
		{"cancel of what has not left, at the prices and with the code of before", "product A a 1.00 10%\nproduct B b 2.00 20%\nproduct C c 3.00\nbulk A 5 0.50\nwarehouse W\n" +
			"receive A 2\nreceive A 4 W\nreceive B 1\nreceive C 1 W\ncode X 1.20\norder Bo\nadd 1 B 1\nadd 1 A 6\nadd 1 C 1\nuse 1 X\nplace 1\nshow 1\nship 1 W\n" +
			"code X 50%\nproduct A z 9.00 50%\ncancel 1\nshow 1\nstock\ncancel 1\norders\n",
			"order 1\norder 1 Bo: placed\n  1 x B b 2.00 = 2.00\n  6 x A a 0.50 = 3.00\n  1 x C c 3.00 = 3.00\ncode X -1.20\nnet 6.80\ntax 10% 0.30\ntax 20% 0.16\ntotal 7.26\n" +
				"parcel 1 from W: 4 A, 1 C\norder 1 Bo: shipped\n  4 x A a 0.50 = 2.00\n  1 x C c 3.00 = 3.00\ncode X -1.20\nnet 3.80\ntax 10% 0.08\ntotal 3.88\n" +
				"parcel 1 from W: 4 A, 1 C\nA 2\n  MAIN 2\nB 1\n  MAIN 1\nC 0\nerror: order 1 is shipped\n1 Bo shipped 3.88\n"},
		{"what is reserved does not move", spread + "order Bo\nadd 1 APPLE 4\nplace 1\nmove APPLE 3 MAIN SOUTH\nmove APPLE 3 MAIN MAIN\nmove APPLE 2 MAIN MAIN\nmove APPLE 2 MAIN SOUTH\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nerror: not enough APPLE in MAIN\nAPPLE 13 (4 reserved)\n  MAIN 4 (4 reserved)\n  SOUTH 6\n  NORTH 3\nPEN 5\n  SOUTH 5\n"},
		{"what is wrong with warehouses", "warehouse MAIN\nreceive A 1 W\nmove A 1 V W\nproduct A a 1.00\nreceive A 1 W\nmove A 1 V W\nmove A 1 MAIN W\nwarehouse W\nwarehouse W\nmove A 1 MAIN W\n" +
			"ship 1 V\norder Bo\nship 1 V\nship 1 W\nadd 1 A 1\nplace 1\nstock\n",
			"error: warehouse MAIN exists\nerror: no product A\nerror: no product A\nerror: no warehouse W\nerror: no warehouse V\nerror: no warehouse W\n" +
				"error: warehouse W exists\nerror: not enough A in MAIN\nerror: no order 1\norder 1\nerror: no warehouse V\nerror: order 1 is draft\norder 1 waits for A\nA 0\n"},
		{"returns give back what was paid, to the last cent", "product A a 1.00 10%\nproduct B b 2.00\nwarehouse W\nreceive A 3\nreceive B 1\ncode X 1.00 A\n" +
			"order Bo\nadd 1 B 1\nadd 1 A 3\nuse 1 X\nplace 1\nship 1\nreturn 1 A 1 W\nreturn 1 A 1\nreturn 1 B 1\nreturn 1 A 1 W\nreturn 1 A 1\nshow 1\nstock\norders\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 1 B, 3 A\nrefund 0.73\nrefund 0.74\nrefund 2.00\nrefund 0.73\nerror: not enough A was sent\n" +
				"order 1 Bo: shipped\n  1 x B b 2.00 = 2.00\n  3 x A a 1.00 = 3.00\ncode X -1.00\nnet 4.00\ntax 10% 0.20\ntotal 4.20\n" +
				"parcel 1 from MAIN: 1 B, 3 A\nreturned 1 B 2.00\nreturned 3 A 2.20\n" +
				"A 3\n  MAIN 1\n  W 2\nB 1\n  MAIN 1\n1 Bo shipped 4.20\nBo owes nothing\n"},
		{"returns of an order that is sending", spread + "order Bo\nadd 1 APPLE 8\nadd 1 PEN 1\nplace 1\nship 1 MAIN\nreturn 1 PEN 1\nreturn 1 APPLE 7\nreturn 1 APPLE 2\nreturn 1 APPLE 5\n" +
			"cancel 1\nship 1\nreturn 1 APPLE 6\ncancel 1\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nerror: not enough PEN was sent\nerror: not enough APPLE was sent\nrefund 3.00\nerror: not enough APPLE was sent\n" +
				"error: order 1 has returns\nparcel 2 from SOUTH: 2 APPLE, 1 PEN\nrefund 9.00\nerror: order 1 is shipped\nBo owes 2.00\n"},
		{"what is wrong with return, in order", goods + "return 1 X 1 W\norder Bo\nreturn 1 X 1 W\nreturn 1 X 1\nadd 1 PEN 1\nplace 1\nreturn 1 X 1\nship 1\nreturn 1 APPLE 1\nreturn 1 PEN 2\norder Bo\ncancel 2\nreturn 2 X 1\n",
			"error: no order 1\norder 1\nerror: no warehouse W\nerror: order 1 is draft\nerror: order 1 is placed\nparcel 1 from MAIN: 1 PEN\n" +
				"error: order 1 has no APPLE\nerror: not enough PEN was sent\norder 2\nerror: order 2 is cancelled\n"},
		{"the largest refunds", "product A x 9999999.99 100%\nreceive A 999999\norder Bo\nadd 1 A 999999\nplace 1\nship 1\nreturn 1 A 999998\nreturn 1 A 1\n",
			"order 1\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nrefund 19999999.98\n"},
		{"what each customer owes", goods + "order bo\norder \"Ana Paz\"\norder Zoe\norder \"bo\"\nadd 1 PEN 1\nadd 2 PEN 1\nadd 4 APPLE 1\nbalance bo\nplace 1\nplace 4\nplace 2\ncancel 3\n" +
			"balance bo\npay bo 1.00\npay \"Ana Paz\" 2.00\ncustomers\ncancel 2\ncancel 1\ncustomers\nlimit Eva 1.00\npay Eva 1.00\nbalance Eva\n",
			"order 1\norder 2\norder 3\norder 4\nbo owes nothing\nbo owes 3.50\nAna Paz owes nothing\nZoe owes nothing\nbo owes 2.50\n" +
				"Ana Paz is owed 2.00\nZoe owes nothing\nbo owes 0.50\n" + strings.Repeat("error: no customer Eva\n", 3)},
		{"a limit", goods + "order \"Ana Paz\"\norder \"Ana Paz\"\nadd 1 PEN 1\nadd 2 PEN 6\nlimit \"Ana Paz\" 0.00\nplace 1\nlimit \"Ana Paz\" 2.00\nplace 1\nplace 2\nremove 2 PEN\nadd 2 PEN 2\n" +
			"place 2\nstock\npay \"Ana Paz\" 3.99\nplace 2\npay \"Ana Paz\" 0.01\nplace 2\norder \"Ana Paz\"\nadd 3 PEN 1\nplace 3\nlimit \"Ana Paz\" none\nplace 3\nbalance \"Ana Paz\"\n",
			"order 1\norder 2\nerror: Ana Paz would owe 2.00, over 0.00\nerror: Ana Paz would owe 14.00, over 2.00\nerror: Ana Paz would owe 6.00, over 2.00\nAPPLE 10\nPEN 5 (1 reserved)\n" +
				"error: Ana Paz would owe 2.01, over 2.00\norder 3\nerror: Ana Paz would owe 4.00, over 2.00\nAna Paz owes 4.00\n"},
		{"by the kilo", "product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\nstock\nwarehouse SOUTH\nreceive APPLE 6.75\nreceive APPLE 2.750 SOUTH\nreceive PEN 2.00\n" +
			"order \"Ana Paz\"\nadd 1 APPLE 1.25\nadd 1 PEN 2.0\nplace 1\nship 1\nreturn 1 APPLE 0.50\nshow 1\norder Bo\nadd 2 APPLE 2\nplace 2\nstock\n",
			"APPLE 0 kg\nPEN 0\norder 1\nparcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nrefund 0.75\n" +
				"order 1 Ana Paz: shipped\n  1.25 kg x APPLE Red apple 1.50 = 1.88\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.88\n" +
				"parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nreturned 0.5 kg APPLE 0.75\norder 2\n" +
				"APPLE 8.75 kg (2 kg reserved)\n  MAIN 6 kg (2 kg reserved)\n  SOUTH 2.75 kg\nPEN 0\n"},
		{"a bulk price and a tax by the kilo", "product A a 1.00 10% kg\nbulk A 2.5 0.50\norder Bo\nadd 1 A 2.499\nshow 1\nadd 1 A 0.001\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  2.499 kg x A a 1.00 = 2.50\nnet 2.50\ntax 10% 0.25\ntotal 2.75\n" +
				"order 1 Bo: draft\n  2.5 kg x A a 0.50 = 1.25\nnet 1.25\ntax 10% 0.13\ntotal 1.38\n"},
		{"a product is sold as it was", "product A a 1.00 kg\nproduct B b 1.00\nproduct A x 2.00 5%\nproduct B x 2.00 5% kg\nproduct A a 3.00 kg\norder Bo\nadd 1 A 1\nadd 1 B 1\nshow 1\n",
			"error: A is sold by the kilo\nerror: B is sold by the unit\norder 1\norder 1 Bo: draft\n  1 kg x A a 3.00 = 3.00\n  1 x B b 1.00 = 1.00\ntotal 4.00\n"},
		{"by the unit, after what there is not and before the rest", "bulk A 1.5 1.00\nreceive A 1.5\nadd 1 A 1.5\nmove A 1.5 V W\nproduct A a 1.00\nproduct B b 1.00\n" +
			"bulk A 1.5 1.00\nreceive A 1.5 W\nreceive A 1.5\nmove A 1.5 MAIN W\nmove A 1.5 MAIN MAIN\nadd 1 A 1.5\norder Bo\nadd 1 A 1.5\nadd 1 A 1\nreturn 1 A 1.5\n" +
			"receive A 1\nplace 1\nadd 1 A 1.5\nship 1\nreturn 1 A 1.5 W\nreturn 1 B 1.5\nreturn 1 A 1.5\nreturn 1 A 2\n",
			strings.Repeat("error: no product A\n", 2) + "error: no order 1\nerror: no product A\nerror: A is sold by the unit\nerror: no warehouse W\nerror: A is sold by the unit\n" +
				"error: no warehouse W\nerror: A is sold by the unit\nerror: no order 1\norder 1\nerror: A is sold by the unit\nerror: order 1 is draft\n" +
				"error: A is sold by the unit\nparcel 1 from MAIN: 1 A\nerror: no warehouse W\nerror: order 1 has no B\nerror: A is sold by the unit\nerror: not enough A was sent\n"},
		{"the largest quantities by the kilo", "product A x 9999999.99 100% kg\n" + strings.Repeat("receive A 999999.999\n", 200) + "order Bo\n" + strings.Repeat("add 1 A 999999.999\n", 200) +
			"place 1\nship 1\nreturn 1 A 999999.999\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 199999999.8 kg A\nrefund 19999999960000.00\nBo owes 3979999992040000.00\n"},
		{"an order waits, with the prices of then, and is owed", goods + "order Bo\nadd 1 PEN 1\nadd 1 APPLE 12\nplace 1\nproduct APPLE a 9.00\nshow 1\nstock\nbalance Bo\norders waiting\n" +
			"add 1 PEN 1\nremove 1 PEN\nuse 1 none\nplace 1\nship 1\nship 1 MAIN\nreturn 1 PEN 1\nreceive APPLE 1\nreceive APPLE 1\norders waiting\nstock\nship 1\nbalance Bo\n",
			"order 1\norder 1 waits for APPLE\norder 1 Bo: waiting\n  1 x PEN Blue pen 2.00 = 2.00\n  12 x APPLE Red apple 1.50 = 18.00\ntotal 20.00\n" +
				"APPLE 10\nPEN 5\nBo owes 20.00\n1 Bo waiting 20.00\n" + strings.Repeat("error: order 1 is waiting\n", 7) +
				"order 1 placed\nAPPLE 12 (12 reserved)\nPEN 5 (1 reserved)\nparcel 1 from MAIN: 1 PEN, 12 APPLE\nBo owes 20.00\n"},
		{"from the one that began to wait first, and past one that goes on waiting", "product A a 1.00\n" + strings.Repeat("order Bo\n", 4) +
			"add 1 A 2\nadd 2 A 9\nadd 3 A 2\nadd 4 A 1\nplace 3\nplace 2\nplace 1\nplace 4\nreceive A 1\nreceive A 3\nreceive A 1\norders\n",
			"order 1\norder 2\norder 3\norder 4\norder 3 waits for A\norder 2 waits for A\norder 1 waits for A\norder 4 waits for A\n" +
				"order 4 placed\norder 3 placed\norder 1 placed\n1 Bo placed 2.00\n2 Bo waiting 9.00\n3 Bo placed 2.00\n4 Bo placed 1.00\n"},
		{"after a return and a cancel", "product A a 1.00\nreceive A 5\n" + strings.Repeat("order Bo\n", 4) +
			"add 1 A 3\nadd 2 A 2\nadd 3 A 1\nadd 4 A 2\nplace 1\nplace 2\nplace 3\nplace 4\nship 1\nreturn 1 A 1\ncancel 2\n",
			"order 1\norder 2\norder 3\norder 4\norder 3 waits for A\norder 4 waits for A\nparcel 1 from MAIN: 3 A\nrefund 1.00\norder 3 placed\norder 4 placed\n"},
		{"cancel of one that waits", goods + "order Bo\nadd 1 PEN 6\nplace 1\ncancel 1\nreceive PEN 9\norders\nstock\nbalance Bo\ncancel 1\n",
			"order 1\norder 1 waits for PEN\n1 Bo cancelled 12.00\nAPPLE 10\nPEN 14\nBo owes nothing\nerror: order 1 is cancelled\n"},
		{"the limit counts what waits, and only when it is placed", goods + "order Bo\norder Bo\nadd 1 PEN 6\nadd 2 PEN 1\nlimit Bo 11.99\nplace 1\norders waiting\nlimit Bo 12.00\nplace 1\nplace 2\n" +
			"limit Bo 0.00\nreceive PEN 1\n",
			"order 1\norder 2\nerror: Bo would owe 12.00, over 11.99\norder 1 waits for PEN\nerror: Bo would owe 14.00, over 12.00\norder 1 placed\n"},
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
		"stock", "  stock  ", "orders", "orders draft", "orders  cancelled", `order "a  b"`, `order " "`, "order #1", "order a\tb",
		"product T-SHIRT2 x 0.05", "product A- x 1200.00", `product  A   "x y"   9999999.99 `, "add 999999 A 999999", "show 1",
		"product A x 1.00 0%", "product A x 1.00 7%", "product A x 1.00 100%", "bulk A 1 0.01", "code A-1 1%", "code A 100% A B", "code A 0.01 A A", "use 1 A", "use 1 none",
		"warehouse W-1", "receive A 1 W", "move A 1 V W", "move A 1 W W", "ship 1", "ship 1 W", "orders sending", "orders waiting",
		"return 1 A 1", "return 1 A 1 W", "pay Bo 0.01", `pay "Ana Paz" 1.00`, "limit Bo 0.00", "limit none none", `limit "Ana Paz" 5.00`, "balance Bo", `balance "Ana Paz"`, "customers",
		"product A x 1.00 kg", "product A x 1.00 0% kg", "product A kg 1.00", "receive A 1.0", "receive A 1.50", "receive A 0.125", "receive A 999999.999", "add 1 A 0.001",
		"bulk A 2.5 1.00", "move A 0.5 V W", "return 1 A 0.5",
	}
	bad := []string{
		"Stock", "stock 1", `"stock"`, "sell", "\tstock", "orders lent", "orders Draft", `orders "draft"`, "orders draft placed",
		"order", "order Ana Paz", `order ""`, `order "Ana`, `order Ana"`, `order A"n"a`, `order "Ana"Paz`, `order "Ana""Paz"`, `order "`,
		"product A x", "product A x 0.00", "product A x 1", "product A x 1.5", "product A x .50", "product A x 01.00", "product A x 00.50",
		"product A x 10000000.00", "product A x -1.00", "product A x 1.00 y", `product A x "1.00"`, "product a x 1.00", "product 1A x 1.00",
		"product -A x 1.00", `product "A" x 1.00`, "product A_B x 1.00",
		"receive A", "receive A 0", "receive A 01", "receive A 1000000", "receive A +1", `receive A "1"`,
		"add 1 A", "add A 1 1", "add 1 A 1 1", "remove 1", "remove 0 A", "place", "place x", "ship 1 1", "cancel 01", "show", "show 0",
		"product A x 1.00 101%", "product A x 1.00 07%", "product A x 1.00 00%", "product A x 1.00 7", "product A x 1.00 %", "product A x 1.00 -1%", "product A x 1.00 1.5%",
		`product A x 1.00 "7%"`, "product A x 1.00 7% 7%", "product A x 7%",
		"bulk A 1", "bulk A 0 1.00", "bulk A 1 0.00", "bulk A 1 5%", "bulk A 1 1.00 1", "bulk a 1 1.00",
		"code", "code A", "code none 5%", "code A 0%", "code A 101%", "code A 0.00", "code A 5", "code A 5% a", "code A A", `code "A" 5%`, `code A "5%"`,
		"use 1", "use A", "use 1 None", `use 1 "none"`, "use 1 A B", "use 0 A", "use 1 none none",
		"warehouse", "warehouse w", `warehouse "W"`, "warehouse V W", "receive A 1 w", "receive A 1 V W", "receive A W", `receive A 1 "W"`,
		"move A 1 W", "move A V W", "move A 0 V W", "move A 1 V W X", "move A 1 V w", "ship 1 w", "ship 1 V W", `ship 1 "W"`, "ship W",
		"return", "return 1", "return 1 A", "return 1 A 0", "return 1 A W", "return 1 A 1 w", "return 1 A 1 V W", "return 0 A 1", `return 1 A 1 "W"`,
		"pay", "pay Bo", "pay Bo 0.00", "pay Bo 1", "pay Bo none", "pay Bo 1.00 1.00", `pay Bo "1.00"`, "pay Ana Paz 1.00",
		"limit", "limit Bo", "limit Bo 1", "limit Bo None", `limit Bo "none"`, "limit Bo none none", "limit Bo 1.00 none",
		"balance", "balance Ana Paz", `balance ""`, "customers 1", "customers Bo",
		"product A x kg", "product A x 1.00 kg 5%", "product A x 1.00 kg kg", `product A x 1.00 "kg"`, "product A x 1.00 KG", "product A x 1.00 5",
		"receive A 0.0", "receive A 0.000", "receive A 1.", "receive A .5", "receive A 1.2345", "receive A 01.5", "receive A 00.5", "receive A 1000000.5", "receive A 1.5kg",
		"receive A 1.5 kg", "receive A 1,5", "receive A 1.5.5", "place 1.0", "add 1.0 A 1",
	}
	for _, l := range good {
		if got := New().Do(l); got == "error: bad command\n" {
			t.Errorf("%q is a bad command", l)
		}
	}
	for _, l := range bad {
		if got := New().Do(l); got != "error: bad command\n" {
			t.Errorf("%q answers %q", l, got)
		}
	}
}

// With random commands, one that fails changes nothing, what is reserved in each warehouse is what the orders have there,
// what an order has is what is reserved and what it has sent, one waits only while there is not enough for it, what arrives is there or has left and not come back, the bill of an order
// changes only while it is a draft or when what it has not sent is cancelled, a return of all gives back all, a customer owes their
// orders less what they were given back and paid, and no order is placed over a limit.
func TestRandom(t *testing.T) {
	skus, warehouses := []string{"A", "B", "C"}, []string{"MAIN", "V", "W"}
	for range 200 {
		s := New()
		s.Do("warehouse V") // and W at some moment
		arrived := map[string]quantity{}
		names := []string{"Bo", "Ana Paz"}
		credit := map[string]cents{} // of each customer: what they paid and what the refunds said
		seen := func() string {
			var b strings.Builder
			b.WriteString(s.Do("stock") + s.Do("orders") + s.Do("customers"))
			for i := range s.orders {
				b.WriteString(s.Do(fmt.Sprintf("show %d", i+1)))
			}
			return b.String()
		}
		for range 150 {
			sku, n, q := skus[rand.Intn(len(skus))], 1+rand.Intn(6), 1+rand.Intn(5)
			qty, how, sold := quantity(q)*one, strconv.Itoa(q), ""
			if sku == "C" {
				sold = " kg"
			}
			if grams := rand.Intn(1000); rand.Intn(4) == 0 || sku == "C" {
				qty += quantity(grams)
				how += fmt.Sprintf(".%03d", grams)
			}
			from, to := warehouses[rand.Intn(3)], warehouses[rand.Intn(3)]
			name := names[rand.Intn(2)]
			inputs := []string{
				fmt.Sprintf("product %s n%d %d.50%s", sku, q, q, sold), fmt.Sprintf("receive %s %s", sku, how), fmt.Sprintf("order %q", name),
				fmt.Sprintf("add %d %s %s", n, sku, how), fmt.Sprintf("add %d %s %s", n, sku, how), fmt.Sprintf("remove %d %s", n, sku),
				fmt.Sprintf("place %d", n), fmt.Sprintf("place %d", n), fmt.Sprintf("ship %d", n), fmt.Sprintf("cancel %d", n),
				fmt.Sprintf("product %s n%d %d.55 %d%%%s", sku, q, q, 7*q, sold), fmt.Sprintf("bulk %s %s 0.%d5", sku, how, q), fmt.Sprintf("code %s %d%%", sku, 20*q),
				fmt.Sprintf("code %s %d.00 %s", sku, q, skus[rand.Intn(len(skus))]), fmt.Sprintf("use %d %s", n, sku), fmt.Sprintf("use %d none", n),
				"warehouse W", fmt.Sprintf("receive %s %s %s", sku, how, to), fmt.Sprintf("receive %s %s %s", sku, how, to), fmt.Sprintf("move %s %s %s %s", sku, how, from, to),
				fmt.Sprintf("ship %d %s", n, from), fmt.Sprintf("ship %d %s", n, from),
				fmt.Sprintf("return %d %s %s", n, sku, how), fmt.Sprintf("return %d %s %d %s", n, sku, 1, to), fmt.Sprintf("return %d %s %d %s", n, sku, 1, to),
				fmt.Sprintf("pay %q %d.05", name, q), fmt.Sprintf("limit %q %d.00", name, 5*q), fmt.Sprintf("limit %q none", name),
			}
			input := inputs[rand.Intn(len(inputs))]
			before := seen()
			kept := map[*order]bill{}
			for _, o := range s.orders {
				if o.state != draft && !(o.state == sending && input == fmt.Sprintf("cancel %d", o.number)) {
					kept[o] = s.bill(o)
				}
			}
			answer := s.Do(input)
			if after := seen(); strings.HasPrefix(answer, "error") && after != before {
				t.Fatalf("%s: %sfrom:\n%s\nto:\n%s", input, answer, before, after)
			}
			if strings.HasPrefix(input, "receive") && !strings.HasPrefix(answer, "error") {
				arrived[sku] += qty
			}
			if refund, ok := strings.CutPrefix(answer, "refund "); ok {
				refund, _, _ = strings.Cut(refund, "\n") // and then the orders that it places
				credit[s.orders[n-1].customer.name] += amount(t, refund)
			}
			if strings.HasPrefix(input, "pay") && answer == "" {
				credit[name] += cents(100*q + 5)
			}
			for _, c := range s.customers {
				want := -credit[c.name]
				for _, o := range s.orders {
					if o.customer == c && o.state != draft && o.state != cancelled {
						want += s.bill(o).total()
					}
				}
				if got := c.owes(); got != want {
					t.Fatalf("after %s: %s owes %d cents, and not %d", input, c.name, got, want)
				}
			}
			if strings.HasPrefix(input, "place") && !strings.HasPrefix(answer, "error") {
				if c := s.orders[n-1].customer; !c.limit.allows(c.owes()) {
					t.Fatalf("after %s: %s is over %v", input, c.name, c.limit.most)
				}
			}
			for _, o := range s.orders {
				b := s.bill(o)
				for _, l := range b.lines {
					if r := o.returns[l.sku]; r.qty > l.qty || r.qty == l.qty && r.refunded != l.net()+l.tax() {
						t.Fatalf("after %s: of the %s %s of order %d, returned %+v", input, l.quantity(), l.sku, o.number, r)
					}
				}
				if was, ok := kept[o]; ok && !reflect.DeepEqual(b, was) {
					t.Fatalf("%s changes the bill of order %d from %v to %v", input, o.number, was, b)
				}
				for _, l := range b.lines {
					if l.off < 0 || l.net() < 0 {
						t.Fatalf("after %s: order %d has a line of %v with %v off", input, o.number, l.cost(), l.off)
					}
				}
			}
			type place struct{ warehouse, sku string }
			reserved, left := map[place]quantity{}, map[string]quantity{}
			for _, o := range s.orders {
				has := map[string]quantity{}
				for _, p := range o.reserved {
					for _, l := range p.lines {
						reserved[place{p.from.name, l.sku}] += l.qty
						has[l.sku] += l.qty
					}
				}
				for _, p := range o.sent {
					for _, l := range p.lines {
						left[l.sku] += l.qty
						has[l.sku] += l.qty
					}
				}
				for sku, r := range o.returns {
					left[sku] -= r.qty
				}
				want := map[state][2]bool{placed: {true, false}, sending: {true, true}, shipped: {false, true}}[o.state]
				if got := [2]bool{len(o.reserved) > 0, len(o.sent) > 0}; got != want {
					t.Fatalf("after %s: order %d is %s, and reserved and sent are %v", input, o.number, o.state, got)
				}
				if _, lacks := s.lacking(o.lines); slices.Contains(s.queue, o) != (o.state == waiting) || o.state == waiting && !lacks {
					t.Fatalf("after %s: order %d is %s, there is enough for it: %v, and those that wait are %v", input, o.number, o.state, !lacks, s.queue)
				}
				if o.state == draft || o.state == waiting || o.state == cancelled {
					continue
				}
				billed := map[string]quantity{}
				for _, l := range s.bill(o).lines {
					billed[l.sku] += l.qty
				}
				if !reflect.DeepEqual(billed, has) {
					t.Fatalf("after %s: order %d is billed %v, and has %v", input, o.number, billed, has)
				}
			}
			for sku := range s.products {
				for _, w := range s.warehouses {
					if st := w.stocks[sku]; st.reserved != reserved[place{w.name, sku}] || st.free() < 0 {
						t.Fatalf("after %s: %s has %v of %s, and the orders have %d", input, w.name, st, sku, reserved[place{w.name, sku}])
					}
				}
				if there := s.stock(sku).count; there+left[sku] != arrived[sku] {
					t.Fatalf("after %s: of %s arrived %d, there are %d and %d left", input, sku, arrived[sku], there, left[sku])
				}
			}
		}
	}
}
