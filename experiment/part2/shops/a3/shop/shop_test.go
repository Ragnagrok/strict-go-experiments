package shop

import (
	"fmt"
	"math"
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

// stocked has 10 APPLE and 1 PEN, and the order 1 with 2 APPLE and 1 PEN.
const stocked = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 1
order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
`

// taxed is the order 1 of the example of taxes and discounts of SPEC.md, a draft.
const taxed = `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 12 1.25
code SPRING 10%
receive APPLE 20
receive PEN 1
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# x \"\n  #stock\nstock\norders", ""},
		{"no newline at the end", "order Bo", "order 1\n"},
		{"stock by SKU", "product B b 1.00\nproduct A-1 a 1.00\nproduct A1 a 1.00\nproduct A a 1.00\nreceive B 2\nreceive B 3\nstock\n",
			"A 0\nA-1 0\nA1 0\nB 5\n"},
		{"placed order", stocked + "place 1\nshow 1\nstock\norder Bo\norders\norders placed\norders shipped\n", `order 1
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
order 2
1 Ana Paz placed 5.00
2 Bo draft 0.00
1 Ana Paz placed 5.00
`},
		{"empty order", "order \" a  b \"\nshow 1\n", "order 1\norder 1  a  b : draft\ntotal 0.00\n"},
		{"ship", stocked + "place 1\nship 1\nstock\norders\n", "order 1\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nAPPLE 8\nPEN 0\n1 Ana Paz shipped 5.00\n"},
		{"cancel placed", stocked + "place 1\ncancel 1\nstock\norders cancelled\n", "order 1\nAPPLE 10\nPEN 1\n1 Ana Paz cancelled 5.00\n"},
		{"add again, remove and add", stocked + "add 1 APPLE 3\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n", `order 1
order 1 Ana Paz: draft
  5 x APPLE Red apple 1.50 = 7.50
  1 x PEN Blue pen 2.00 = 2.00
total 9.50
order 1 Ana Paz: draft
  1 x PEN Blue pen 2.00 = 2.00
  1 x APPLE Red apple 1.50 = 1.50
total 3.50
`},
		{"a draft has the names and prices of today", stocked + "product PEN Pen 0.05\nshow 1\n",
			"order 1\norder 1 Ana Paz: draft\n  2 x APPLE Red apple 1.50 = 3.00\n  1 x PEN Pen 0.05 = 0.05\ntotal 3.05\n"},
		{"a placed order, those of when it was placed", stocked +
			"place 1\nproduct PEN Pen 9.00\norders\ncancel 1\nproduct PEN Pen 8.00\nshow 1\n", `order 1
1 Ana Paz placed 5.00
order 1 Ana Paz: cancelled
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
`},
		{"a cancelled draft, those of when it was cancelled", stocked + "product PEN Pen 3.00\ncancel 1\nproduct PEN Pen 9.00\norders\n",
			"order 1\n1 Ana Paz cancelled 6.00\n"},
		{"another name keeps the stock", stocked + "place 1\nproduct PEN Pen 9.00\nstock\n", "order 1\nAPPLE 10 (2 reserved)\nPEN 1 (1 reserved)\n"},
		{"big amounts", "product A a 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\norders\n", "order 1\n1 Bo draft 19999979980000.02\n"},
		{"the example of taxes and discounts", taxed + "place 1\nshow 1\norders\n", `order 1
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
		{"what was placed stays", taxed + "place 1\nproduct APPLE a 9.00 50%\nbulk APPLE 12 7.00\ncode SPRING 1.00\nship 1\nshow 1\n", `order 1
parcel 1 from MAIN: 12 APPLE, 1 PEN
order 1 Ana Paz: shipped
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
parcel 1 from MAIN: 12 APPLE, 1 PEN
`},
		{"a draft is of today: no tax, the bulk stays, the code is the new one", taxed +
			"product APPLE Apple 9.00\nbulk APPLE 12 1.00\ncode SPRING 1.00 PEN\nshow 1\nuse 1 none\nshow 1\n", `order 1
order 1 Ana Paz: draft
  12 x APPLE Apple 1.00 = 12.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.00
net 13.00
tax 21% 0.21
total 13.21
order 1 Ana Paz: draft
  12 x APPLE Apple 1.00 = 12.00
  1 x PEN Blue pen 2.00 = 2.00
net 14.00
tax 21% 0.42
total 14.42
`},
		{"a cancelled draft, with the bill of then", taxed + "cancel 1\ncode SPRING 100%\nbulk APPLE 12 9.00\norders\n",
			"order 1\n1 Ana Paz cancelled 17.03\n"},
		{"the largest bulk that the line reaches", "product A a 5.00\nbulk A 10 3.00\nbulk A 5 4.00\nbulk A 20 6.00\norder Bo\n" +
			"add 1 A 4\norders\nadd 1 A 1\norders\nadd 1 A 5\norders\nadd 1 A 10\norders\n",
			"order 1\n1 Bo draft 20.00\n1 Bo draft 20.00\n1 Bo draft 30.00\n1 Bo draft 120.00\n"},
		{"an amount goes through its lines in order", stocked + "product CAP Cap 4.00 100%\nadd 1 CAP 1\ncode C 5.00 CAP APPLE APPLE\nuse 1 C\nshow 1\n",
			`order 1
order 1 Ana Paz: draft
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
  1 x CAP Cap 4.00 = 4.00
code C -5.00
net 4.00
tax 100% 2.00
total 6.00
`},
		{"no more than what they cost, and a tax of nothing", "product A a 1.00 5%\ncode C 9.00\norder Bo\nuse 1 C\nshow 1\nadd 1 A 1\nshow 1\n",
			`order 1
order 1 Bo: draft
code C -0.00
net 0.00
total 0.00
order 1 Bo: draft
  1 x A a 1.00 = 1.00
code C -1.00
net 0.00
tax 5% 0.00
total 0.00
`},
		{"half cents up: the code and the tax, by line", "product A a 0.05 10%\nproduct B b 0.05 10%\nproduct C c 0.05 9%\norder Bo\n" +
			"add 1 A 1\nadd 1 B 1\nadd 1 C 1\nshow 1\ncode H 50% A B\nuse 1 H\nshow 1\n", `order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.05 = 0.05
net 0.15
tax 9% 0.00
tax 10% 0.02
total 0.17
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.05 = 0.05
code H -0.06
net 0.09
tax 9% 0.00
tax 10% 0.00
total 0.09
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// spread has 6 APPLE in MAIN and 4 in SOUTH, 3 PEN in SOUTH and 1 CAP in NORTH, made in that order, and the order 1.
const spread = `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00
product CAP Cap 4.00 21%
warehouse SOUTH
warehouse NORTH
receive APPLE 6
receive APPLE 4 SOUTH
receive PEN 3 SOUTH
receive CAP 1 NORTH
order Ana
`

// Each input goes after spread.
func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"stock", "product BAG Bag 1.00\nadd 1 APPLE 3\nplace 1\nstock\n", `APPLE 10 (3 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4
BAG 0
CAP 1
  NORTH 1
PEN 3
  SOUTH 3
`},
		{"move", "move APPLE 6 MAIN NORTH\nmove PEN 3 SOUTH SOUTH\nstock\n",
			"APPLE 10\n  SOUTH 4\n  NORTH 6\nCAP 1\n  NORTH 1\nPEN 3\n  SOUTH 3\n"},
		{"what is reserved does not move", "add 1 APPLE 4\nplace 1\nmove APPLE 3 MAIN SOUTH\nmove APPLE 2 MAIN SOUTH\nstock\n",
			"error: not enough APPLE in MAIN\nAPPLE 10 (4 reserved)\n  MAIN 4 (4 reserved)\n  SOUTH 6\nCAP 1\n  NORTH 1\nPEN 3\n  SOUTH 3\n"},
		{"a line whole in the first that has it all", "receive APPLE 3 SOUTH\nadd 1 APPLE 7\nplace 1\nship 1\n", "parcel 1 from SOUTH: 7 APPLE\n"},
		{"or from each, in order", "receive APPLE 5 NORTH\nadd 1 PEN 1\nadd 1 APPLE 8\nplace 1\nship 1\nstock\n", `parcel 1 from MAIN: 6 APPLE
parcel 2 from SOUTH: 1 PEN, 2 APPLE
APPLE 7
  SOUTH 2
  NORTH 5
CAP 1
  NORTH 1
PEN 2
  SOUTH 2
`},
		{"in parts", "add 1 CAP 1\nadd 1 APPLE 7\nadd 1 PEN 2\nplace 1\nship 1 SOUTH\norders sending\nshow 1\nship 1\nship 1\nshow 1\n",
			`parcel 1 from SOUTH: 1 APPLE, 2 PEN
1 Ana sending 20.39
order 1 Ana: sending
  1 x CAP Cap 4.00 = 4.00
  7 x APPLE Red apple 1.50 = 10.50
  2 x PEN Blue pen 2.00 = 4.00
net 18.50
tax 10% 1.05
tax 21% 0.84
total 20.39
parcel 1 from SOUTH: 1 APPLE, 2 PEN
parcel 2 from MAIN: 6 APPLE
parcel 3 from NORTH: 1 CAP
error: order 1 is shipped
order 1 Ana: shipped
  1 x CAP Cap 4.00 = 4.00
  7 x APPLE Red apple 1.50 = 10.50
  2 x PEN Blue pen 2.00 = 4.00
net 18.50
tax 10% 1.05
tax 21% 0.84
total 20.39
parcel 1 from SOUTH: 1 APPLE, 2 PEN
parcel 2 from MAIN: 6 APPLE
parcel 3 from NORTH: 1 CAP
`},
		{"the only parcel, by its warehouse", "add 1 PEN 1\nplace 1\nship 1 SOUTH\norders\n", "parcel 1 from SOUTH: 1 PEN\n1 Ana shipped 2.00\n"},
		// The price of bulk stays, and the code is the one of when it was placed.
		{"cancel what has not left", "bulk APPLE 10 1.00\ncode C 5.00\nuse 1 C\nadd 1 CAP 1\nadd 1 APPLE 10\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\n" +
			"code C 100%\nproduct APPLE a 9.00 50%\nbulk APPLE 1 8.00\ncancel 1\nshow 1\nstock\ncancel 1\n", `parcel 1 from SOUTH: 4 APPLE, 1 PEN
order 1 Ana: shipped
  4 x APPLE Red apple 1.00 = 4.00
  1 x PEN Blue pen 2.00 = 2.00
code C -5.00
net 1.00
tax 10% 0.00
total 1.00
parcel 1 from SOUTH: 4 APPLE, 1 PEN
APPLE 6
  MAIN 6
CAP 1
  NORTH 1
PEN 2
  SOUTH 2
error: order 1 is shipped
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := strings.TrimPrefix(answers(t, spread+c.input), "order 1\n"); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// back has the order 1, shipped but for 1 PEN in SOUTH: 3 APPLE that cost 1.00 in all, and 2 PEN that cost 4.40.
const back = `product APPLE Apple 0.50
product PEN Pen 2.00 10%
warehouse SOUTH
receive APPLE 3
receive PEN 1
receive PEN 1 SOUTH
code C 0.50 APPLE
order "Ana Paz"
use 1 C
add 1 APPLE 3
add 1 PEN 2
place 1
ship 1 MAIN
`

// Each input goes after back.
func TestReturnsAndAccounts(t *testing.T) {
	const bill = `  3 x APPLE Apple 0.50 = 1.50
  2 x PEN Pen 2.00 = 4.00
code C -0.50
net 5.00
tax 10% 0.40
total 5.40
parcel 1 from MAIN: 3 APPLE, 1 PEN
`
	for _, c := range []struct{ name, input, want string }{
		{"the roundings do not add up", "return 1 APPLE 1\nreturn 1 APPLE 1\nreturn 1 APPLE 1 SOUTH\nreturn 1 APPLE 1\nstock\n",
			`refund 0.33
refund 0.34
refund 0.33
error: not enough APPLE was sent
APPLE 3
  MAIN 2
  SOUTH 1
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
`},
		{"show has them by line, and what is still to send can be sent", "return 1 PEN 1\nreturn 1 PEN 1\nreturn 1 APPLE 2\nshow 1\n" +
			"cancel 1\nship 1\ncancel 1\nreturn 1 PEN 1\nshow 1\nbalance \"Ana Paz\"\n",
			"refund 2.20\nerror: not enough PEN was sent\nrefund 0.67\norder 1 Ana Paz: sending\n" + bill +
				"returned 2 APPLE 0.67\nreturned 1 PEN 2.20\nerror: order 1 has returns\nparcel 2 from SOUTH: 1 PEN\n" +
				"error: order 1 is shipped\nrefund 2.20\norder 1 Ana Paz: shipped\n" + bill +
				"parcel 2 from SOUTH: 1 PEN\nreturned 2 APPLE 0.67\nreturned 2 PEN 4.40\nAna Paz owes 0.33\n"},
		{"after a cancel in parts, of the line that is left", "cancel 1\nreturn 1 PEN 1\nbalance \"Ana Paz\"\n", "refund 2.20\nAna Paz owes 1.00\n"},
		{"what comes back can be sold again", "return 1 APPLE 3\norder Bo\nadd 2 APPLE 3\nplace 2\nship 2\n",
			"refund 1.00\norder 2\nparcel 1 from MAIN: 3 APPLE\n"},
		{"balance", "balance \"Ana Paz\"\npay \"Ana Paz\" 5.40\nbalance \"Ana Paz\"\npay \"Ana Paz\" 0.05\nbalance \"Ana Paz\"\n",
			"Ana Paz owes 5.40\nAna Paz owes nothing\nAna Paz is owed 0.05\n"},
		{"customers, by name, whatever their orders", "order b\norder Ñu\norder Zoe\norder \"b\"\ncancel 4\npay Zoe 10.00\n" +
			"add 2 APPLE 1\ncustomers\n",
			"order 2\norder 3\norder 4\norder 5\nAna Paz owes 5.40\nZoe is owed 10.00\nb owes nothing\nÑu owes nothing\n"},
		{"a cancelled order is not owed", "receive PEN 1\norder Bo\nadd 2 PEN 1\nplace 2\nbalance Bo\ncancel 2\nbalance Bo\n",
			"order 2\nBo owes 2.20\nBo owes nothing\n"},
		{"limit", "receive PEN 9\norder \"Ana Paz\"\nadd 2 PEN 1\nlimit \"Ana Paz\" 7.59\nplace 2\nshow 2\nlimit \"Ana Paz\" 7.60\nplace 2\n" +
			"order \"Ana Paz\"\nadd 3 PEN 1\nplace 3\nlimit \"Ana Paz\" none\nplace 3\nbalance \"Ana Paz\"\n", `order 2
error: Ana Paz would owe 7.60, over 7.59
order 2 Ana Paz: draft
  1 x PEN Pen 2.00 = 2.00
net 2.00
tax 10% 0.20
total 2.20
order 3
error: Ana Paz would owe 9.80, over 7.60
Ana Paz owes 9.80
`},
		{"a limit of nothing, for who paid before", "receive PEN 9\norder Bo\nadd 2 PEN 1\nlimit Bo 0.00\nplace 2\npay Bo 2.20\nplace 2\nbalance Bo\n",
			"order 2\nerror: Bo would owe 2.20, over 0.00\nBo owes nothing\n"},
		{"big amounts", "product A a 9999999.99 100%\nreceive A 999999\norder Bo\nadd 2 A 999999\nplace 2\nship 2\nreturn 2 A 999998\nreturn 2 A 1\n",
			"order 2\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nrefund 19999999.98\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := "order 1\nparcel 1 from MAIN: 3 APPLE, 1 PEN\n"
			if got := strings.TrimPrefix(answers(t, back+c.input), before); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestByTheKilo(t *testing.T) {
	const kilos = `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 7.250
receive APPLE 2.75 SOUTH
receive PEN 2.0
order "Ana Paz"
`
	for _, c := range []struct{ name, input, want string }{
		{"the example", "add 1 APPLE 1.25\nadd 1 PEN 2\nplace 1\nship 1\nreturn 1 APPLE 0.50\nshow 1\n" +
			"order Bo\nadd 2 APPLE 2\nplace 2\nmove APPLE 0.5 MAIN SOUTH\nmove APPLE 0.5 SOUTH MAIN\nstock\n", `parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
order 2
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 0
`},
		{"in two parcels", "add 1 APPLE 9.999\nplace 1\nship 1\nstock\n",
			"parcel 1 from MAIN: 7.25 kg APPLE\nparcel 2 from SOUTH: 2.749 kg APPLE\nAPPLE 0.001 kg\n  SOUTH 0.001 kg\nPEN 2\n  MAIN 2\n"},
		{"bulk, tax and code", "product APPLE Apple 1.50 10% kg\nbulk APPLE 2.5 1.11\ncode C 50%\nuse 1 C\nadd 1 APPLE 2.499\nshow 1\n" +
			"add 1 APPLE 0.001\nshow 1\n", `order 1 Ana Paz: draft
  2.499 kg x APPLE Apple 1.50 = 3.75
code C -1.88
net 1.87
tax 10% 0.19
total 2.06
order 1 Ana Paz: draft
  2.5 kg x APPLE Apple 1.11 = 2.78
code C -1.39
net 1.39
tax 10% 0.14
total 1.53
`},
		{"none of it, and a hundred", "product HAM Ham 9.00 kg\nstock\nreceive HAM 100\nstock\n",
			"APPLE 10 kg\n  MAIN 7.25 kg\n  SOUTH 2.75 kg\nHAM 0 kg\nPEN 2\n  MAIN 2\n" +
				"APPLE 10 kg\n  MAIN 7.25 kg\n  SOUTH 2.75 kg\nHAM 100 kg\n  MAIN 100 kg\nPEN 2\n  MAIN 2\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := strings.TrimPrefix(answers(t, kilos+c.input), "order 1\n"); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Each input goes after stocked, with 2 PEN more in the order 1, which are not there.
func TestWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"what it has is of when it began to wait, and it is owed", "place 1\nproduct PEN Pen 9.00\nshow 1\norders waiting\nstock\ncustomers\n" +
			"receive PEN 1\nreceive PEN 1\nreceive PEN 1\nstock\nship 1\nshow 1\n", `order 1 waits for PEN
order 1 Ana Paz: waiting
  2 x APPLE Red apple 1.50 = 3.00
  3 x PEN Blue pen 2.00 = 6.00
total 9.00
1 Ana Paz waiting 9.00
APPLE 10
PEN 1
Ana Paz owes 9.00
order 1 placed
APPLE 10 (2 reserved)
PEN 4 (3 reserved)
parcel 1 from MAIN: 2 APPLE, 3 PEN
order 1 Ana Paz: shipped
  2 x APPLE Red apple 1.50 = 3.00
  3 x PEN Blue pen 2.00 = 6.00
total 9.00
parcel 1 from MAIN: 2 APPLE, 3 PEN
`},
		{"the first line that lacks", "add 1 APPLE 9\nplace 1\n", "order 1 waits for APPLE\n"},
		{"the limit goes before, and is not looked at again", "limit \"Ana Paz\" 8.99\nplace 1\norders\nlimit \"Ana Paz\" 9.00\nplace 1\n" +
			"limit \"Ana Paz\" 0.00\nreceive PEN 2\n",
			"error: Ana Paz would owe 9.00, over 8.99\n1 Ana Paz draft 9.00\norder 1 waits for PEN\norder 1 placed\n"},
		{"who began first goes first, and one that cannot does not stop the next", "order Bo\nadd 2 PEN 2\norder Cy\nadd 3 PEN 2\nplace 3\nplace 1\nplace 2\n" +
			"receive PEN 1\nreceive PEN 2\nreceive PEN 9\n", `order 2
order 3
order 3 waits for PEN
order 1 waits for PEN
order 2 waits for PEN
order 3 placed
order 2 placed
order 1 placed
`},
		{"cancel, of one that waits and of one that has it", "place 1\norder Bo\nadd 2 PEN 1\nplace 2\norder Cy\nadd 3 PEN 1\nplace 3\ncancel 1\norders\n" +
			"cancel 2\nreceive PEN 5\ncustomers\n", `order 1 waits for PEN
order 2
order 3
order 3 waits for PEN
1 Ana Paz cancelled 9.00
2 Bo placed 2.00
3 Cy waiting 2.00
order 3 placed
Ana Paz owes nothing
Bo owes nothing
Cy owes 2.00
`},
		{"return", "order Bo\nadd 2 PEN 1\nplace 2\nship 2\norder Cy\nadd 3 PEN 1\nplace 3\nreturn 2 PEN 1\n",
			"order 2\nparcel 1 from MAIN: 1 PEN\norder 3\norder 3 waits for PEN\nrefund 2.00\norder 3 placed\n"},
		{"cancel in parts", "warehouse SOUTH\nreceive PEN 2 SOUTH\nplace 1\nship 1 MAIN\norder Bo\nadd 2 PEN 2\nplace 2\ncancel 1\nship 2\n",
			"parcel 1 from MAIN: 2 APPLE, 1 PEN\norder 2\norder 2 waits for PEN\norder 2 placed\nparcel 1 from SOUTH: 2 PEN\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := strings.TrimPrefix(answers(t, stocked+"add 1 PEN 2\n"+c.input), "order 1\n"); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Each command goes after stocked and the lines of before, and says only that.
func TestErrors(t *testing.T) {
	for _, c := range []struct{ before, command, want string }{
		{"", "receive NO 1", "no product NO"},
		{"", "add 7 NO 1", "no order 7"},
		{"place 1\n", "add 1 NO 1", "no product NO"},
		{"place 1\n", "add 1 PEN 1", "order 1 is placed"},
		{"", "remove 7 NO", "no order 7"},
		{"cancel 1\n", "remove 1 NO", "order 1 is cancelled"},
		{"", "remove 1 NO", "order 1 has no NO"},
		{"", "place 7", "no order 7"},
		{"place 1\nship 1\n", "place 1", "order 1 is shipped"},
		{"remove 1 PEN\nremove 1 APPLE\n", "place 1", "order 1 is empty"},
		{"", "ship 7", "no order 7"},
		{"", "ship 1", "order 1 is draft"},
		{"place 1\nship 1\n", "ship 1", "order 1 is shipped"},
		{"", "cancel 7", "no order 7"},
		{"place 1\nship 1\n", "cancel 1", "order 1 is shipped"},
		{"cancel 1\n", "cancel 1", "order 1 is cancelled"},
		{"", "show 7", "no order 7"},
		{"", "bulk NO 1 1.00", "no product NO"},
		{"", "code C 10% PEN NO NEITHER", "no product NO"},
		{"", "use 7 C", "no order 7"},
		{"place 1\n", "use 1 C", "no code C"},
		{"code C 1.00\nplace 1\n", "use 1 C", "order 1 is placed"},
		{"cancel 1\n", "use 1 none", "order 1 is cancelled"},
		{"", "warehouse MAIN", "warehouse MAIN exists"},
		{"warehouse SOUTH\n", "warehouse SOUTH", "warehouse SOUTH exists"},
		{"", "receive NO 1 SOUTH", "no product NO"},
		{"", "receive PEN 1 SOUTH", "no warehouse SOUTH"},
		{"", "move NO 1 SOUTH NORTH", "no product NO"},
		{"", "move PEN 9 SOUTH NORTH", "no warehouse SOUTH"},
		{"", "move PEN 9 MAIN NORTH", "no warehouse NORTH"},
		{"warehouse SOUTH\n", "move PEN 1 SOUTH MAIN", "not enough PEN in SOUTH"},
		{"", "move PEN 2 MAIN MAIN", "not enough PEN in MAIN"},
		{"", "ship 7 SOUTH", "no order 7"},
		{"", "ship 1 SOUTH", "no warehouse SOUTH"},
		{"", "ship 1 MAIN", "order 1 is draft"},
		{"place 1\nship 1\n", "ship 1 MAIN", "order 1 is shipped"},
		{"warehouse SOUTH\nplace 1\n", "ship 1 SOUTH", "order 1 has nothing in SOUTH"},
		{"warehouse SOUTH\nreceive PEN 1 SOUTH\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\n", "ship 1 SOUTH", "order 1 has nothing in SOUTH"},
		{"warehouse SOUTH\nreceive PEN 1 SOUTH\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\n", "add 1 PEN 1", "order 1 is sending"},
		{"warehouse SOUTH\nreceive PEN 1 SOUTH\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\n", "place 1", "order 1 is sending"},
		{"", "return 7 NO 1 SOUTH", "no order 7"},
		{"", "return 1 NO 1 SOUTH", "no warehouse SOUTH"},
		{"place 1\n", "return 1 NO 1", "order 1 is placed"},
		{"cancel 1\n", "return 1 PEN 1 MAIN", "order 1 is cancelled"},
		{"place 1\nship 1\n", "return 1 NO 1", "order 1 has no NO"},
		{"place 1\nship 1\n", "return 1 PEN 2", "not enough PEN was sent"},
		{"place 1\nship 1\nreturn 1 PEN 1\n", "return 1 PEN 1", "not enough PEN was sent"},
		{"place 1\nship 1\nreturn 1 PEN 1\n", "cancel 1", "order 1 is shipped"},
		{"", "pay Ana 1.00", "no customer Ana"},
		{"", "balance Ana", "no customer Ana"},
		{"", "limit Ana none", "no customer Ana"},
		{"limit \"Ana Paz\" 0.00\nadd 1 PEN 1\n", "place 1", "Ana Paz would owe 7.00, over 0.00"},
		{"limit \"Ana Paz\" 4.99\n", "place 1", "Ana Paz would owe 5.00, over 4.99"},
		// What waits.
		{"add 1 PEN 1\nplace 1\n", "place 1", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\n", "ship 1", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\n", "ship 1 MAIN", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\n", "add 1 PEN 1", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\n", "remove 1 PEN", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\n", "use 1 none", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\n", "return 1 PEN 1", "order 1 is waiting"},
		{"add 1 PEN 1\nplace 1\ncancel 1\n", "cancel 1", "order 1 is cancelled"},
		// How each is sold.
		{"", "product PEN Pen 1.00 kg", "PEN is sold by the unit"},
		{"product HAM Ham 9.00 kg\n", "product HAM Ham 1.00 5%", "HAM is sold by the kilo"},
		{"", "receive NO 1.5", "no product NO"},
		{"", "receive PEN 1.5 SOUTH", "no warehouse SOUTH"},
		{"", "receive PEN 1.5", "PEN is sold by the unit"},
		{"", "move PEN 9.5 MAIN SOUTH", "no warehouse SOUTH"},
		{"", "move PEN 9.5 MAIN MAIN", "PEN is sold by the unit"},
		{"", "bulk NO 1.5 1.00", "no product NO"},
		{"", "bulk PEN 1.5 1.00", "PEN is sold by the unit"},
		{"", "add 7 PEN 1.5", "no order 7"},
		{"", "add 1 NO 1.5", "no product NO"},
		{"place 1\n", "add 1 PEN 1.5", "PEN is sold by the unit"},
		{"", "return 7 PEN 1.5", "no order 7"},
		{"place 1\n", "return 1 PEN 1.5 SOUTH", "no warehouse SOUTH"},
		{"place 1\n", "return 1 PEN 1.5", "order 1 is placed"},
		{"place 1\nship 1\n", "return 1 NO 1.5", "order 1 has no NO"},
		{"place 1\nship 1\n", "return 1 PEN 1.5", "PEN is sold by the unit"},
	} {
		t.Run(c.before+c.command, func(t *testing.T) {
			before := answers(t, stocked+c.before)
			got := strings.TrimPrefix(answers(t, stocked+c.before+c.command+"\n"), before)
			if want := "error: " + c.want + "\n"; got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestForms(t *testing.T) {
	good := []string{
		"product A a 0.01", "product T-SHIRT2 a 1200.00", "  product   A-  \"a  b\"   9999999.99  ", "product A #1 1.00",
		"receive A 999999", "stock", "order Bo", `order "Bo"`, `order " "`, "order José", "add 1 A 1", "remove 1 A", "place 1",
		"ship 1", "cancel 1", "show 999999", "orders", "orders draft", "orders placed", "orders shipped", "orders cancelled",
		"product A a 1.00 0%", "product A a 1.00 7%", "product A a 1.00 100%", "bulk A 1 0.01", "code C 1%", "code C-1 100% A",
		"code C 0.01 A B A", "use 1 C", "use 1 NONE", "use 1 none",
		"warehouse W-1", "receive A 1 W", "move A 1 W W", "ship 1 W", "orders sending",
		"return 1 A 1", "return 1 A 1 W", "pay Bo 0.01", `pay "Ana Paz" 1.00`, "balance none", `balance "Ana Paz"`, "customers",
		"limit Bo 0.00", "limit Bo 1.00", "limit Bo none", "limit none none",
		"product A a 1.00 kg", "product A a 1.00 7% kg", "product A kg 1.00 kg", "orders waiting", "receive A 0.5", "receive A 0.001",
		"receive A 1.50", "receive A 999999.999", "add 1 A 2.5", "move A 0.125 W W", "bulk A 2.0 1.00", "return 1 A 2.5 W",
	}
	bad := []string{
		"sell", "Stock", "stock 1", `"stock"`, "product A a", "product A a 1.00 x", "product a a 1.00", "product 1A a 1.00",
		"product A_ a 1.00", `product "A" a 1.00`, `product A a "1.00"`, "product A a 0.00", "product A a 1", "product A a 1.0",
		"product A a 1.000", "product A a 01.00", "product A a 00.05", "product A a .05", "product A a 10000000.00",
		"product A a -1.00", "product A a 1,00", "receive A 0", "receive A 01", "receive A 1000000", "receive A -1",
		"receive A +1", "receive A", `receive A "1"`, "order", "order Ana Paz", `order ""`, `order "Ana`, `order Ana"`,
		`order "Ana"Paz`, `order "Ana""Paz"`, `order A"n"a`, `order "Ana" "`, "add 1 A", "add 0 A 1", "add A 1 1",
		"remove 1", "remove 1 A 1", "place", "place x", "place 1 1", "ship", "cancel", "show", "show 0", "show 1000000",
		"orders sent", "orders Placed", `orders "placed"`, "orders placed placed",
		"product A a 1.00 10", "product A a 1.00 %", "product A a 1.00 00%", "product A a 1.00 07%", "product A a 1.00 101%",
		"product A a 1.00 1.5%", "product A a 1.00 -1%", `product A a 1.00 "10%"`, "product A a 1.00 10% x", "product A a 10%",
		"bulk A 1", "bulk A 0 1.00", "bulk A 1 0.00", "bulk A 1 1.00 1", "bulk A 1 10%", "bulk a 1 1.00",
		"code C", "code c 10%", "code none 10%", "code C 0%", "code C 0.00", "code C 101%", "code C 10", `code C "10%"`, "code C 10% a",
		`code C 10% "A"`, "use 1", "use C", "use 1 c", `use 1 "none"`, "use 1 none none", "use 1 C C", "use 0 C",
		"warehouse", "warehouse w", `warehouse "W"`, "warehouse W W", "receive A 1 w", "receive A 1 W W", `receive A 1 "W"`,
		"move A 1 W", "move A 0 W W", "move A W W", "move A 1 W w", "move A 1 W W W", "ship 1 w", "ship W", "ship 1 W W", "ship 1 1",
		"return 1 A", "return A 1", "return 1 A 0", "return 1 A 1 w", "return 1 A 1 W W", "pay Bo", "pay Bo 0.00", "pay Bo 1", "pay 1.00",
		"pay Bo 1.00 1", "balance", "balance Ana Paz", "customers Bo", "limit Bo", "limit Bo None", `limit Bo "none"`, "limit Bo 5",
		"limit Bo none 1", "limit Bo 1.00 1",
		"product A a 1.00 kg 7%", "product A a 1.00 kg kg", "product A a 1.00 7% kg kg", `product A a 1.00 "kg"`, "product A a 1.00 KG",
		"product A a kg", "receive A 0.0", "receive A 0.000", "receive A 00.5", "receive A .5", "receive A 1.", "receive A 1.0000",
		"receive A 01.5", "receive A 1000000.5", "receive A 1,5", "receive A 1.5kg", "receive A 1 kg", "receive A 1.2.3", "receive A -0.5",
		`receive A "1.5"`, "add 1.5 A 1", "place 1.0", "bulk A 0.0 1.00",
	}
	for _, line := range good {
		if _, ok := readCommand(line); !ok {
			t.Errorf("%s: a bad command", line)
		}
	}
	for _, line := range bad {
		if got := New().answer(line); got != "error: bad command\n" {
			t.Errorf("%s: says %q", line, got)
		}
	}
}

