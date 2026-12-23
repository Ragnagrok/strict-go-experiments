package shop

import (
	"fmt"
	"maps"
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

// two is a shop with two products, and 10 of the first.
const two = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 10\n"

// taxed is a shop with two products that have taxes, and none of them.
const taxed = "product APPLE \"Red apple\" 1.50 10%\nproduct PEN \"Blue pen\" 2.00 21%\n"

// parts is a shop with three warehouses, and some of the first product in each.
const parts = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nwarehouse SOUTH\nwarehouse EAST\n" +
	"receive APPLE 3\nreceive APPLE 5 SOUTH\nreceive APPLE 6 EAST\n"

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# stock\n  #stock\n", ""},
		{"the examples", two + "receive PEN 1\norder \"Ana Paz\"\nadd 1 APPLE 2\nadd 1 PEN 1\nplace 1\norder Bo\nshow 1\norders\norders placed\norders shipped\nstock\n",
			"order 1\norder 2\norder 1 Ana Paz: placed\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 5.00\n" +
				"1 Ana Paz placed 5.00\n2 Bo draft 0.00\n1 Ana Paz placed 5.00\nAPPLE 10 (2 reserved)\nPEN 1 (1 reserved)\n"},
		{"stock goes by the code of each character", "product B b 1.00\nproduct A1 a 1.00\nproduct A-B a 1.00\nproduct A a 1.00\nproduct AB a 1.00\nstock\n",
			"A 0\nA-B 0\nA1 0\nAB 0\nB 0\n"},
		{"a product again keeps its stock", two + "product APPLE Pear 3.00\nstock\n", "APPLE 10\nPEN 0\n"},
		{"receive", "receive APPLE 1\n", "error: no product APPLE\n"},
		{"add joins, and remove and add go to the end", two + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 APPLE 2\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  3 x APPLE Red apple 1.50 = 4.50\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 6.50\n" +
				"order 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 3.50\n"},
		{"errors of add, in order", two + "add 7 NO 1\norder Bo\nadd 1 NO 1\ncancel 1\nadd 1 NO 1\nadd 1 PEN 1\n",
			"error: no order 7\norder 1\nerror: no product NO\nerror: no product NO\nerror: order 1 is cancelled\n"},
		{"errors of remove, in order", two + "remove 7 PEN\norder Bo\nremove 1 PEN\nremove 1 NO\ncancel 1\nremove 1 PEN\n",
			"error: no order 7\norder 1\nerror: order 1 has no PEN\nerror: order 1 has no NO\nerror: order 1 is cancelled\n"},
		{"errors of place", two + "place 7\norder Bo\nplace 1\nadd 1 APPLE 11\nadd 1 PEN 1\nplace 1\nplace 1\nreceive APPLE 1\nreceive PEN 1\nplace 1\nstock\n",
			"error: no order 7\norder 1\nerror: order 1 is empty\norder 1 waits for APPLE\nerror: order 1 is waiting\norder 1 placed\nerror: order 1 is placed\nAPPLE 11 (11 reserved)\nPEN 1 (1 reserved)\n"},
		{"what is reserved is not free", two + "order Bo\nadd 1 APPLE 6\nplace 1\norder Al\nadd 2 APPLE 5\nplace 2\ncancel 1\nplace 2\nstock\n",
			"order 1\norder 2\norder 2 waits for APPLE\norder 2 placed\nerror: order 2 is placed\nAPPLE 10 (5 reserved)\nPEN 0\n"},
		{"ship", two + "ship 1\norder Bo\nadd 1 APPLE 4\nship 1\nplace 1\nship 1\nship 1\ncancel 1\nplace 1\nstock\n",
			"error: no order 1\norder 1\nerror: order 1 is draft\nparcel 1 from MAIN: 4 APPLE\nerror: order 1 is shipped\nerror: order 1 is shipped\nerror: order 1 is shipped\nAPPLE 6\nPEN 0\n"},
		{"cancel", two + "cancel 1\norder Bo\ncancel 1\ncancel 1\nshow 1\nshow 2\n",
			"error: no order 1\norder 1\nerror: order 1 is cancelled\norder 1 Bo: cancelled\ntotal 0.00\nerror: no order 2\n"},
		{"names and prices of the moment", two +
			"order a\nadd 1 APPLE 1\norder b\nadd 2 APPLE 1\nplace 2\norder c\nadd 3 APPLE 1\ncancel 3\n" +
			"product APPLE Pear 3.00\nship 2\nshow 1\nshow 2\nshow 3\n",
			"order 1\norder 2\norder 3\nparcel 1 from MAIN: 1 APPLE\norder 1 a: draft\n  1 x APPLE Pear 3.00 = 3.00\ntotal 3.00\n" +
				"order 2 b: shipped\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 1.50\nparcel 1 from MAIN: 1 APPLE\norder 3 c: cancelled\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 1.50\n"},
		{"a placed order that is cancelled keeps what it had", two + "order a\nadd 1 APPLE 1\nplace 1\nproduct APPLE Pear 3.00\ncancel 1\norders\n",
			"order 1\n1 a cancelled 1.50\n"},
		{"the example of taxes and discounts", taxed + "receive APPLE 12\nreceive PEN 1\nbulk APPLE 10 1.25\ncode SPRING 10%\norder \"Ana Paz\"\n" +
			"add 1 APPLE 12\nadd 1 PEN 1\nuse 1 SPRING\nplace 1\nshow 1\norders\n",
			"order 1\norder 1 Ana Paz: placed\n  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n" +
				"code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n1 Ana Paz placed 17.03\n"},
		{"a tax without a code, and a product again without its tax", taxed + "order a\nadd 1 PEN 1\nshow 1\nproduct PEN Pen 2.00\nshow 1\n",
			"order 1\norder 1 a: draft\n  1 x PEN Blue pen 2.00 = 2.00\nnet 2.00\ntax 21% 0.42\ntotal 2.42\n" +
				"order 1 a: draft\n  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n"},
		{"a tax is of each line, half a cent up, and then the sum", "product A a 0.05 10%\nproduct B b 0.05 10%\nproduct C c 0.01 1%\norder a\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\nshow 1\n",
			"order 1\norder 1 a: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\n  1 x C c 0.01 = 0.01\nnet 0.11\ntax 1% 0.00\ntax 10% 0.02\ntotal 0.13\n"},
		{"bulk", two + "bulk NO 2 1.00\nbulk APPLE 5 1.00\nbulk APPLE 2 1.60\norder a\nadd 1 APPLE 1\norders\nadd 1 APPLE 1\norders\nadd 1 APPLE 3\norders\n" +
			"bulk APPLE 5 0.90\norders\nproduct APPLE Pear 9.00\nshow 1\n",
			"error: no product NO\norder 1\n1 a draft 1.50\n1 a draft 3.20\n1 a draft 5.00\n1 a draft 4.50\n" +
				"order 1 a: draft\n  5 x APPLE Pear 0.90 = 4.50\ntotal 4.50\n"},
		{"a percent is of each line, half a cent up", "product A a 0.05\nproduct B b 0.05\nproduct C c 0.05\ncode X 10% C A\norder a\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\nuse 1 X\nshow 1\n",
			"order 1\norder 1 a: draft\n  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\n  1 x C c 0.05 = 0.05\ncode X -0.02\nnet 0.13\ntotal 0.13\n"},
		{"an amount goes through its lines in order", taxed + "product CUP Cup 1.00 5%\ncode X 2.00 CUP APPLE\norder a\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 CUP 1\nuse 1 X\nshow 1\ncode X 100.00\nshow 1\n",
			"order 1\norder 1 a: draft\n  1 x APPLE Red apple 1.50 = 1.50\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x CUP Cup 1.00 = 1.00\n" +
				"code X -2.00\nnet 2.50\ntax 5% 0.03\ntax 10% 0.00\ntax 21% 0.42\ntotal 2.95\n" +
				"order 1 a: draft\n  1 x APPLE Red apple 1.50 = 1.50\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x CUP Cup 1.00 = 1.00\n" +
				"code X -4.50\nnet 0.00\ntax 5% 0.00\ntax 10% 0.00\ntax 21% 0.00\ntotal 0.00\n"},
		{"a code that takes nothing, another in its place, and none", two + "code X 5% PEN\ncode Y 0.20\norder a\nuse 1 X\nadd 1 APPLE 1\nshow 1\nuse 1 Y\norders\nuse 1 none\nuse 1 none\nshow 1\n",
			"order 1\norder 1 a: draft\n  1 x APPLE Red apple 1.50 = 1.50\ncode X -0.00\nnet 1.50\ntotal 1.50\n1 a draft 1.30\n" +
				"order 1 a: draft\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 1.50\n"},
		{"errors of code and use, in order", two + "code X 5% PEN NO1 NO2\nuse 1 X\norder a\nuse 1 X\ncode X 5%\ncode X 6% NO\nadd 1 PEN 1\nuse 1 X\norders\ncancel 1\nuse 1 Y\nuse 1 X\nuse 1 none\nuse 2 none\n",
			"error: no product NO1\nerror: no order 1\norder 1\nerror: no code X\nerror: no product NO\n1 a draft 1.90\n" +
				"error: no code Y\nerror: order 1 is cancelled\nerror: order 1 is cancelled\nerror: no order 2\n"},
		{"taxes, bulk and codes of the moment", taxed + "receive APPLE 9\nbulk APPLE 2 1.00\ncode X 50%\n" +
			"order a\nadd 1 APPLE 2\nuse 1 X\norder b\nadd 2 APPLE 2\nuse 2 X\nplace 2\norder c\nadd 3 APPLE 2\nuse 3 X\ncancel 3\n" +
			"product APPLE Pear 3.00 20%\nbulk APPLE 2 2.00\ncode X 1.00\ncancel 2\norders\nshow 2\n",
			"order 1\norder 2\norder 3\n1 a draft 3.60\n2 b cancelled 1.10\n3 c cancelled 1.10\n" +
				"order 2 b: cancelled\n  2 x APPLE Red apple 1.00 = 2.00\ncode X -1.00\nnet 1.00\ntax 10% 0.10\ntotal 1.10\n"},
		{"warehouses and their stock", two + "warehouse MAIN\nwarehouse SOUTH\nwarehouse SOUTH\nwarehouse EAST\nreceive APPLE 4 EAST\nreceive PEN 2 SOUTH\n" +
			"receive NO 1 NO\nreceive PEN 1 NO\nstock\n",
			"error: warehouse MAIN exists\nerror: warehouse SOUTH exists\nerror: no product NO\nerror: no warehouse NO\n" +
				"APPLE 14\n  MAIN 10\n  EAST 4\nPEN 2\n  SOUTH 2\n"},
		{"move", two + "warehouse SOUTH\nmove NO 1 X Y\nmove PEN 1 X Y\nmove PEN 1 MAIN Y\nmove PEN 1 MAIN SOUTH\norder a\nadd 1 APPLE 7\nplace 1\n" +
			"move APPLE 4 MAIN SOUTH\nmove APPLE 4 MAIN MAIN\nmove APPLE 3 MAIN MAIN\nmove APPLE 3 MAIN SOUTH\nstock\n",
			"error: no product NO\nerror: no warehouse X\nerror: no warehouse Y\nerror: not enough PEN in MAIN\norder 1\n" +
				"error: not enough APPLE in MAIN\nerror: not enough APPLE in MAIN\nAPPLE 10 (7 reserved)\n  MAIN 7 (7 reserved)\n  SOUTH 3\nPEN 0\n"},
		{"a line is whole in the first that has it all, or else in parts", parts + "receive PEN 9 EAST\norder a\nadd 1 PEN 9\nadd 1 APPLE 5\nplace 1\nstock\norder b\nadd 2 APPLE 5\nplace 2\nstock\n" +
			"order c\nadd 3 APPLE 5\nplace 3\nship 2\nship 1\nshow 1\nstock\n",
			"order 1\nAPPLE 14 (5 reserved)\n  MAIN 3\n  SOUTH 5 (5 reserved)\n  EAST 6\nPEN 9 (9 reserved)\n  EAST 9 (9 reserved)\n" +
				"order 2\nAPPLE 14 (10 reserved)\n  MAIN 3\n  SOUTH 5 (5 reserved)\n  EAST 6 (5 reserved)\nPEN 9 (9 reserved)\n  EAST 9 (9 reserved)\n" +
				"order 3\norder 3 waits for APPLE\nparcel 1 from EAST: 5 APPLE\nparcel 1 from SOUTH: 5 APPLE\nparcel 2 from EAST: 9 PEN\n" +
				"order 1 a: shipped\n  9 x PEN Blue pen 2.00 = 18.00\n  5 x APPLE Red apple 1.50 = 7.50\ntotal 25.50\n" +
				"parcel 1 from SOUTH: 5 APPLE\nparcel 2 from EAST: 9 PEN\nAPPLE 4\n  MAIN 3\n  EAST 1\nPEN 0\n"},
		{"ship in parts", parts + "receive PEN 1\norder a\nadd 1 APPLE 10\nadd 1 PEN 1\nship 7 NO\nship 1 NO\nship 1 MAIN\nplace 1\nstock\nship 1 SOUTH\nship 1 SOUTH\norders sending\norders placed\n" +
			"place 1\nship 1\nship 1\nship 1 MAIN\nshow 1\nstock\n",
			"order 1\nerror: no order 7\nerror: no warehouse NO\nerror: order 1 is draft\n" +
				"APPLE 14 (10 reserved)\n  MAIN 3 (3 reserved)\n  SOUTH 5 (5 reserved)\n  EAST 6 (2 reserved)\nPEN 1 (1 reserved)\n  MAIN 1 (1 reserved)\n" +
				"parcel 1 from SOUTH: 5 APPLE\nerror: order 1 has nothing in SOUTH\n1 a sending 17.00\nerror: order 1 is sending\n" +
				"parcel 2 from MAIN: 3 APPLE, 1 PEN\nparcel 3 from EAST: 2 APPLE\nerror: order 1 is shipped\nerror: order 1 is shipped\n" +
				"order 1 a: shipped\n  10 x APPLE Red apple 1.50 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 17.00\n" +
				"parcel 1 from SOUTH: 5 APPLE\nparcel 2 from MAIN: 3 APPLE, 1 PEN\nparcel 3 from EAST: 2 APPLE\nAPPLE 4\n  EAST 4\nPEN 0\n"},
		{"cancel what has not left, at the prices and with the code and the taxes it had", taxed + "warehouse SOUTH\nreceive PEN 1\nreceive APPLE 2\nreceive APPLE 9 SOUTH\nbulk APPLE 10 1.00\ncode X 10% APPLE\n" +
			"order a\nadd 1 PEN 1\nadd 1 APPLE 10\nuse 1 X\nplace 1\nship 1 SOUTH\nproduct APPLE Pear 9.00 50%\nbulk APPLE 1 8.00\ncode X 0.01\nshow 1\ncancel 1\nshow 1\ncancel 1\nship 1\norders shipped\nstock\n",
			"order 1\nparcel 1 from SOUTH: 8 APPLE\n" +
				"order 1 a: sending\n  1 x PEN Blue pen 2.00 = 2.00\n  10 x APPLE Red apple 1.00 = 10.00\ncode X -1.00\nnet 11.00\ntax 10% 0.90\ntax 21% 0.42\ntotal 12.32\nparcel 1 from SOUTH: 8 APPLE\n" +
				"order 1 a: shipped\n  8 x APPLE Red apple 1.00 = 8.00\ncode X -0.80\nnet 7.20\ntax 10% 0.72\ntotal 7.92\nparcel 1 from SOUTH: 8 APPLE\n" +
				"error: order 1 is shipped\nerror: order 1 is shipped\n1 a shipped 7.92\nAPPLE 3\n  MAIN 2\n  SOUTH 1\nPEN 1\n  MAIN 1\n"},
		// 3 apples cost 4.50 - 0.45 + 0.41 = 4.46: one is 1.4867, two 2.9733.
		{"returns, with the tax and the discount, until all has come back", taxed + "warehouse SOUTH\nreceive APPLE 3\nreceive PEN 1\ncode X 10% APPLE\norder a\nadd 1 APPLE 3\nadd 1 PEN 1\nuse 1 X\nplace 1\nship 1\n" +
			"product APPLE Pear 9.00\nreturn 1 PEN 1 SOUTH\nreturn 1 APPLE 1\nreturn 1 APPLE 1 SOUTH\nreturn 1 APPLE 2\nshow 1\nreturn 1 APPLE 1\norders\nstock\nbalance a\n",
			"order 1\nparcel 1 from MAIN: 3 APPLE, 1 PEN\nrefund 2.42\nrefund 1.49\nrefund 1.48\nerror: not enough APPLE was sent\n" +
				"order 1 a: shipped\n  3 x APPLE Red apple 1.50 = 4.50\n  1 x PEN Blue pen 2.00 = 2.00\ncode X -0.45\nnet 6.05\ntax 10% 0.41\ntax 21% 0.42\ntotal 6.88\n" +
				"parcel 1 from MAIN: 3 APPLE, 1 PEN\nreturned 2 APPLE 2.97\nreturned 1 PEN 2.42\nrefund 1.49\n1 a shipped 6.88\n" +
				"APPLE 3\n  MAIN 2\n  SOUTH 1\nPEN 1\n  SOUTH 1\na owes nothing\n"},
		{"errors of return and cancel, in order", parts + "receive PEN 1\nreturn 1 NO 1 NO\norder a\nadd 1 APPLE 10\nadd 1 PEN 1\nreturn 1 NO 1 NO\nreturn 1 NO 1\nplace 1\nreturn 1 APPLE 1\nship 1 SOUTH\n" +
			"return 1 NO 1\nreturn 1 PEN 1\nreturn 1 APPLE 6\nreturn 1 APPLE 5 EAST\nreturn 1 APPLE 1\ncancel 1\nship 1\ncancel 1\nreturn 1 APPLE 5\nbalance a\norder a\ncancel 2\nreturn 2 NO 1\n",
			"error: no order 1\norder 1\nerror: no warehouse NO\nerror: order 1 is draft\nerror: order 1 is placed\nparcel 1 from SOUTH: 5 APPLE\n" +
				"error: order 1 has no NO\nerror: not enough PEN was sent\nerror: not enough APPLE was sent\nrefund 7.50\nerror: not enough APPLE was sent\n" +
				"error: order 1 has returns\nparcel 2 from MAIN: 3 APPLE, 1 PEN\nparcel 3 from EAST: 2 APPLE\nerror: order 1 is shipped\nrefund 7.50\na owes 2.00\norder 2\nerror: order 2 is cancelled\n"},
		{"a return of what was left by a cancel", parts + "receive PEN 1\norder a\nadd 1 APPLE 10\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\ncancel 1\nbalance a\nreturn 1 PEN 1\nreturn 1 APPLE 5\nbalance a\n",
			"order 1\nparcel 1 from SOUTH: 5 APPLE\na owes 7.50\nerror: order 1 has no PEN\nrefund 7.50\na owes nothing\n"},
		{"balances", two + "customers\npay Bo 1.00\nbalance Bo\nlimit \"Bo Li\" 1.00\norder b\norder \"Ana Paz\"\norder Z\norder \"b\"\nadd 1 APPLE 2\nadd 2 APPLE 1\nadd 4 APPLE 1\nbalance b\nplace 1\nplace 4\nplace 2\n" +
			"customers\npay b 1.25\npay \"Ana Paz\" 3.50\ncancel 4\ncustomers\npay b 1.75\nbalance \"b\"\n",
			"error: no customer Bo\nerror: no customer Bo\nerror: no customer Bo Li\norder 1\norder 2\norder 3\norder 4\nb owes nothing\n" +
				"Ana Paz owes 1.50\nZ owes nothing\nb owes 4.50\nAna Paz is owed 2.00\nZ owes nothing\nb owes 1.75\nb owes nothing\n"},
		{"limits", two + "order a\nadd 1 APPLE 11\nlimit a 16.49\nplace 1\nlimit a 0.00\nremove 1 APPLE\nadd 1 APPLE 2\nplace 1\nlimit a 3.00\nplace 1\norder a\nadd 2 APPLE 1\nplace 2\npay a 1.49\nplace 2\nstock\npay a 0.01\nplace 2\n" +
			"order a\nadd 3 APPLE 1\nplace 3\nlimit a none\nplace 3\nbalance a\n",
			"order 1\nerror: a would owe 16.50, over 16.49\nerror: a would owe 3.00, over 0.00\norder 2\nerror: a would owe 4.50, over 3.00\nerror: a would owe 3.01, over 3.00\n" +
				"APPLE 10 (2 reserved)\nPEN 0\norder 3\nerror: a would owe 4.50, over 3.00\na owes 4.50\n"},
		{"by the kilo", "product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\nwarehouse SOUTH\nreceive APPLE 7.250\nreceive APPLE 2.75 SOUTH\nreceive PEN 2.0\n" +
			"order \"Ana Paz\"\nadd 1 APPLE 1\nadd 1 APPLE 0.25\nadd 1 PEN 2\nplace 1\nship 1\nreturn 1 APPLE 0.5\nshow 1\norder b\nadd 2 APPLE 2.0\nplace 2\nmove APPLE 0.5 MAIN SOUTH\nstock\n",
			"order 1\nparcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nrefund 0.75\n" +
				"order 1 Ana Paz: shipped\n  1.25 kg x APPLE Red apple 1.50 = 1.88\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.88\nparcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nreturned 0.5 kg APPLE 0.75\n" +
				"order 2\nAPPLE 9.25 kg (2 kg reserved)\n  MAIN 6 kg (2 kg reserved)\n  SOUTH 3.25 kg\nPEN 0\n",
		},
		{"bulk by the kilo", "product A a 1.00 10% kg\nbulk A 1.5 0.50\nbulk A 1.500 0.33\norder a\nadd 1 A 1.499\nshow 1\nadd 1 A 0.001\nshow 1\nstock\n",
			"order 1\norder 1 a: draft\n  1.499 kg x A a 1.00 = 1.50\nnet 1.50\ntax 10% 0.15\ntotal 1.65\n" +
				"order 1 a: draft\n  1.5 kg x A a 0.33 = 0.50\nnet 0.50\ntax 10% 0.05\ntotal 0.55\nA 0 kg\n"},
		{"a product is always sold as it was", "product A a 1.00 kg\nproduct B b 1.00 5%\nproduct A x 2.00 5%\nproduct B x 2.00 kg\nproduct A y 3.00 5% kg\norder a\nadd 1 A 1\nadd 1 B 1\nshow 1\n",
			"error: A is sold by the kilo\nerror: B is sold by the unit\norder 1\norder 1 a: draft\n  1 kg x A y 3.00 = 3.00\n  1 x B b 1.00 = 1.00\nnet 4.00\ntax 5% 0.20\ntotal 4.20\n"},
		{"errors of what is not whole, in order", two + "bulk NO 0.5 1.00\nbulk PEN 0.5 1.00\nreceive NO 0.5 NO\nreceive PEN 0.5 NO\nreceive PEN 0.5\nmove PEN 0.5 MAIN NO\nmove PEN 0.5 MAIN MAIN\n" +
			"add 1 PEN 0.5\norder a\nadd 1 NO 0.5\nadd 1 PEN 0.5\nadd 1 APPLE 1.000\nreturn 1 APPLE 0.5\nplace 1\nadd 1 PEN 0.5\nship 1\nreturn 2 PEN 0.5\nreturn 1 PEN 0.5 NO\nreturn 1 PEN 0.5\nreturn 1 APPLE 1.5\nreturn 1 APPLE 1.0\n",
			"error: no product NO\nerror: PEN is sold by the unit\nerror: no product NO\nerror: no warehouse NO\nerror: PEN is sold by the unit\nerror: no warehouse NO\nerror: PEN is sold by the unit\n" +
				"error: no order 1\norder 1\nerror: no product NO\nerror: PEN is sold by the unit\nerror: order 1 is draft\nerror: PEN is sold by the unit\nparcel 1 from MAIN: 1 APPLE\n" +
				"error: no order 2\nerror: no warehouse NO\nerror: order 1 has no PEN\nerror: APPLE is sold by the unit\nrefund 1.50\n"},
		{"an order that waits", two + "order a\nadd 1 PEN 2\nadd 1 APPLE 11\nplace 1\nproduct PEN Pen 9.00\nshow 1\nstock\nbalance a\nadd 1 PEN 1\nremove 1 PEN\nuse 1 none\nship 1\nship 1 MAIN\nreturn 1 PEN 1\n" +
			"orders waiting\norders placed\nlimit a 0.00\nreceive APPLE 1\nreceive PEN 1\nreceive PEN 1\nship 1\nbalance a\norders\n",
			"order 1\norder 1 waits for PEN\norder 1 a: waiting\n  2 x PEN Blue pen 2.00 = 4.00\n  11 x APPLE Red apple 1.50 = 16.50\ntotal 20.50\nAPPLE 10\nPEN 0\na owes 20.50\n" +
				strings.Repeat("error: order 1 is waiting\n", 6) + "1 a waiting 20.50\norder 1 placed\nparcel 1 from MAIN: 2 PEN, 11 APPLE\na owes 20.50\n1 a shipped 20.50\n"},
		{"the first that began to wait is the first, and one that cannot does not stop the next", two + "order a\nadd 1 PEN 1\norder b\nadd 2 PEN 5\norder c\nadd 3 PEN 1\norder d\nadd 4 PEN 1\n" +
			"place 3\nplace 2\nplace 4\nplace 1\nreceive PEN 2\nstock\ncancel 3\norders\n",
			"order 1\norder 2\norder 3\norder 4\norder 3 waits for PEN\norder 2 waits for PEN\norder 4 waits for PEN\norder 1 waits for PEN\norder 3 placed\norder 4 placed\n" +
				"APPLE 10\nPEN 2 (2 reserved)\norder 1 placed\n1 a placed 2.00\n2 b waiting 10.00\n3 c cancelled 2.00\n4 d placed 2.00\n"},
		{"what comes back, and what a cancel leaves, is for those that wait", parts + "order a\nadd 1 APPLE 14\nplace 1\nship 1 SOUTH\norder b\nadd 2 APPLE 2\nplace 2\norder c\nadd 3 APPLE 9\nplace 3\nreturn 1 APPLE 2 EAST\nship 2\n" +
			"order d\nadd 4 APPLE 14\nplace 4\nship 4\ncancel 4\ncancel 4\nreceive APPLE 9\nreceive APPLE 14\nbalance d\n",
			"order 1\nparcel 1 from SOUTH: 5 APPLE\norder 2\norder 2 waits for APPLE\norder 3\norder 3 waits for APPLE\nrefund 3.00\norder 2 placed\nparcel 1 from EAST: 2 APPLE\n" +
				"order 4\norder 4 waits for APPLE\nerror: order 4 is waiting\nerror: order 4 is cancelled\norder 3 placed\nd owes nothing\n"},
		{"a cancel of what is sending places those that wait", parts + "order a\nadd 1 APPLE 14\nplace 1\nship 1 SOUTH\norder b\nadd 2 APPLE 9\nplace 2\ncancel 1\nship 2\n",
			"order 1\nparcel 1 from SOUTH: 5 APPLE\norder 2\norder 2 waits for APPLE\norder 2 placed\nparcel 1 from MAIN: 3 APPLE\nparcel 2 from EAST: 6 APPLE\n"},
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
		"  product   A  b   0.01  ", `product A "  b  c " 9999999.99`, `product T-SHIRT2 "#" 1200.00`, "product A- b#c 1.00",
		"stock", "orders", "orders draft", "orders placed", "orders shipped", "orders cancelled", `order "stock"`, "order \" \"", "order ñandú",
		"product A b 1.00 0%", "product A b 1.00 7%", `product A "b c" 1.00 100%`, "bulk A 1 0.01", "code A 1%", "code A-1 100% B C B", "code A 0.01 B",
		"use 1 A", "use 1 none", "use 1 NONE",
		"warehouse A-1", "receive A 1 B", "move A 1 B C", "move A 1 B B", "ship 1", "ship 1 A", "orders sending",
		"return 1 A 1", "return 1 A 1 B", "pay a 0.01", `pay "a b" 1.00`, "balance a", `balance "a b"`, "customers", "limit a 0.00", "limit a none", `limit "none" none`,
		"product A b 1.00 kg", "product A b 1.00 7% kg", "product A kg 1.00 kg", "receive A 2.5", "receive A 0.125 B", "receive A 1.50", "add 1 A 999999.999", "move A 0.001 B C",
		"bulk A 0.5 1.00", "return 1 A 1.0", "orders waiting",
	}
	bad := []string{
		"product A b 0.00", "product A b 00.05", "product A b 01.00", "product A b 1.5", "product A b 1", "product A b .50", "product A b 1.500",
		"product A b 10000000.00", "product A b -1.00", "product A b +1.00", `product A b "1.00"`, "product a b 1.00", "product 1A b 1.00",
		"product -A b 1.00", "product A_B b 1.00", `product "A" b 1.00`, `product A "" 1.00`, `product A "b 1.00`, `product A "b"c 1.00`,
		`product A b"c 1.00`, `product A "b"1.00`, "product A b c 1.00", "product A b", "product", "Product A b 1.00", `"stock"`, "stock stock",
		"receive A 0", "receive A 01", "receive A 1000000", "receive A +1", "receive A", "receive A 1 1", "receive A 1 B C", `receive A 1 "B"`, "receive A 1 b",
		"warehouse", "warehouse a", `warehouse "A"`, "warehouse A B", "move A 1 B", "move A 1", "move A 0 B C", "move A 1 B C D", "move A 1 B c",
		"ship", "ship A", "ship 1 a", "ship 1 A B", `ship 1 "A"`, "orders Sending",
		"order", "order a b", `order "a" "b"`, "add 1 A", "add 0 A 1", "add A 1 1", "add 1 A 1 1", "remove 1", "remove 1 A 1", "place", "place 01", "place 1 1",
		"ship x", "cancel", "show 1 1", `show "1"`, "orders open", `orders "placed"`, "orders placed placed", "orders Placed", "sell", "\tstock", "stock\t",
		"product A b 1.00 00%", "product A b 1.00 07%", "product A b 1.00 101%", "product A b 1.00 7", "product A b 1.00 %", "product A b 1.00 7.5%",
		"product A b 1.00 +7%", "product A b 1.00 7%%", `product A b 1.00 "7%"`, "product A b 1.00 7% 7%", "product A b 7%",
		"bulk A 1 0.00", "bulk A 0 1.00", "bulk A 1", "bulk A 1 1.00 1", "bulk a 1 1.00", "bulk A 1 5%",
		"code", "code A", "code A 0%", "code A 101%", "code A 0.00", "code A 5", "code a 5%", "code none 5%", "code A 5% b", `code A 5% "B"`, `code A "5%"`,
		"use", "use 1", "use A", "use 0 A", "use 1 a", "use 1 None", `use 1 "none"`, "use 1 none none", "use 1 A B", "use none",
		"return", "return 1", "return 1 A", "return 1 A 0", "return 1 a 1", "return 1 A 1 b", "return 1 A 1 B C", "pay", "pay a", "pay a 0.00", "pay a 1", "pay a b 1.00", "pay a -1.00",
		`pay "" 1.00`, "balance", "balance a b", "customers a", "limit", "limit a", "limit a 1", "limit a None", `limit a "none"`, "limit a none none", "limit none",
		"product A b 1.00 kg 7%", "product A b 1.00 kg kg", "product A b 1.00 KG", `product A b 1.00 "kg"`, "product A b kg", "product A b 1.00 7% kilo", "product A b 1.00 7% 7% kg",
		"receive A 0.0", "receive A 0.000", "receive A 1.", "receive A .5", "receive A 1.0000", "receive A 00.5", "receive A 01.5", "receive A 1000000.5", "receive A 1,5", "receive A 1.5kg",
		"receive A -1.5", "receive A 1.+5", `receive A "1.5"`, "add 1.0 A 1", "place 1.0", "orders Waiting",
	}
	for _, line := range good {
		if _, ok := readCommand(line); !ok {
			t.Errorf("%q is a command", line)
		}
	}
	for _, line := range bad {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%q answers %q", line, got)
		}
	}
}

