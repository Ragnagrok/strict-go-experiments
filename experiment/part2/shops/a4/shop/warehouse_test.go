package shop

import "testing"

// The start of the scripts of warehouses: 6 apples and 1 pen at MAIN, 4 apples and 5 pens at SOUTH, and the draft 1, of Ana Paz.
const stored = `warehouse SOUTH
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 6
receive APPLE 4 SOUTH
receive PEN 1 MAIN
receive PEN 5 SOUTH
order "Ana Paz"
`

func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"stock is of each one that has any, in the order they were made", "product A a 1.00\nproduct B b 1.00\nreceive A 2\nstock\nwarehouse Z\nwarehouse C\nstock\nreceive A 1 C\nreceive A 3 Z\nstock\n",
			"A 2\nB 0\nA 2\n  MAIN 2\nB 0\nA 6\n  MAIN 2\n  Z 3\n  C 1\nB 0\n"},
		{"a line is reserved whole in the first that has it all", stored + "add 1 PEN 4\nadd 1 APPLE 4\nplace 1\nstock\n",
			"order 1\nAPPLE 10 (4 reserved)\n  MAIN 6 (4 reserved)\n  SOUTH 4\nPEN 6 (4 reserved)\n  MAIN 1\n  SOUTH 5 (4 reserved)\n"},
		{"or in several, by what each has free", stored + "add 1 APPLE 2\nplace 1\norder Bo\nadd 2 APPLE 7\nplace 2\nstock\nship 2\norder Cy\nadd 3 APPLE 2\nplace 3\n",
			"order 1\norder 2\nAPPLE 10 (9 reserved)\n  MAIN 6 (6 reserved)\n  SOUTH 4 (3 reserved)\nPEN 6\n  MAIN 1\n  SOUTH 5\n" +
				"parcel 1 from MAIN: 4 APPLE\nparcel 2 from SOUTH: 3 APPLE\norder 3\norder 3 waits for APPLE\n"},
		{"ship in parts", stored + "add 1 PEN 1\nadd 1 APPLE 8\nplace 1\nship 1 SOUTH\nshow 1\nstock\norders sending\nship 1 SOUTH\nship 1\nshow 1\norders sending\norders shipped\n",
			`order 1
parcel 1 from SOUTH: 2 APPLE
order 1 Ana Paz: sending
  1 x PEN Blue pen 2.00 = 2.00
  8 x APPLE Red apple 1.50 = 12.00
total 14.00
parcel 1 from SOUTH: 2 APPLE
APPLE 8 (6 reserved)
  MAIN 6 (6 reserved)
  SOUTH 2
PEN 6 (1 reserved)
  MAIN 1 (1 reserved)
  SOUTH 5
1 Ana Paz sending 14.00
error: order 1 has nothing in SOUTH
parcel 2 from MAIN: 1 PEN, 6 APPLE
order 1 Ana Paz: shipped
  1 x PEN Blue pen 2.00 = 2.00
  8 x APPLE Red apple 1.50 = 12.00
total 14.00
parcel 1 from SOUTH: 2 APPLE
parcel 2 from MAIN: 1 PEN, 6 APPLE
1 Ana Paz shipped 14.00
`},
		{"cancel one that is sending: the prices stay, and the code and the taxes are counted again",
			stored + `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 8 1.00
code C 3.00
use 1 C
add 1 PEN 1
add 1 APPLE 8
place 1
ship 1 SOUTH
product APPLE Apple 9.00
code C 1.00
cancel 1
show 1
stock
cancel 1
ship 1
`,
			`order 1
parcel 1 from SOUTH: 2 APPLE
order 1 Ana Paz: shipped
  2 x APPLE Red apple 1.00 = 2.00
code C -2.00
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from SOUTH: 2 APPLE
APPLE 8
  MAIN 6
  SOUTH 2
PEN 6
  MAIN 1
  SOUTH 5
error: order 1 is shipped
error: order 1 is shipped
`},
		{"cancel a placed one that is in several", stored + "add 1 APPLE 9\nplace 1\ncancel 1\nstock\norders\n",
			"order 1\nAPPLE 10\n  MAIN 6\n  SOUTH 4\nPEN 6\n  MAIN 1\n  SOUTH 5\n1 Ana Paz cancelled 13.50\n"},
		{"move what is not reserved", stored + "add 1 APPLE 5\nplace 1\nmove APPLE 2 MAIN SOUTH\nmove APPLE 1 MAIN MAIN\nmove APPLE 1 MAIN SOUTH\nmove PEN 5 SOUTH MAIN\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nAPPLE 10 (5 reserved)\n  MAIN 5 (5 reserved)\n  SOUTH 5\nPEN 6\n  MAIN 6\n"},
		{"errors", stored + `warehouse MAIN
warehouse SOUTH
receive NO 1 EAST
receive PEN 1 EAST
move NO 1 EAST WEST
move PEN 9 EAST WEST
move PEN 9 MAIN WEST
ship 2 EAST
ship 1 EAST
ship 1 SOUTH
add 1 PEN 1
place 1
ship 1 SOUTH
ship 1 MAIN
ship 1 MAIN
`,
			`order 1
error: warehouse MAIN exists
error: warehouse SOUTH exists
error: no product NO
error: no warehouse EAST
error: no product NO
error: no warehouse EAST
error: no warehouse WEST
error: no order 2
error: no warehouse EAST
error: order 1 is draft
error: order 1 has nothing in SOUTH
parcel 1 from MAIN: 1 PEN
error: order 1 is shipped
`},
		{"errors of one that is sending", stored + "add 1 APPLE 9\nplace 1\nship 1 MAIN\nadd 1 PEN 1\nremove 1 APPLE\nplace 1\nuse 1 none\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nerror: order 1 is sending\nerror: order 1 is sending\nerror: order 1 is sending\nerror: order 1 is sending\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
