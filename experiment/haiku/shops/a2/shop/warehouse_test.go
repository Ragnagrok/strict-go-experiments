package shop

import "testing"

// Each script is a set of lines and what they write, as the warehouses of CHANGES.md say.
func TestWarehouseScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a single warehouse has no lines of its own",
			"product APPLE Apple 1.00\nreceive APPLE 3\nstock\n",
			"APPLE 3\n"},
		{"with more warehouses, a line for each that has any, in the order they were made",
			"product APPLE Apple 1.00\nwarehouse ZED\nreceive APPLE 1 ZED\nwarehouse ALPHA\nreceive APPLE 2 ALPHA\nreceive APPLE 3\nstock\n",
			"APPLE 6\n  MAIN 3\n  ZED 1\n  ALPHA 2\n"},
		{"a product with nothing is one line, and the lines of the others follow theirs",
			"product PEN Pen 2.00\nproduct APPLE Apple 1.00\nreceive APPLE 6\nwarehouse SOUTH\nreceive APPLE 4 SOUTH\nstock\n",
			"APPLE 10\n  MAIN 6\n  SOUTH 4\nPEN 0\n"},
		{"the errors of the warehouses, receive and move, in their order",
			"product APPLE Apple 1.00\nreceive APPLE 1 SOUTH\nreceive PEN 1 SOUTH\nreceive APPLE 1 NORTH\n" +
				"move APPLE 1 SOUTH MAIN\nmove PEN 1 NORTH SOUTH\nmove APPLE 1 SOUTH NORTH\nmove APPLE 1 NORTH MAIN\n" +
				"warehouse SOUTH\nwarehouse SOUTH\nwarehouse main\n",
			"error: no warehouse SOUTH\nerror: no product PEN\nerror: no warehouse NORTH\n" +
				"error: no warehouse SOUTH\nerror: no product PEN\nerror: no warehouse SOUTH\nerror: no warehouse NORTH\n" +
				"error: warehouse SOUTH exists\nerror: bad command\n"},
		{"move takes what is free in the warehouse it comes from",
			"product APPLE Apple 1.00\nreceive APPLE 5\nwarehouse SOUTH\nmove APPLE 2 MAIN SOUTH\nmove APPLE 4 SOUTH MAIN\n" +
				"move APPLE 2 MAIN SOUTH\nstock\n",
			"error: not enough APPLE in SOUTH\nAPPLE 5\n  MAIN 1\n  SOUTH 4\n"},
		{"what is reserved does not move",
			"product APPLE Apple 1.00\nreceive APPLE 5\norder A\nadd 1 APPLE 3\nplace 1\nwarehouse SOUTH\n" +
				"move APPLE 3 MAIN SOUTH\nmove APPLE 2 MAIN SOUTH\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nAPPLE 5 (3 reserved)\n  MAIN 3 (3 reserved)\n  SOUTH 2\n"},
		{"a line is reserved whole in the first warehouse that has all of it, else what each has, in order",
			"product APPLE Apple 1.00\nreceive APPLE 2\nwarehouse SOUTH\nreceive APPLE 2 SOUTH\norder A\nadd 1 APPLE 4\n" +
				"place 1\nstock\n",
			"order 1\nAPPLE 4 (4 reserved)\n  MAIN 2 (2 reserved)\n  SOUTH 2 (2 reserved)\n"},
		{"place takes from the warehouses in order, and ship writes a parcel per warehouse it sends from",
			"product APPLE Apple 1.00\nproduct PEN Pen 2.00\nreceive APPLE 3\nwarehouse SOUTH\nreceive APPLE 4 SOUTH\n" +
				"receive PEN 2 SOUTH\norder Ana\nadd 1 APPLE 5\nadd 1 PEN 1\nplace 1\nstock\nship 1 SOUTH\nstock\n",
			"order 1\n" +
				"APPLE 7 (5 reserved)\n  MAIN 3 (3 reserved)\n  SOUTH 4 (2 reserved)\n" +
				"PEN 2 (1 reserved)\n  SOUTH 2 (1 reserved)\n" +
				"parcel 1 from SOUTH: 2 APPLE, 1 PEN\n" +
				"APPLE 5 (3 reserved)\n  MAIN 3 (3 reserved)\n  SOUTH 2\nPEN 1\n  SOUTH 1\n"},
		{"ship from a warehouse with nothing of the order, or an unknown one, or an order not placed",
			"product APPLE Apple 1.00\nreceive APPLE 3\nwarehouse SOUTH\norder A\nship 1\nadd 1 APPLE 1\nship 1 SOUTH\n" +
				"place 1\nship 1 SOUTH\nship 1 NORTH\nship 1 MAIN\nship 1\nship 1\n",
			"order 1\nerror: order 1 is draft\nerror: order 1 is draft\nerror: order 1 has nothing in SOUTH\n" +
				"error: no warehouse NORTH\nparcel 1 from MAIN: 1 APPLE\nerror: order 1 is shipped\nerror: order 1 is shipped\n"},
		{"sending, then shipped, with the parcels after the total of show; orders sending lists it",
			"product APPLE Apple 1.00\nproduct PEN Pen 2.00\nreceive APPLE 3\nwarehouse SOUTH\nreceive APPLE 4 SOUTH\n" +
				"receive PEN 2 SOUTH\norder Ana\nadd 1 APPLE 5\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\nship 1 SOUTH\n" +
				"ship 1 NORTH\norders sending\nship 1\nshow 1\norders\nship 1\n",
			"order 1\n" +
				"parcel 1 from SOUTH: 2 APPLE, 1 PEN\n" +
				"error: order 1 has nothing in SOUTH\n" +
				"error: no warehouse NORTH\n" +
				"1 Ana sending 7.00\n" +
				"parcel 2 from MAIN: 3 APPLE\n" +
				"order 1 Ana: shipped\n  5 x APPLE Apple 1.00 = 5.00\n  1 x PEN Pen 2.00 = 2.00\ntotal 7.00\n" +
				"parcel 1 from SOUTH: 2 APPLE, 1 PEN\nparcel 2 from MAIN: 3 APPLE\n" +
				"1 Ana shipped 7.00\n" +
				"error: order 1 is shipped\n"},
		{"cancelling a sending order keeps what has left, with its prices and the code counted again",
			"product APPLE Apple 1.00\nproduct PEN Pen 2.00\nreceive APPLE 3\nwarehouse SOUTH\nreceive APPLE 4 SOUTH\n" +
				"receive PEN 2 SOUTH\ncode C 1.50\norder Ana\nadd 1 APPLE 5\nadd 1 PEN 1\nuse 1 C\nplace 1\n" +
				"ship 1 SOUTH\ncancel 1\nshow 1\nstock\nship 1\norders\n",
			"order 1\n" +
				"parcel 1 from SOUTH: 2 APPLE, 1 PEN\n" +
				"order 1 Ana: shipped\n  2 x APPLE Apple 1.00 = 2.00\n  1 x PEN Pen 2.00 = 2.00\ncode C -1.50\nnet 2.50\ntotal 2.50\n" +
				"parcel 1 from SOUTH: 2 APPLE, 1 PEN\n" +
				"APPLE 5\n  MAIN 3\n  SOUTH 2\nPEN 1\n  SOUTH 1\n" +
				"error: order 1 is shipped\n" +
				"1 Ana shipped 2.50\n"},
		{"cancelling a placed order ends its reservations",
			"product APPLE Apple 1.00\nreceive APPLE 5\nwarehouse SOUTH\norder A\nadd 1 APPLE 5\nplace 1\nstock\ncancel 1\nstock\n",
			"order 1\nAPPLE 5 (5 reserved)\n  MAIN 5 (5 reserved)\nAPPLE 5\n  MAIN 5\n"},
		{"a single warehouse writes its parcels too",
			"product APPLE Apple 1.00\nreceive APPLE 2\norder A\nadd 1 APPLE 2\nplace 1\nship 1\nshow 1\nstock\n",
			"order 1\nparcel 1 from MAIN: 2 APPLE\norder 1 A: shipped\n  2 x APPLE Apple 1.00 = 2.00\ntotal 2.00\n" +
				"parcel 1 from MAIN: 2 APPLE\nAPPLE 0\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestParseWarehouseCommands(t *testing.T) {
	for _, c := range []struct {
		line string
		ok   bool
	}{
		{"warehouse SOUTH", true},
		{"warehouse south", false},
		{"warehouse", false},
		{"warehouse \"SOUTH\"", false},
		{"warehouse SOUTH NORTH", false},
		{"receive APPLE 1", true},
		{"receive APPLE 1 SOUTH", true},
		{"receive APPLE 1 south", false},
		{"receive APPLE 1 \"SOUTH\"", false},
		{"receive APPLE 1 SOUTH X", false},
		{"move APPLE 1 SOUTH MAIN", true},
		{"move APPLE 1 SOUTH", false},
		{"move apple 1 SOUTH MAIN", false},
		{"move APPLE 0 SOUTH MAIN", false},
		{"move APPLE 1 SOUTH MAIN X", false},
		{"ship 1", true},
		{"ship 1 SOUTH", true},
		{"ship 1 south", false},
		{"ship 1 SOUTH X", false},
		{"ship 0 SOUTH", false},
		{"orders sending", true},
		{"orders sent", false},
	} {
		if _, ok := parse(c.line); ok != c.ok {
			t.Errorf("parse(%q) ok = %v, want %v", c.line, ok, c.ok)
		}
	}
}