func TestLongLine(t *testing.T) {
	name := strings.Repeat("a", 1<<20)
	if got := answers(t, "order "+name+"\norders\n"); got != "order 1\n1 "+name+" draft 0.00\n" {
		t.Errorf("says %d bytes", len(got))
	}
}

// everything is all that can be seen of a shop.
func everything(s *Shop) string {
	var b strings.Builder
	b.WriteString(s.answer("stock") + s.answer("orders") + s.answer("customers"))
	for _, o := range s.orders {
		b.WriteString(s.answer(fmt.Sprintf("show %d", o.number)))
	}
	return b.String()
}

func TestPercentOf(t *testing.T) {
	for _, c := range []struct {
		rate percent
		of   money
		want money
	}{
		{50, 1, 1}, {49, 1, 0}, {10, 4, 0}, {10, 5, 1}, {21, 150, 32}, {0, 999, 0}, {100, 999, 999},
		{100, 9e18, 9e18}, {50, 9e18 + 1, 45e17 + 1},
	} {
		if got := c.rate.of(c.of); got != c.want {
			t.Errorf("%v of %v: %v, want %v", c.rate, c.of, got, c.want)
		}
	}
}

func TestTimes(t *testing.T) {
	for _, c := range []struct {
		of   money
		x, n measure
		want money
	}{
		{100, 1, 3, 33}, {100, 2, 3, 67}, {1, 1, 2, 1}, {1, 1, 3, 0}, {0, 1, 1, 0}, {5, 3, 3, 5}, {9e18, 999999, 999999, 9e18}, {9e18, 1, 2, 45e17},
		{150, 1250, one, 188}, {999999999, 999999999, one, 999999998000000}, {1, 499, one, 0}, {1, 500, one, 1},
	} {
		if got := c.of.times(c.x, c.n); got != c.want {
			t.Errorf("%v of %v of %v: %v, want %v", c.x, c.n, c.of, got, c.want)
		}
	}
}

