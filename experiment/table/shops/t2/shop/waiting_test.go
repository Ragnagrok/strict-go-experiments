package shop

import (
	"strings"
	"testing"
)

func TestWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"it waits for the first line of which there is not enough, and nothing is reserved",
			stocked + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 6\nadd 1 APPLE 10\nplace 1\nstock\norders waiting\norders placed\nreceive PEN 1\nreceive APPLE 1\nstock\n",
			"order 1\norder 1 waits for APPLE\nAPPLE 10\nPEN 5\n1 Bo waiting 28.50\norder 1 placed\nAPPLE 11 (11 reserved)\nPEN 6 (6 reserved)\n"},
		{"they are looked at from the one that began to wait first, and one that goes on waiting does not stop the next",
			stocked + "order A\nadd 1 PEN 7\norder B\nadd 2 PEN 9\norder C\nadd 3 PEN 6\nplace 3\nplace 2\nplace 1\nreceive PEN 3\nreceive PEN 5\nreceive PEN 9\nstock\n",
			"order 1\norder 2\norder 3\norder 3 waits for PEN\norder 2 waits for PEN\norder 1 waits for PEN\norder 3 placed\norder 1 placed\norder 2 placed\n" +
				"APPLE 10\nPEN 22 (22 reserved)\n"},
		{"one that is placed later may be before, and what waits is not in its way",
			stocked + "order A\nadd 1 PEN 6\nplace 1\norder B\nadd 2 PEN 5\nplace 2\nreceive PEN 1\nship 2\nreceive PEN 5\n",
			"order 1\norder 1 waits for PEN\norder 2\nparcel 1 from MAIN: 5 PEN\norder 1 placed\n"},
		{"a cancel and a return can place them, after what they write, and a move or an error cannot",
			stocked + "warehouse SOUTH\norder A\nadd 1 PEN 5\nplace 1\norder B\nadd 2 PEN 3\nplace 2\ncancel 1\nship 2\norder C\nadd 3 PEN 4\nplace 3\n" +
				"move PEN 1 MAIN SOUTH\nreturn 2 PEN 4\nreturn 2 PEN 1\nreturn 2 PEN 1 SOUTH\nship 3\n",
			"order 1\norder 2\norder 2 waits for PEN\norder 2 placed\nparcel 1 from MAIN: 3 PEN\norder 3\norder 3 waits for PEN\n" +
				"error: not enough PEN was sent\nrefund 2.00\nrefund 2.00\norder 3 placed\nparcel 1 from MAIN: 2 PEN\nparcel 2 from SOUTH: 2 PEN\n"},
		{"cancel of a sending order",
			stocked + "warehouse SOUTH\nreceive PEN 2 SOUTH\norder A\nadd 1 PEN 7\nplace 1\nship 1 SOUTH\norder B\nadd 2 PEN 5\nplace 2\ncancel 1\norders\n",
			"order 1\nparcel 1 from SOUTH: 2 PEN\norder 2\norder 2 waits for PEN\norder 2 placed\n1 A shipped 4.00\n2 B placed 10.00\n"},
		{"what it has is of the moment it began to wait, and is owed",
			stocked + "bulk PEN 6 1.00\ncode C 50%\norder Bo\nadd 1 PEN 6\nuse 1 C\nplace 1\nbalance Bo\nproduct PEN Pen 9.00 10%\nbulk PEN 6 8.00\ncode C 1%\nshow 1\n" +
				"receive PEN 1\nshow 1\nbalance Bo\n",
			"order 1\norder 1 waits for PEN\nBo owes 3.00\norder 1 Bo: waiting\n  6 x PEN Blue pen 1.00 = 6.00\ncode C -3.00\nnet 3.00\ntotal 3.00\n" +
				"order 1 placed\norder 1 Bo: placed\n  6 x PEN Blue pen 1.00 = 6.00\ncode C -3.00\nnet 3.00\ntotal 3.00\nBo owes 3.00\n"},
		{"the limit is looked at when it begins to wait, and counts what waits",
			stocked + "order Bo\nadd 1 PEN 6\nlimit Bo 11.99\nplace 1\norders\nlimit Bo 12.00\nplace 1\norder Bo\nadd 2 PEN 1\nplace 2\nlimit Bo 0.00\nreceive PEN 1\n",
			"order 1\nerror: Bo would owe 12.00, over 11.99\n1 Bo draft 12.00\norder 1 waits for PEN\norder 2\nerror: Bo would owe 14.00, over 12.00\norder 1 placed\n"},
		{"a cancelled one no longer waits, keeps its terms, and is not owed",
			stocked + "order Bo\nadd 1 PEN 6\nplace 1\nproduct PEN Pen 9.00\ncancel 1\nreceive PEN 9\nbalance Bo\nshow 1\ncancel 1\nstock\n",
			"order 1\norder 1 waits for PEN\nBo owes nothing\norder 1 Bo: cancelled\n  6 x PEN Blue pen 2.00 = 12.00\ntotal 12.00\nerror: order 1 is cancelled\nAPPLE 10\nPEN 14\n"},
		{"what cannot be done to it",
			stocked + "order Bo\nadd 1 PEN 6\nplace 1\nplace 1\nship 1\nship 1 MAIN\nadd 1 PEN 1\nremove 1 PEN\nuse 1 none\nreturn 1 PEN 1\n",
			"order 1\norder 1 waits for PEN\n" + strings.Repeat("error: order 1 is waiting\n", 7)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
