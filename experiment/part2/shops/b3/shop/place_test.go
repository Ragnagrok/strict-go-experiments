package shop

import "testing"

// Three orders, of 5, 2 and 1 of A, that wait in the order 2, 1, 3.
const queue = `product A a 1.00
product B b 1.00
order Ana
order Bo
order Cy
add 1 A 5
add 2 A 2
add 3 A 1
place 2
place 1
place 3
`

const queueAnswer = "order 1\norder 2\norder 3\norder 2 waits for A\norder 1 waits for A\norder 3 waits for A\n"

func TestWaiting(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the first to wait goes first", queue + "receive A 2\nreceive A 1\norders waiting\nreceive A 5\nstock\n",
			queueAnswer + "order 2 placed\norder 3 placed\n1 Ana waiting 5.00\norder 1 placed\nA 8 (8 reserved)\nB 0\n"},
		{"one that cannot be placed lets the next", queue + "receive A 1\norders\n",
			queueAnswer + "order 3 placed\n1 Ana waiting 5.00\n2 Bo waiting 2.00\n3 Cy placed 1.00\n"},
		{"several at once", queue + "receive A 7\n", queueAnswer + "order 2 placed\norder 1 placed\n"},
		{"it waits for the first that lacks, and for every line", "product A a 1.00\nproduct B b 1.00\nreceive A 1\norder Bo\nadd 1 A 1\nadd 1 B 2\nplace 1\n" +
			"receive B 1\nstock\nreceive B 1\nship 1\n",
			"order 1\norder 1 waits for B\nA 1\nB 1\norder 1 placed\nparcel 1 from MAIN: 1 A, 2 B\n"},
		{"it is reserved as place does", "warehouse W\n" + queue + "remove 1 A\ncancel 2\ncancel 3\nreceive A 3\nreceive A 5 W\nstock\n",
			queueAnswer + "error: order 1 is waiting\norder 1 placed\nA 8 (5 reserved)\n  MAIN 3\n  W 5 (5 reserved)\nB 0\n"},
		{"after a cancel", queue + "receive A 2\nadd 2 A 1\ncancel 2\norders\n",
			queueAnswer + "order 2 placed\nerror: order 2 is placed\norder 3 placed\n1 Ana waiting 5.00\n2 Bo cancelled 2.00\n3 Cy placed 1.00\n"},
		{"after the cancel of one that is sending", "warehouse W\nproduct A a 1.00\nreceive A 1\nreceive A 1 W\norder Bo\nadd 1 A 2\nplace 1\nship 1 W\norder Cy\nadd 2 A 1\nplace 2\ncancel 1\nship 2\n",
			"order 1\nparcel 1 from W: 1 A\norder 2\norder 2 waits for A\norder 2 placed\nparcel 1 from MAIN: 1 A\n"},
		{"after a return", queue + "receive A 2\nship 2\nreturn 2 A 1\n",
			queueAnswer + "order 2 placed\nparcel 1 from MAIN: 2 A\nrefund 1.00\norder 3 placed\n"},
		{"cancelled, it does not wait", queue + "cancel 1\ncancel 1\nbalance Ana\nreceive A 9\nshow 1\n",
			queueAnswer + "error: order 1 is cancelled\nAna owes nothing\norder 2 placed\norder 3 placed\norder 1 Ana: cancelled\n  5 x A a 1.00 = 5.00\ntotal 5.00\n"},
		{"at the prices of when it began to wait, and it is owed", queue + "product A x 9.00\nbalance Ana\nlimit Ana 1.00\nreceive A 9\nshow 1\nbalance Ana\n",
			queueAnswer + "Ana owes 5.00\norder 2 placed\norder 1 placed\norder 3 placed\norder 1 Ana: placed\n  5 x A a 1.00 = 5.00\ntotal 5.00\nAna owes 5.00\n"},
		{"the limit counts what waits", queue + "limit Ana 5.99\norder Ana\nadd 4 B 1\nplace 4\nlimit Ana 6.00\nplace 4\nreceive B 1\n",
			queueAnswer + "order 4\nerror: Ana would owe 6.00, over 5.99\norder 4 waits for B\norder 4 placed\n"},
		{"errors", queue + "code C 5%\nplace 1\nadd 1 A 1\nuse 1 C\nuse 1 none\nship 1\nship 1 W\nship 1 MAIN\nreturn 1 A 1\nshow 1\n",
			queueAnswer + "error: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\nerror: order 1 is waiting\n" +
				"error: no warehouse W\nerror: order 1 is waiting\nerror: order 1 is waiting\norder 1 Ana: waiting\n  5 x A a 1.00 = 5.00\ntotal 5.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