// With random commands, what is reserved in each warehouse is what the orders have still to send from it, there is always
// that much, nothing is lost, an error changes nothing, what is not a draft does not change what it costs, nor does an
// order when its state changes, but for one that is cancelled in parts, and a bill adds up. What the returns of a line
// gave back is its part of what the line cost, no order is placed over the limit of its customer, and what each owes is
// what was placed and not cancelled, less what was given back and paid. Those that wait are in the order in which they began to, and there is not enough for any.
func TestRandomCommands(t *testing.T) {
	commands := []func() string{
		func() string { return fmt.Sprintf("product %s n%d %d.50%s", sku(), rand.Intn(9), 1+rand.Intn(9), kg()) },
		func() string {
			return fmt.Sprintf("product %s n %d.05 %d%%%s", sku(), rand.Intn(9), rand.Intn(101), kg())
		},
		func() string { return fmt.Sprintf("bulk %s %s %d.35", sku(), qty(9), rand.Intn(9)) },
		func() string { return fmt.Sprintf("code %s %d%% %s", sku(), 1+rand.Intn(100), sku()) },
		func() string { return fmt.Sprintf("code %s %d.15", sku(), rand.Intn(30)) },
		func() string { return fmt.Sprintf("use %d %s", 1+rand.Intn(4), sku()) },
		func() string { return fmt.Sprintf("use %d none", 1+rand.Intn(4)) },
		func() string { return fmt.Sprintf("receive %s %s", sku(), qty(4)) },
		func() string { return fmt.Sprintf("receive %s %s %s", sku(), qty(4), place()) },
		func() string { return fmt.Sprintf("receive %s %s %s", sku(), qty(4), place()) },
		func() string { return fmt.Sprintf("warehouse %s", place()) },
		func() string { return fmt.Sprintf("move %s %s %s %s", sku(), qty(4), place(), place()) },
		func() string { return fmt.Sprintf("ship %d %s", 1+rand.Intn(4), place()) },
		func() string { return fmt.Sprintf("ship %d %s", 1+rand.Intn(4), place()) },
		func() string { return "order " + customerName() },
		func() string { return fmt.Sprintf("return %d %s %s", 1+rand.Intn(4), sku(), qty(2)) },
		func() string {
			return fmt.Sprintf("return %d %s %s %s", 1+rand.Intn(4), sku(), qty(2), place())
		},
		func() string { return fmt.Sprintf("pay %s %d.25", customerName(), rand.Intn(20)) },
		func() string { return fmt.Sprintf("limit %s %d.00", customerName(), rand.Intn(60)) },
		func() string { return fmt.Sprintf("limit %s none", customerName()) },
		func() string { return fmt.Sprintf("add %d %s %s", 1+rand.Intn(4), sku(), qty(5)) },
		func() string { return fmt.Sprintf("add %d %s %s", 1+rand.Intn(4), sku(), qty(5)) },
		func() string { return fmt.Sprintf("remove %d %s", 1+rand.Intn(4), sku()) },
		func() string { return fmt.Sprintf("place %d", 1+rand.Intn(4)) },
		func() string { return fmt.Sprintf("ship %d", 1+rand.Intn(4)) },
		func() string { return fmt.Sprintf("cancel %d", 1+rand.Intn(4)) },
	}
	// Each script starts with an order that has to leave in two parcels, for those that are cancelled in parts not to be rare.
	start := []string{
		"product A a 1.00", "product B b 2.00 7% kg", "warehouse SOUTH", "receive A 5", "receive B 5 SOUTH",
		"order Ana", "add 1 A 3", "add 1 B 2.125", "place 1",
	}
	inParts, wholeBack, waited := 0, 0, 0
	for range 500 {
		s, script, received := New(), "", map[string]measure{}
		var waits []int                                         // the numbers of the orders that wait
		refunds, paid := map[string]money{}, map[string]money{} // by order and SKU, and by customer
		for i := range 120 {
			command := commands[rand.Intn(len(commands))]()
			if i < len(start) {
				command = start[i]
			}
			script += command + "\n"
			before, fixed := everything(s), map[int]string{}
			changesState := slices.Contains([]string{"place", "ship", "cancel"}, strings.Fields(command)[0])
			for _, o := range s.orders {
				if o.state == sending && len(o.returns) == 0 && command == fmt.Sprintf("cancel %d", o.number) {
					inParts++
					fixed[o.number] = s.billOf(o).withOnly(o.linesSent()).String()
				} else if o.state != draft || changesState {
					fixed[o.number] = s.billOf(o).String()
				}
			}
			answer := s.answer(command)
			failed := strings.HasPrefix(answer, "error")
			if failed && everything(s) != before {
				t.Fatalf("an error changes the shop:\n%s", script)
			}
			if words := strings.Fields(command); !failed {
				switch words[0] {
				case "receive":
					received[words[1]] += thousandths(t, words[2])
				case "return":
					refunds[words[1]+" "+words[2]] += cents(t, strings.Fields(answer)[1])
				case "pay":
					paid[words[1]] += cents(t, words[2])
				case "place":
					for _, o := range s.orders {
						if c := o.customer; fmt.Sprint(o.number) == words[1] && c.limit != nil && c.owes() > *c.limit {
							t.Fatalf("%s owes %v, over %v:\n%s", c.name, c.owes(), *c.limit, script)
						}
					}
				}
			}
			for l := range strings.Lines(answer) {
				var n int
				var product string
				if _, err := fmt.Sscanf(l, "order %d waits for %s", &n, &product); err == nil {
					waits = append(waits, n)
				} else if strings.HasSuffix(l, " placed\n") && !failed {
					if _, err := fmt.Sscanf(l, "order %d placed", &n); err != nil || !slices.Contains(waits, n) {
						t.Fatalf("%q, of one that did not wait:\n%s", l, script)
					}
					waited++
				}
			}
			waits = slices.DeleteFunc(waits, func(n int) bool { return s.orders[n-1].state != waiting })
			var queue []int
			for _, o := range s.waiting {
				queue = append(queue, o.number)
				if _, missing := s.pack(o.lines); missing == "" {
					t.Fatalf("order %d waits for nothing:\n%s", o.number, script)
				}
			}
			if !slices.Equal(queue, waits) {
				t.Fatalf("%v wait, want %v:\n%s", queue, waits, script)
			}
			owed := map[string]money{}                                   // by customer
			reserved, sent := map[string]measure{}, map[string]measure{} // by warehouse and SKU, and by SKU
			for _, o := range s.orders {
				if was, ok := fixed[o.number]; ok && s.billOf(o).String() != was {
					t.Fatalf("order %d changes its lines:\n%s", o.number, script)
				}
				b, cost := s.billOf(o), money(0)
				for _, l := range b.lines {
					cost += l.cost()
				}
				if b.taken < 0 || b.net < 0 || b.taken+b.net != cost || b.total() < b.net || b.total() > 2*b.net {
					t.Fatalf("order %d does not add up:\n%v%s", o.number, b, script)
				}
				if (o.state == waiting) != slices.Contains(waits, o.number) || (len(o.toSend) > 0) != (o.state == placed || o.state == sending) || (len(o.sent) > 0) != (o.state == sending || o.state == shipped) {
					t.Fatalf("order %d is %s, with %d to send and %d sent:\n%s", o.number, o.state, len(o.toSend), len(o.sent), script)
				}
				if o.state != draft && o.state != cancelled {
					owed[o.customer.name] += b.total()
				}
				for _, l := range b.lines {
					r, gave := o.returns[l.sku], refunds[fmt.Sprintf("%d %s", o.number, l.sku)]
					whole := l.net() + l.tax.of(l.net())
					if r.refund != gave || gave != (2*whole*money(r.qty)+money(l.qty))/(2*money(l.qty)) {
						t.Fatalf("order %d gave back %v for %v of %v %s, of %v:\n%s", o.number, gave, r.qty, l.qty, l.sku, whole, script)
					}
					if r.qty == l.qty {
						wholeBack++
					}
					owed[o.customer.name] -= gave
					sent[l.sku] -= r.qty
				}
				inParcels := map[string]measure{}
				for _, p := range o.toSend {
					for _, l := range p.lines {
						reserved[p.from.name+" "+l.sku] += l.qty
						inParcels[l.sku] += l.qty
					}
				}
				for _, p := range o.sent {
					for _, l := range p.lines {
						sent[l.sku] += l.qty
						inParcels[l.sku] += l.qty
					}
				}
				for _, l := range o.lines {
					if !slices.Contains([]state{draft, waiting, cancelled}, o.state) && inParcels[l.sku] != l.qty {
						t.Fatalf("order %d has %v %s, and its parcels %v:\n%s", o.number, l.qty, l.sku, inParcels[l.sku], script)
					}
				}
			}
			for name, c := range s.customers {
				if want := owed[name] - paid[name]; c.owes() != want {
					t.Fatalf("%s owes %v, want %v:\n%s", name, c.owes(), want, script)
				}
			}
			for sku := range s.products {
				have := measure(0)
				for _, w := range s.warehouses {
					q, want := w.stock[sku], reserved[w.name+" "+sku]
					if q.reserved != want || q.free() < 0 {
						t.Fatalf("%s in %s: %v, and the orders have %v:\n%s", sku, w.name, q, want, script)
					}
					have += q.have
				}
				if have+sent[sku] != received[sku] {
					t.Fatalf("%s: there are %v, %v sent and %v received:\n%s", sku, have, sent[sku], received[sku], script)
				}
			}
		}
	}
	if inParts == 0 {
		t.Error("no order was cancelled in parts")
	}
	if waited == 0 {
		t.Error("no order that waited was placed")
	}
	if wholeBack == 0 {
		t.Error("no line came back whole")
	}
}

// cents reads an amount as it is written.
func cents(t *testing.T, amount string) money {
	t.Helper()
	n, err := strconv.ParseInt(strings.Replace(amount, ".", "", 1), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return money(n)
}

// thousandths reads a quantity as it is written.
func thousandths(t *testing.T, qty string) measure {
	t.Helper()
	f, err := strconv.ParseFloat(qty, 64)
	if err != nil {
		t.Fatal(err)
	}
	return measure(math.Round(f * 1000))
}

// qty is whole, up to that, or has decimals.
func qty(most int) string {
	n := 1 + rand.Intn(most)
	if rand.Intn(2) == 0 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d.%s", n-1, []string{"5", "125", "250", "333", "9"}[rand.Intn(5)])
}

// kg is how some products are given.
func kg() string { return []string{"", " kg"}[rand.Intn(2)] }

func customerName() string { return []string{"Ana", "Bo"}[rand.Intn(2)] }

func sku() string { return string(rune('A' + rand.Intn(4))) }

func place() string { return []string{mainWarehouse, "SOUTH", "NORTH"}[rand.Intn(3)] }
