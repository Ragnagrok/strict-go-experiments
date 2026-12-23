package shop

import "testing"

func TestWarehouses(t *testing.T) {
	// 6 apples in MAIN, 4 in SOUTH and 5 in EAST; a pen in MAIN and 3 in SOUTH
	const spread = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\nwarehouse SOUTH\nwarehouse EAST\n" +
		"receive APPLE 6\nreceive APPLE 4 SOUTH\nreceive APPLE 5 EAST\nreceive PEN 1 MAIN\nreceive PEN 3 SOUTH\n"
	for _, c := range []struct{ name, input, want string }{
		{"stock is of all, and then of each that has any, in the order they were made",
			"product APPLE a 1.00\nproduct PEN p 1.00\nreceive APPLE 6\nstock\nwarehouse SOUTH\nwarehouse EAST\nstock\n" +
				"receive APPLE 4 SOUTH\nreceive PEN 1 EAST\norder Bo\nadd 1 APPLE 3\nplace 1\nstock\n",
			"APPLE 6\nPEN 0\nAPPLE 6\n  MAIN 6\nPEN 0\norder 1\nAPPLE 10 (3 reserved)\n  MAIN 6 (3 reserved)\n  SOUTH 4\nPEN 1\n  EAST 1\n"},
		{"errors of warehouses in their order",
			"warehouse MAIN\nwarehouse SOUTH\nwarehouse SOUTH\nreceive X 1 Y\nmove X 1 Y Z\nproduct X x 1.00\nreceive X 1 Y\n" +
				"move X 1 Y Z\nmove X 1 MAIN Z\nmove X 1 SOUTH MAIN\nmove X 1 MAIN MAIN\nstock\n",
			"error: warehouse MAIN exists\nerror: warehouse SOUTH exists\nerror: no product X\nerror: no product X\nerror: no warehouse Y\n" +
				"error: no warehouse Y\nerror: no warehouse Z\nerror: not enough X in SOUTH\nerror: not enough X in MAIN\nX 0\n"},
		{"what is reserved does not move",
			spread + "order Bo\nadd 1 APPLE 4\nplace 1\nmove APPLE 3 MAIN SOUTH\nmove APPLE 2 MAIN SOUTH\nmove APPLE 5 EAST EAST\nmove PEN 1 MAIN EAST\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nAPPLE 15 (4 reserved)\n  MAIN 4 (4 reserved)\n  SOUTH 6\n  EAST 5\nPEN 4\n  SOUTH 3\n  EAST 1\n"},
		{"a line is reserved whole in the first that has it all",
			spread + "move APPLE 3 MAIN EAST\norder Bo\nadd 1 APPLE 4\nadd 1 PEN 1\nplace 1\nstock\n",
			"order 1\nAPPLE 15 (4 reserved)\n  MAIN 3\n  SOUTH 4 (4 reserved)\n  EAST 8\nPEN 4 (1 reserved)\n  MAIN 1 (1 reserved)\n  SOUTH 3\n"},
		{"a line that none has whole is of what each has free",
			spread + "order Bo\nadd 1 APPLE 4\nplace 1\norder Cy\nadd 2 APPLE 7\nplace 2\nstock\n",
			"order 1\norder 2\nAPPLE 15 (11 reserved)\n  MAIN 6 (6 reserved)\n  SOUTH 4 (4 reserved)\n  EAST 5 (1 reserved)\n" +
				"PEN 4\n  MAIN 1\n  SOUTH 3\n"},
		{"ship sends a parcel from each warehouse",
			spread + "order Bo\nadd 1 PEN 4\nadd 1 APPLE 5\nplace 1\nship 1\nshow 1\nstock\nship 1\n",
			"order 1\nparcel 1 from MAIN: 1 PEN, 5 APPLE\nparcel 2 from SOUTH: 3 PEN\n" +
				"order 1 Bo: shipped\n  4 x PEN Blue pen 2.00 = 8.00\n  5 x APPLE Red apple 1.50 = 7.50\ntotal 15.50\n" +
				"parcel 1 from MAIN: 1 PEN, 5 APPLE\nparcel 2 from SOUTH: 3 PEN\nAPPLE 10\n  MAIN 1\n  SOUTH 4\n  EAST 5\nPEN 0\nerror: order 1 is shipped\n"},
		{"an order that leaves in parts is sending, and then shipped",
			spread + "order Bo\nadd 1 APPLE 15\nplace 1\nship 1 SOUTH\nship 1 SOUTH\norders sending\nadd 1 PEN 1\nuse 1 none\nplace 1\nship 1\norders\norders sending\n",
			"order 1\nparcel 1 from SOUTH: 4 APPLE\nerror: order 1 has nothing in SOUTH\n1 Bo sending 22.50\n" +
				"error: order 1 is sending\nerror: order 1 is sending\nerror: order 1 is sending\n" +
				"parcel 2 from MAIN: 6 APPLE\nparcel 3 from EAST: 5 APPLE\n1 Bo shipped 22.50\n"},
		{"errors of ship in their order",
			spread + "ship 1 X\norder Bo\nship 1 X\nship 1 SOUTH\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\nship 1 MAIN\nship 1 X\nship 1 SOUTH\n",
			"error: no order 1\norder 1\nerror: no warehouse X\nerror: order 1 is draft\nerror: order 1 has nothing in SOUTH\n" +
				"parcel 1 from MAIN: 1 PEN\nerror: no warehouse X\nerror: order 1 is shipped\n"},
		{"cancel of a placed order frees it in each warehouse, and keeps its lines",
			spread + "order Bo\nadd 1 PEN 4\nplace 1\ncancel 1\nshow 1\nstock\n",
			"order 1\norder 1 Bo: cancelled\n  4 x PEN Blue pen 2.00 = 8.00\ntotal 8.00\nAPPLE 15\n  MAIN 6\n  SOUTH 4\n  EAST 5\nPEN 4\n  MAIN 1\n  SOUTH 3\n"},
		{"cancel of a sending order leaves what has left, at its price, and counts the rest again",
			"product A a 1.00 10%\nproduct B b 2.00 21%\nproduct C c 3.00\nbulk A 10 0.50\nwarehouse SOUTH\nreceive A 6\nreceive A 6 SOUTH\nreceive B 1\nreceive C 1 SOUTH\n" +
				"code OFF 4.00\norder Bo\nadd 1 C 1\nadd 1 A 12\nadd 1 B 1\nuse 1 OFF\nplace 1\nship 1 MAIN\nshow 1\n" +
				"bulk A 1 9.00\nproduct A z 8.00\ncode OFF 1%\ncancel 1\nshow 1\nstock\ncancel 1\n",
			"order 1\nparcel 1 from MAIN: 6 A, 1 B\n" +
				"order 1 Bo: sending\n  1 x C c 3.00 = 3.00\n  12 x A a 0.50 = 6.00\n  1 x B b 2.00 = 2.00\n" +
				"code OFF -4.00\nnet 7.00\ntax 10% 0.50\ntax 21% 0.42\ntotal 7.92\nparcel 1 from MAIN: 6 A, 1 B\n" +
				"order 1 Bo: shipped\n  6 x A a 0.50 = 3.00\n  1 x B b 2.00 = 2.00\n" +
				"code OFF -4.00\nnet 1.00\ntax 10% 0.00\ntax 21% 0.21\ntotal 1.21\nparcel 1 from MAIN: 6 A, 1 B\n" +
				"A 6\n  SOUTH 6\nB 0\nC 1\n  SOUTH 1\nerror: order 1 is shipped\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestWarehouseLines(t *testing.T) {
	for _, l := range []string{
		"warehouse", "warehouse south", "warehouse \"SOUTH\"", "warehouse A B", "receive A 1 b", "receive A 1 \"B\"", "receive A 1 B C",
		"move A 1 B", "move A 0 B C", "move A 1 B C D", "move A 1 b C", "ship 1 b", "ship 1 A B", "ship MAIN", "orders Sending",
	} {
		if got := answers(t, l+"\n"); got != "error: bad command\n" {
			t.Errorf("%q answers %q", l, got)
		}
	}
}