func TestLongLine(t *testing.T) {
	name := strings.Repeat("x", 1<<20)
	if got := answers(t, "order "+name+"\norders\n"); got != "order 1\n1 "+name+" draft 0.00\n" {
		t.Errorf("answers %d characters", len(got))
	}
}

func TestPercent(t *testing.T) {
	for m := range Money(300) {
		for p := range Percent(101) {
			if got, want := p.of(m), (m*Money(p)+50)/100; got != want {
				t.Fatalf("%v of %v is %v, and not %v", p, m, got, want)
			}
		}
	}
}

func TestShare(t *testing.T) {
	for m := range Money(60) {
		for units := Quantity(1); units < 20; units++ {
			for some := range units + 1 {
				if got, want := m.share(some, units), (2*m*Money(some)+Money(units))/Money(2*units); got != want {
					t.Fatalf("%v of %v of %v is %v, and not %v", some, units, m, got, want)
				}
			}
		}
	}
	// one that does not fit when it is multiplied
	if got, want := Money(1999999997999999).share(999998, 999999), Money(1999997997998001); got != want {
		t.Errorf("a large one is %d, and not %d", got, want)
	}
	if got, want := Money(20000000000000000).share(9999999999, 20000000000), Money(9999999999000000); got != want {
		t.Errorf("a larger one is %d, and not %d", got, want)
	}
}

