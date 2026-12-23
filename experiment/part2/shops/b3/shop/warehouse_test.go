package shop

import "testing"

// Two warehouses more, NORTH the last, and an order that no warehouse has whole:
// APPLE leaves from MAIN and SOUTH, and PEN from SOUTH.
const spread = `warehouse SOUTH
warehouse NORTH
product APPLE "Red apple" 1.00 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 6
receive APPLE 4 SOUTH
receive PEN 3 SOUTH
order "Ana Paz"
add 1 APPLE 8
add 1 PEN 1
`

func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"stock of one warehouse", "product A a 1.00\nreceive A 2 MAIN\nstock\nwarehouse W\nstock\n", "A 2\nA 2\n  MAIN 2\n"},
		{"stock of several", spread + "product NONE n 1.00\nplace 1\nstock\n", `order 1
APPLE 10 (8 reserved)
  MAIN 6 (6 reserved)
  SOUTH 4 (2 reserved)
NONE 0
PEN 3 (1 reserved)
  SOUTH 3 (1 reserved)
`},
		{"in the order they were made", "warehouse Z\nwarehouse B\nproduct A a 1.00\nreceive A 1 B\nreceive A 1 Z\nstock\n",
			"A 2\n  Z 1\n  B 1\n"},
		{"a line goes whole if it can", spread + "receive APPLE 8 NORTH\nplace 1\nship 1\n",
			"order 1\nparcel 1 from SOUTH: 1 PEN\nparcel 2 from NORTH: 8 APPLE\n"},
		{"what is reserved is not free for another", spread + "place 1\norder Bo\nadd 2 APPLE 2\nplace 2\nadd 2 APPLE 1\nship 2\n",
			"order 1\norder 2\nerror: order 2 is placed\nparcel 1 from SOUTH: 2 APPLE\n"},
		{"not enough in all together", spread + "add 1 APPLE 3\nplace 1\nstock\n",
			"order 1\norder 1 waits for APPLE\nAPPLE 10\n  MAIN 6\n  SOUTH 4\nPEN 3\n  SOUTH 3\n"},
		{"in parts", spread + "place 1\nship 1 SOUTH\norders sending\nship 1 SOUTH\nstock\nship 1\nshow 1\n", `order 1
parcel 1 from SOUTH: 2 APPLE, 1 PEN
1 Ana Paz sending 11.22
error: order 1 has nothing in SOUTH
APPLE 8 (6 reserved)
  MAIN 6 (6 reserved)
  SOUTH 2
PEN 2
  SOUTH 2
parcel 2 from MAIN: 6 APPLE
order 1 Ana Paz: shipped
  8 x APPLE Red apple 1.00 = 8.00
  1 x PEN Blue pen 2.00 = 2.00
net 10.00
tax 10% 0.80
tax 21% 0.42
total 11.22
parcel 1 from SOUTH: 2 APPLE, 1 PEN
parcel 2 from MAIN: 6 APPLE
`},
		{"the last part ships it", spread + "place 1\nship 1 MAIN\nship 1 SOUTH\norders\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nparcel 2 from SOUTH: 2 APPLE, 1 PEN\n1 Ana Paz shipped 11.22\n"},
		{"move", spread + "move APPLE 5 MAIN NORTH\nmove APPLE 1 MAIN MAIN\nmove APPLE 2 MAIN NORTH\nmove PEN 3 SOUTH MAIN\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nAPPLE 10\n  MAIN 1\n  SOUTH 4\n  NORTH 5\nPEN 3\n  MAIN 3\n"},
		{"what is reserved does not move", spread + "place 1\nmove APPLE 3 SOUTH MAIN\nmove APPLE 2 SOUTH MAIN\nstock\n",
			"order 1\nerror: not enough APPLE in SOUTH\nAPPLE 10 (8 reserved)\n  MAIN 8 (6 reserved)\n  SOUTH 2 (2 reserved)\nPEN 3 (1 reserved)\n  SOUTH 3 (1 reserved)\n"},
		{"errors of warehouse", "warehouse MAIN\nwarehouse W\nwarehouse W\n", "error: warehouse MAIN exists\nerror: warehouse W exists\n"},
		{"errors of receive", "receive A 1 W\nproduct A a 1.00\nreceive A 1 W\n", "error: no product A\nerror: no warehouse W\n"},
		{"errors of move", "move A 1 V W\nproduct A a 1.00\nmove A 1 V W\nmove A 1 MAIN W\nmove A 1 MAIN MAIN\n",
			"error: no product A\nerror: no warehouse V\nerror: no warehouse W\nerror: not enough A in MAIN\n"},
		{"errors of ship", spread + "ship 7 W\nship 1 W\nship 1 MAIN\nplace 1\nship 1 NORTH\nship 1\nship 1 NORTH\n", `order 1
error: no order 7
error: no warehouse W
error: order 1 is draft
error: order 1 has nothing in NORTH
parcel 1 from MAIN: 6 APPLE
parcel 2 from SOUTH: 2 APPLE, 1 PEN
error: order 1 is shipped
`},
		{"errors of an order that is sending", spread + "place 1\nship 1 MAIN\nadd 1 PEN 1\nplace 1\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nerror: order 1 is sending\nerror: order 1 is sending\n"},
		{"cancel what is placed", spread + "place 1\ncancel 1\nstock\norders\n",
			"order 1\nAPPLE 10\n  MAIN 6\n  SOUTH 4\nPEN 3\n  SOUTH 3\n1 Ana Paz cancelled 11.22\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// What is left of the order keeps its bulk price and the code of when it was
// placed, whatever they are now.
func TestCancelWhatIsSending(t *testing.T) {
	const changes = "product APPLE x 9.00\nbulk APPLE 1 8.00\ncode C 1%\n"
	for _, c := range []struct{ name, input, want string }{
		{"a percent", "code C 50%\n", `  6 x APPLE Red apple 0.55 = 3.30
code C -1.65
net 1.65
tax 10% 0.17
total 1.82
parcel 1 from MAIN: 6 APPLE
`},
		{"an amount goes to the lines that are left", "remove 1 APPLE\nadd 1 APPLE 8\ncode C 3.00\n", `  6 x APPLE Red apple 0.55 = 3.30
code C -3.00
net 0.30
tax 10% 0.03
total 0.33
parcel 1 from MAIN: 6 APPLE
`},
		{"a code for what did not leave", "code C 50% PEN\n", `  6 x APPLE Red apple 0.55 = 3.30
code C -0.00
net 3.30
tax 10% 0.33
total 3.63
parcel 1 from MAIN: 6 APPLE
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			input := spread + "bulk APPLE 8 0.55\n" + c.input + "use 1 C\nplace 1\nship 1 MAIN\n" + changes + "cancel 1\n"
			if got := afterwards(t, input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
			const after = "order 1\nparcel 1 from MAIN: 6 APPLE\nerror: order 1 is shipped\nAPPLE 4\n  SOUTH 4\nPEN 3\n  SOUTH 3\n"
			if got := answers(t, input+"cancel 1\nstock\n"); got != after {
				t.Errorf("got:\n%s\nwant:\n%s", got, after)
			}
		})
	}
}
