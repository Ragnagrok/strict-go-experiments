package shop

import "testing"

// The start of the scripts of orders that wait: there are 5 A and 5 B, and the order 1, of Ana, has 4 A.
const taken = `product A a 1.00
product B b 2.00
receive A 5
receive B 5
order Ana
add 1 A 4
place 1
`

func TestOrdersThatWait(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"wait, reserving nothing, until there is enough of every line",
			taken + "order Bo\nadd 2 B 6\nadd 2 A 2\nplace 2\nstock\norders waiting\nreceive B 1\nreceive A 1\nstock\norders placed\norders waiting\nship 2\n",
			`order 1
order 2
order 2 waits for B
A 5 (4 reserved)
B 5
2 Bo waiting 14.00
order 2 placed
A 6 (6 reserved)
B 6 (6 reserved)
1 Ana placed 4.00
2 Bo placed 14.00
parcel 1 from MAIN: 6 B, 2 A
`},
		{"in the order in which they began to wait, and one that cannot be placed lets the next",
			taken + "order Bo\norder Cy\norder Di\nadd 4 A 4\nadd 3 A 2\nadd 2 A 2\nplace 4\nplace 3\nplace 2\nreceive A 1\nreceive A 1\nreceive A 5\n",
			"order 1\norder 2\norder 3\norder 4\norder 4 waits for A\norder 3 waits for A\norder 2 waits for A\norder 3 placed\norder 4 placed\norder 2 placed\n"},
		{"a new order does not wait for those that do", taken + "order Bo\nadd 2 A 2\nplace 2\norder Cy\nadd 3 A 1\nplace 3\norders\n",
			"order 1\norder 2\norder 2 waits for A\norder 3\n1 Ana placed 4.00\n2 Bo waiting 2.00\n3 Cy placed 1.00\n"},
		{"after a cancel of one that is placed", taken + "order Bo\nadd 2 A 2\nplace 2\ncancel 1\nstock\n",
			"order 1\norder 2\norder 2 waits for A\norder 2 placed\nA 5 (2 reserved)\nB 5\n"},
		{"after a cancel of one that is sending", "warehouse W\nreceive A 1\n" + taken + "receive A 2 W\norder Ana\nadd 2 A 3\nplace 2\nship 2 W\norder Bo\nadd 3 A 1\nplace 3\ncancel 2\nstock\n",
			"error: no product A\norder 1\norder 2\nparcel 1 from W: 2 A\norder 3\norder 3 waits for A\norder 3 placed\nA 5 (5 reserved)\n  MAIN 5 (5 reserved)\nB 5\n  MAIN 5\n"},
		{"after a return", taken + "order Bo\nadd 2 A 2\nplace 2\nship 1\nreturn 1 A 1\nshow 2\n",
			"order 1\norder 2\norder 2 waits for A\nparcel 1 from MAIN: 4 A\nrefund 1.00\norder 2 placed\norder 2 Bo: placed\n  2 x A a 1.00 = 2.00\ntotal 2.00\n"},
		{"cancel one that waits", taken + "order Bo\nadd 2 A 2\nplace 2\nbalance Bo\ncancel 2\nbalance Bo\nreceive A 9\nstock\norders cancelled\ncancel 2\n",
			"order 1\norder 2\norder 2 waits for A\nBo owes 2.00\nBo owes nothing\nA 14 (4 reserved)\nB 5\n2 Bo cancelled 2.00\nerror: order 2 is cancelled\n"},
		{"it has what there was when it began to wait", taken + "code C 50%\norder Bo\nadd 2 A 2\nuse 2 C\nplace 2\nproduct A new 9.00 10%\nbulk A 1 3.00\ncode C 1%\nshow 2\nreceive A 1\nshow 2\n",
			"order 1\norder 2\norder 2 waits for A\norder 2 Bo: waiting\n  2 x A a 1.00 = 2.00\ncode C -1.00\nnet 1.00\ntotal 1.00\n" +
				"order 2 placed\norder 2 Bo: placed\n  2 x A a 1.00 = 2.00\ncode C -1.00\nnet 1.00\ntotal 1.00\n"},
		{"the limit is looked at when it begins to wait, and not after", taken + "limit Ana 5.00\norder Ana\nadd 2 A 2\nplace 2\nstock\nlimit Ana 6.00\nplace 2\nlimit Ana 0.00\nreceive A 1\nbalance Ana\n",
			"order 1\norder 2\nerror: Ana would owe 6.00, over 5.00\nA 5 (4 reserved)\nB 5\norder 2 waits for A\norder 2 placed\nAna owes 6.00\n"},
		{"errors of one that waits", taken + "order Bo\nadd 2 A 2\nplace 2\nadd 2 A 1\nremove 2 A\nuse 2 none\nplace 2\nship 2\nship 2 MAIN\nreturn 2 A 1\n",
			"order 1\norder 2\norder 2 waits for A\n" +
				"error: order 2 is waiting\nerror: order 2 is waiting\nerror: order 2 is waiting\nerror: order 2 is waiting\nerror: order 2 is waiting\nerror: order 2 is waiting\nerror: order 2 is waiting\n"},
		{"by the kilo, in several warehouses", "warehouse W\nproduct K k 1.00 kg\nreceive K 1.5\norder Bo\nadd 1 K 2.25\nplace 1\nreceive K 0.7 W\nreceive K 0.05 W\nship 1\n",
			"order 1\norder 1 waits for K\norder 1 placed\nparcel 1 from MAIN: 1.5 kg K\nparcel 2 from W: 0.75 kg K\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