func TestTimes(t *testing.T) {
	for m := range Money(200) {
		for q := range Quantity(3000) {
			if got, want := m.times(q), (m*Money(q)+500)/1000; got != want {
				t.Fatalf("%v of what costs %v cost %v, and not %v", q, m, got, want)
			}
		}
	}
	if got, want := Money(999999999).times(99999999999), Money(99999999899000000); got != want {
		t.Errorf("a large one is %d, and not %d", got, want)
	}
}

func TestQuantity(t *testing.T) {
	for text, want := range map[string]string{"2.5": "2.5", "0.125": "0.125", "3": "3", "1.50": "1.5", "10": "10", "100.00": "100", "0.050": "0.05", "999999.999": "999999.999"} {
		if q, ok := readQuantity(text); !ok || q.String() != want {
			t.Errorf("%s is read as %v, %v", text, q, ok)
		}
	}
}

// With random commands, one that fails changes nothing, an order that is no longer a draft does not change what it costs, unless it is
// cancelled when a part has left; what is reserved is what is to leave, there is enough of it, and an order has what has left and what is to leave.
// There is not enough for any order that waits, and what is sold by the unit is always whole.
// No more comes back than what has left, all is given back when all has come back, and nobody places an order over their limit.
func TestRandom(t *testing.T) {
	forms := []func() string{
		func() string { return fmt.Sprintf("product %s n%d %d.00", randomSKU(), rand.Intn(9), 1+rand.Intn(9)) },
		func() string {
			return fmt.Sprintf("product %s n 0.%d %d%%", randomSKU(), 10+rand.Intn(90), rand.Intn(101))
		},
		func() string {
			return fmt.Sprintf("product %s n 0.%d %d%% kg", randomSKU(), 10+rand.Intn(90), rand.Intn(101))
		},
		func() string { return fmt.Sprintf("bulk %s %s 0.%d", randomSKU(), randomQty(9), 10+rand.Intn(90)) },
		func() string { return fmt.Sprintf("receive %s %s", randomSKU(), randomQty(9)) },
		func() string { return fmt.Sprintf("receive %s %s %s", randomSKU(), randomQty(9), randomSKU()) },
		func() string {
			return fmt.Sprintf("move %s %s %s MAIN", randomSKU(), randomQty(5), randomSKU())
		},
		func() string { return fmt.Sprintf("return %d %s %s", 1+rand.Intn(9), randomSKU(), randomQty(3)) },
		func() string { return fmt.Sprintf("add %d %s %s", 1+rand.Intn(9), randomSKU(), randomQty(5)) },
		func() string { return fmt.Sprintf("bulk %s %d 0.%d", randomSKU(), 1+rand.Intn(9), 10+rand.Intn(90)) },
		func() string { return fmt.Sprintf("code %s %d%% %s", randomSKU(), 1+rand.Intn(100), randomSKU()) },
		func() string { return fmt.Sprintf("code %s %d.50", randomSKU(), rand.Intn(9)) },
		func() string { return fmt.Sprintf("use %d %s", 1+rand.Intn(9), randomSKU()) },
		func() string { return fmt.Sprintf("use %d none", 1+rand.Intn(9)) },
		func() string { return fmt.Sprintf("receive %s %d", randomSKU(), 1+rand.Intn(9)) },
		func() string { return fmt.Sprintf("receive %s %d %s", randomSKU(), 1+rand.Intn(9), randomSKU()) },
		func() string { return "warehouse " + randomSKU() },
		func() string {
			return fmt.Sprintf("move %s %d %s %s", randomSKU(), 1+rand.Intn(5), randomSKU(), randomSKU())
		},
		func() string { return fmt.Sprintf("ship %d %s", 1+rand.Intn(9), randomSKU()) },
		func() string { return fmt.Sprintf("ship %d MAIN", 1+rand.Intn(9)) },
		func() string { return "order " + randomSKU() },
		func() string { return fmt.Sprintf("return %d %s %d", 1+rand.Intn(9), randomSKU(), 1+rand.Intn(3)) },
		func() string {
			return fmt.Sprintf("return %d %s %d %s", 1+rand.Intn(9), randomSKU(), 1+rand.Intn(3), randomSKU())
		},
		func() string { return fmt.Sprintf("pay %s %d.50", randomSKU(), rand.Intn(30)) },
		func() string { return fmt.Sprintf("limit %s %d.00", randomSKU(), rand.Intn(60)) },
		func() string { return fmt.Sprintf("limit %s none", randomSKU()) },
		func() string { return fmt.Sprintf("add %d %s %d", 1+rand.Intn(9), randomSKU(), 1+rand.Intn(5)) },
		func() string { return fmt.Sprintf("add %d %s %d", 1+rand.Intn(9), randomSKU(), 1+rand.Intn(5)) },
		func() string { return fmt.Sprintf("remove %d %s", 1+rand.Intn(9), randomSKU()) },
		func() string { return fmt.Sprintf("place %d", 1+rand.Intn(9)) },
		func() string { return fmt.Sprintf("ship %d", 1+rand.Intn(9)) },
		func() string { return fmt.Sprintf("cancel %d", 1+rand.Intn(9)) },
	}
	for range 200 {
		s, fixed, states := New(), map[int]string{}, map[int]State{}
		for range 200 {
			line, before := forms[rand.Intn(len(forms))](), all(s)
			_, err := s.Do(line)
			if err != nil && all(s) != before {
				t.Fatalf("%s: %v, and it changes\n%s\nto\n%s", line, err, before, all(s))
			}
			var n int
			if _, scanErr := fmt.Sscanf(line, "place %d", &n); scanErr == nil && err == nil {
				who := s.orders[n-1].customer
				if l, ok := who.limit.(upTo); ok && who.owes() > l.most {
					t.Fatalf("%s leaves %s over %v", line, who.balance(), l.most)
				}
			}
			var waiting int
			for _, o := range s.orders {
				if o.state != Waiting {
					continue
				}
				waiting++
				if _, lacks := s.lacks(o); !lacks || !slices.Contains(s.waiting, o) {
					t.Fatalf("after %s, order %d waits, and there is enough or it is forgotten", line, o.number)
				}
			}
			if waiting != len(s.waiting) {
				t.Fatalf("after %s, %d orders wait, and not %d", line, len(s.waiting), waiting)
			}
			reserved := map[*warehouse]map[string]Quantity{}
			for _, w := range s.warehouses {
				reserved[w] = map[string]Quantity{}
			}
			for _, o := range s.orders {
				b := o.bill()
				var cost Money
				for _, it := range b.items {
					cost += it.cost()
				}
				if b.net < 0 || b.off < 0 || b.net+b.off != cost {
					t.Fatalf("after %s, the bill is wrong:\n%v", line, b)
				}
				if was, ok := fixed[o.number]; ok && was != b.String() && !(states[o.number] == Sending && strings.HasPrefix(line, "cancel")) {
					t.Fatalf("%s changes a bill from\n%s\nto\n%v", line, was, b)
				}
				if o.state != Draft {
					fixed[o.number] = b.String()
				}
				states[o.number] = o.state
				var costs Money
				for i, it := range b.items {
					costs += b.costs[i]
					r := o.returned[it.sku]
					if r.qty > o.left()[it.sku] || r.refund > b.costs[i] || (r.qty == it.qty && r.refund != b.costs[i]) {
						t.Fatalf("after %s, %v and %v came back of\n%v", line, r.qty, r.refund, o.details())
					}
				}
				if costs != b.total() {
					t.Fatalf("after %s, the lines cost %v in\n%v", line, costs, b)
				}
				if waits, sent := len(o.reserved) > 0, len(o.sent) > 0; waits != (o.state == Placed || o.state == Sending) || sent != (o.state == Sending || o.state == Shipped) {
					t.Fatalf("after %s, order %d is %s, with %d parcels reserved and %d sent", line, o.number, o.state, len(o.reserved), len(o.sent))
				}
				inParcels := map[string]Quantity{}
				for _, p := range o.reserved {
					for _, c := range p.content {
						reserved[p.from][c.sku] += c.qty
						inParcels[c.sku] += c.qty
					}
				}
				for _, p := range o.sent {
					for _, c := range p.content {
						inParcels[c.sku] += c.qty
					}
				}
				if o.state == Draft || o.state == Waiting || o.state == Cancelled {
					continue
				}
				inBill := map[string]Quantity{}
				for _, it := range b.items {
					inBill[it.sku] = it.qty
				}
				if !maps.Equal(inBill, inParcels) {
					t.Fatalf("after %s, order %d has %v, and its parcels %v", line, o.number, inBill, inParcels)
				}
			}
			for _, w := range s.warehouses {
				for sku, p := range s.products {
					if !p.unit.allows(w.have[sku]) || !p.unit.allows(w.reserved[sku]) {
						t.Fatalf("after %s, %s has %v of %s", line, w.name, w.have[sku], sku)
					}
					if w.reserved[sku] != reserved[w][sku] || w.free(sku) < 0 {
						t.Fatalf("after %s, %s has %v of %s, %v reserved, and the orders %v", line, w.name, w.have[sku], sku, w.reserved[sku], reserved[w][sku])
					}
				}
			}
		}
	}
}

func randomSKU() string { return string(rune('A' + rand.Intn(4))) }

// randomQty is above 0 and up to most, and may have decimals.
func randomQty(most int) string { return Quantity(1 + rand.Intn(most*1000)).String() }

// all is everything that a shop shows.
func all(s *Shop) string {
	var b strings.Builder
	b.WriteString(s.stock())
	for _, o := range s.orders {
		b.WriteString(o.details())
	}
	b.WriteString(s.balances())
	return b.String()
}
