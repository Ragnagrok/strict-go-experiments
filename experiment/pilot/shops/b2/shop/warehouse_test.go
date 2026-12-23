package shop

import "testing"

// stocked has 6 APPLE in MAIN and 4 in SOUTH, and 1 PEN in MAIN.
const stocked = `product APPLE "Red apple" 1.00 10%
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 6
receive APPLE 4 SOUTH
receive PEN 1 MAIN
order Bo
`

func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"stock with one warehouse", "product A a 1.00\nreceive A 2\nstock\nwarehouse S\nstock\n", "A 2\nA 2\n  MAIN 2\n"},
		{"stock goes by the order the warehouses were made", "product A a 1.00\nproduct B b 1.00\nwarehouse Z\nwarehouse C\nreceive A 1 C\nreceive A 2 Z\nstock\n",
			"A 3\n  Z 2\n  C 1\nB 0\n"},
		{"the errors of warehouse, receive and move", stocked + "warehouse MAIN\nwarehouse SOUTH\nreceive X 1 N\nreceive PEN 1 N\nmove X 1 N M\nmove PEN 1 N M\nmove PEN 1 MAIN M\nmove PEN 1 SOUTH MAIN\nmove PEN 2 MAIN MAIN\n",
			"order 1\nerror: warehouse MAIN exists\nerror: warehouse SOUTH exists\nerror: no product X\nerror: no warehouse N\nerror: no product X\nerror: no warehouse N\nerror: no warehouse M\nerror: not enough PEN in SOUTH\nerror: not enough PEN in MAIN\n"},
		{"what is reserved does not move", stocked + "add 1 APPLE 5\nplace 1\nmove APPLE 2 MAIN SOUTH\nmove APPLE 1 MAIN MAIN\nmove APPLE 1 MAIN SOUTH\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nAPPLE 10 (5 reserved)\n  MAIN 5 (5 reserved)\n  SOUTH 5\nPEN 1\n  MAIN 1\n"},
		{"a line goes whole to the first that has it", stocked + "receive APPLE 4 SOUTH\nadd 1 APPLE 7\nplace 1\nstock\n",
			"order 1\nAPPLE 14 (7 reserved)\n  MAIN 6\n  SOUTH 8 (7 reserved)\nPEN 1\n  MAIN 1\n"},
		{"in parts", stocked + "add 1 APPLE 8\nadd 1 PEN 1\nplace 1\nstock\nship 1 SOUTH\nship 1 SOUTH\norders sending\nstock\nadd 1 PEN 1\nplace 1\nship 1\nship 1 MAIN\nshow 1\nstock\n", `order 1
APPLE 10 (8 reserved)
  MAIN 6 (6 reserved)
  SOUTH 4 (2 reserved)
PEN 1 (1 reserved)
  MAIN 1 (1 reserved)
parcel 1 from SOUTH: 2 APPLE
error: order 1 has nothing in SOUTH
1 Bo sending 10.80
APPLE 8 (6 reserved)
  MAIN 6 (6 reserved)
  SOUTH 2
PEN 1 (1 reserved)
  MAIN 1 (1 reserved)
error: order 1 is sending
error: order 1 is sending
parcel 2 from MAIN: 6 APPLE, 1 PEN
error: order 1 is shipped
order 1 Bo: shipped
  8 x APPLE Red apple 1.00 = 8.00
  1 x PEN Blue pen 2.00 = 2.00
net 10.00
tax 10% 0.80
total 10.80
parcel 1 from SOUTH: 2 APPLE
parcel 2 from MAIN: 6 APPLE, 1 PEN
APPLE 2
  SOUTH 2
PEN 0
`},
		{"all at once", stocked + "add 1 PEN 1\nadd 1 APPLE 10\nplace 1\nship 1\n", "order 1\nparcel 1 from MAIN: 1 PEN, 6 APPLE\nparcel 2 from SOUTH: 4 APPLE\n"},
		{"not enough in all", stocked + "add 1 PEN 1\nadd 1 APPLE 11\nplace 1\nstock\n", "order 1\norder 1 waits for APPLE\nAPPLE 10\n  MAIN 6\n  SOUTH 4\nPEN 1\n  MAIN 1\n"},
		{"the errors of ship", stocked + "ship 2 N\nship 1 N\nship 1 SOUTH\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\ncancel 1\nship 1 MAIN\n",
			"order 1\nerror: no order 2\nerror: no warehouse N\nerror: order 1 is draft\nerror: order 1 has nothing in SOUTH\nerror: order 1 is cancelled\n"},
		// The bulk price stays though there are fewer, and what counts is the code and the tax of when it was placed.
		{"cancelling what is sending", stocked + "bulk APPLE 8 0.50\ncode C 1.50\nadd 1 PEN 1\nadd 1 APPLE 8\nuse 1 C\nplace 1\nshow 1\nship 1 SOUTH\ncode C 50% PEN\nproduct APPLE New 9.00 50%\ncancel 1\nshow 1\nstock\norders shipped\ncancel 1\n", `order 1
order 1 Bo: placed
  1 x PEN Blue pen 2.00 = 2.00
  8 x APPLE Red apple 0.50 = 4.00
code C -1.50
net 4.50
tax 10% 0.40
total 4.90
parcel 1 from SOUTH: 2 APPLE
order 1 Bo: shipped
  2 x APPLE Red apple 0.50 = 1.00
code C -1.00
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from SOUTH: 2 APPLE
APPLE 8
  MAIN 6
  SOUTH 2
PEN 1
  MAIN 1
1 Bo shipped 0.00
error: order 1 is shipped
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
