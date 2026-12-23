package shop

import "testing"

// queue has three orders that wait, of 5 A, of 2 A and 1 B, and of 1 A; the second began to wait first.
const queue = `product A a 1.00
product B b 2.00
order Bo
order Al
order Bo
add 1 A 5
add 2 A 2
add 2 B 1
add 3 A 1
place 2
place 1
place 3
`

const queued = "order 1\norder 2\norder 3\norder 2 waits for A\norder 1 waits for A\norder 3 waits for A\n"

func TestWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing is reserved, and it is owed", queue + "receive B 1\nstock\norders waiting\norders placed\ncustomers\nshow 1\n",
			queued + "A 0\nB 1\n1 Bo waiting 5.00\n2 Al waiting 4.00\n3 Bo waiting 1.00\nAl owes 4.00\nBo owes 6.00\norder 1 Bo: waiting\n  5 x A a 1.00 = 5.00\ntotal 5.00\n"},
		{"from the one that began first, and the next when there is not enough", queue + "receive A 3\nreceive B 1\nreceive A 5\nstock\n",
			queued + "order 3 placed\norder 2 placed\norder 1 placed\nA 8 (8 reserved)\nB 1 (1 reserved)\n"},
		{"several at once", queue + "receive B 1\nreceive A 8\n", queued + "order 2 placed\norder 1 placed\norder 3 placed\n"},
		{"the first line of which there is not enough", "product A a 1.00\nproduct B b 1.00\nproduct C c 1.00\nreceive A 1\norder Bo\nadd 1 A 1\nadd 1 C 1\nadd 1 B 1\nplace 1\nstock\n",
			"order 1\norder 1 waits for C\nA 1\nB 0\nC 0\n"},
		{"its states", queue + "add 1 A 1\nremove 1 A\nuse 1 none\nplace 1\nship 1\nship 1 MAIN\nreturn 1 A 1\ncancel 1\ncancel 1\norders cancelled\nbalance Bo\nreceive A 9\n",
			queued + "error: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\n" +
				"error: order 1 is cancelled\n1 Bo cancelled 5.00\nBo owes 1.00\norder 3 placed\n"},
		{"after a cancel", "product A a 1.00\nreceive A 2\norder Bo\norder Al\nadd 1 A 2\nadd 2 A 1\nplace 1\nplace 2\ncancel 1\nstock\n",
			"order 1\norder 2\norder 2 waits for A\norder 2 placed\nA 2 (1 reserved)\n"},
		{"after a return", "product A a 1.00\nreceive A 2\norder Bo\norder Al\nadd 1 A 2\nadd 2 A 1\nplace 1\nship 1\nplace 2\nreturn 1 A 1\nship 2\n",
			"order 1\norder 2\nparcel 1 from MAIN: 2 A\norder 2 waits for A\nrefund 1.00\norder 2 placed\nparcel 1 from MAIN: 1 A\n"},
		{"after the cancel of one that is sending", "product A a 1.00\nwarehouse S\nreceive A 1\nreceive A 1 S\norder Bo\norder Al\nadd 1 A 2\nadd 2 A 1\nplace 1\nship 1 S\nplace 2\ncancel 1\n",
			"order 1\norder 2\nparcel 1 from S: 1 A\norder 2 waits for A\norder 2 placed\n"},
		{"it has what there was when it began to wait", "product A a 1.00\ncode C 10%\norder Bo\nadd 1 A 1\nuse 1 C\nplace 1\nproduct A new 9.00 5%\ncode C 20%\nbulk A 1 5.00\nreceive A 1\nshow 1\n",
			"order 1\norder 1 waits for A\norder 1 placed\norder 1 Bo: placed\n  1 x A a 1.00 = 1.00\ncode C -0.10\nnet 0.90\ntotal 0.90\n"},
		{"the limit is only of the moment of place", "product A a 1.00\norder Bo\norder Bo\nadd 1 A 3\nadd 2 A 1\nlimit Bo 2.99\nplace 1\norders\nlimit Bo 3.00\nplace 1\nplace 2\nlimit Bo 0.00\nreceive A 3\n",
			"order 1\norder 2\nerror: Bo would owe 3.00, over 2.99\n1 Bo draft 3.00\n2 Bo draft 1.00\norder 1 waits for A\nerror: Bo would owe 4.00, over 3.00\norder 1 placed\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
