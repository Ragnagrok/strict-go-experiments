package shop

import (
	"strings"
	"testing"
)

func TestReturns(t *testing.T) {
	// an order of 3 apples, that cost 1.00 with their tax and discount, and 2 pens, of which only the apples have left
	const sent = "product A a 0.37 10%\nproduct P p 2.00\nwarehouse SOUTH\nreceive A 3\nreceive P 2 SOUTH\ncode C 0.20 A\n" +
		"order Bo\nadd 1 A 3\nadd 1 P 2\nuse 1 C\nplace 1\nship 1 MAIN\n"
	const sentSays = "order 1\nparcel 1 from MAIN: 3 A\n"
	const lines = "  3 x A a 0.37 = 1.11\n  2 x P p 2.00 = 4.00\ncode C -0.20\nnet 4.91\ntax 10% 0.09\ntotal 5.00\nparcel 1 from MAIN: 3 A\n"
	for _, c := range []struct{ name, input, want string }{
		{"each gives back what all that has come back is, less what was given back",
			sent + "return 1 A 1\nreturn 1 A 1 SOUTH\nreturn 1 A 1\nreturn 1 A 1\nshow 1\nstock\nbalance Bo\n",
			sentSays + "refund 0.33\nrefund 0.34\nrefund 0.33\nerror: not enough A was sent\n" +
				"order 1 Bo: sending\n" + lines + "returned 3 A 1.00\n" +
				"A 3\n  MAIN 2\n  SOUTH 1\nP 2 (2 reserved)\n  SOUTH 2 (2 reserved)\nBo owes 4.00\n"},
		{"returns are shown in the order of the lines, and what is back can be sold again",
			sent + "ship 1\nreturn 1 P 1\nreturn 1 A 2\nreturn 1 P 1\nshow 1\norders\norder Cy\nadd 2 A 2\nplace 2\nship 2\nbalance Bo\n",
			sentSays + "parcel 2 from SOUTH: 2 P\nrefund 2.00\nrefund 0.67\nrefund 2.00\norder 1 Bo: shipped\n" + lines +
				"parcel 2 from SOUTH: 2 P\nreturned 2 A 0.67\nreturned 2 P 4.00\n1 Bo shipped 5.00\norder 2\nparcel 1 from MAIN: 2 A\nBo owes 0.33\n"},
		{"what was paid does not change with the product, nor with the code",
			sent + "product A z 9.00 50%\ncode C 100%\nreturn 1 A 3\n", sentSays + "refund 1.00\n"},
		{"an order with returns is not cancelled, and one that was cancelled has them for what left",
			sent + "return 1 A 1\ncancel 1\nship 1\ncancel 1\norder Cy\nadd 2 A 1\nadd 2 P 1\nreceive P 1 SOUTH\nplace 2\nship 2 SOUTH\ncancel 2\nreturn 2 A 1\nreturn 2 P 1\ncancel 2\n",
			sentSays + "refund 0.33\nerror: order 1 has returns\nparcel 2 from SOUTH: 2 P\nerror: order 1 is shipped\norder 2\n" +
				"parcel 1 from SOUTH: 1 P\nerror: order 2 has no A\nrefund 2.00\nerror: order 2 is shipped\n"},
		{"errors in their order",
			sent + "return 7 X 9 NORTH\nreturn 1 X 9 NORTH\nreturn 1 X 9\nreturn 1 P 1\nreturn 1 A 4\norder Bo\nreturn 2 X 1\nreturn 2 X 1 NORTH\n",
			sentSays + "error: no order 7\nerror: no warehouse NORTH\nerror: order 1 has no X\nerror: not enough P was sent\n" +
				"error: not enough A was sent\norder 2\nerror: order 2 is draft\nerror: no warehouse NORTH\n"},
		{"what costs nothing gives back nothing",
			"product A a 1.00\nreceive A 1\ncode C 100%\norder Bo\nadd 1 A 1\nuse 1 C\nplace 1\nship 1\nreturn 1 A 1\nshow 1\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 1 A\nrefund 0.00\norder 1 Bo: shipped\n  1 x A a 1.00 = 1.00\ncode C -1.00\nnet 0.00\ntotal 0.00\n" +
				"parcel 1 from MAIN: 1 A\nreturned 1 A 0.00\nBo owes nothing\n"},
		{"large amounts",
			"product A a 9999999.99 100%\nreceive A 999999\norder Bo\nadd 1 A 999999\nplace 1\nship 1\nreturn 1 A 999998\nbalance Bo\nreturn 1 A 1\n",
			"order 1\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nBo owes 19999999.98\nrefund 19999999.98\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestAccounts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"what they owe is of the orders that are placed, sending or shipped",
			stocked + "warehouse SOUTH\nreceive PEN 1 SOUTH\norder \"Ana Paz\"\nadd 1 PEN 6\nbalance \"Ana Paz\"\nplace 1\nbalance \"Ana Paz\"\nship 1 SOUTH\nbalance \"Ana Paz\"\n" +
				"cancel 1\nbalance \"Ana Paz\"\norder \"Ana Paz\"\nadd 2 APPLE 1\nplace 2\nbalance \"Ana Paz\"\ncancel 2\nbalance \"Ana Paz\"\n" +
				"pay \"Ana Paz\" 2.00\nbalance \"Ana Paz\"\npay \"Ana Paz\" 0.05\nbalance \"Ana Paz\"\n",
			"order 1\nAna Paz owes nothing\nAna Paz owes 12.00\nparcel 1 from SOUTH: 1 PEN\nAna Paz owes 12.00\n" +
				"Ana Paz owes 2.00\norder 2\nAna Paz owes 3.50\nAna Paz owes 2.00\nAna Paz owes nothing\nAna Paz is owed 0.05\n"},
		{"customers are in the order of the codes, and one name is one customer",
			"customers\norder bo\norder \"Bo\"\norder Bo\norder Ána\norder \"Bo B\"\npay Bo 1.00\ncustomers\n",
			"order 1\norder 2\norder 3\norder 4\norder 5\nBo is owed 1.00\nBo B owes nothing\nbo owes nothing\nÁna owes nothing\n"},
		{"a limit is for all that they owe, and may be reached",
			stocked + "order Bo\nadd 1 PEN 1\nplace 1\norder Bo\nadd 2 PEN 2\nlimit Bo 5.99\nplace 2\nlimit Bo 6.00\nplace 2\n" +
				"order Bo\nadd 3 APPLE 1\nplace 3\nlimit Bo 0.00\nplace 3\npay Bo 7.50\nplace 3\norder Bo\nadd 4 APPLE 1\nplace 4\nlimit Bo none\nplace 4\nbalance Bo\n",
			"order 1\norder 2\nerror: Bo would owe 6.00, over 5.99\norder 3\nerror: Bo would owe 7.50, over 6.00\nerror: Bo would owe 7.50, over 0.00\n" +
				"order 4\nerror: Bo would owe 1.50, over 0.00\nBo owes 1.50\n"},
		{"errors in their order",
			stocked + "balance Bo\npay Bo 1.00\nlimit Bo 1.00\nlimit Bo none\norder Bo\nlimit Bo 0.00\nplace 1\nadd 1 PEN 6\nplace 1\nshow 1\nreceive PEN 1\nplace 1\nstock\n",
			"error: no customer Bo\nerror: no customer Bo\nerror: no customer Bo\nerror: no customer Bo\norder 1\nerror: order 1 is empty\n" +
				"error: Bo would owe 12.00, over 0.00\norder 1 Bo: draft\n  6 x PEN Blue pen 2.00 = 12.00\ntotal 12.00\nerror: Bo would owe 12.00, over 0.00\nAPPLE 10\nPEN 6\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestAccountLines(t *testing.T) {
	for _, l := range []string{
		"return 1 A", "return 1 A 0", "return 1 a 1", "return 1 A 1 b", "return 1 A 1 B C", "return A 1",
		"pay Bo", "pay Bo 0.00", "pay Bo 1", "pay Bo 1.00 2.00", "pay Bo -1.00", "pay \"\" 1.00", "balance", "balance Bo Paz", "customers Bo",
		"limit Bo", "limit Bo 1", "limit Bo \"none\"", "limit Bo None", "limit Bo 01.00", "limit Bo none 1.00",
	} {
		if got := answers(t, "order Bo\n"+l+"\n"); got != "order 1\nerror: bad command\n" {
			t.Errorf("%q answers %q", l, strings.TrimPrefix(got, "order 1\n"))
		}
	}
}
