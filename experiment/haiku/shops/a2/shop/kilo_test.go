package shop

import "testing"

// Each script is a set of lines and what they write, as CHANGES.md says of products sold by the kilo and of quantities
// with decimals.
func TestKiloScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example of the kilo",
			"product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 6\nwarehouse SOUTH\n" +
				"receive APPLE 2.75 SOUTH\nreceive PEN 5 SOUTH\norder \"Ana Paz\"\nadd 1 APPLE 1.25\nadd 1 PEN 2\n" +
				"place 1\nship 1 MAIN\nreturn 1 APPLE 0.5 MAIN\nshow 1\nstock\n",
			"order 1\n" +
				"parcel 1 from MAIN: 1.25 kg APPLE\nrefund 0.75\n" +
				"order 1 Ana Paz: sending\n  1.25 kg x APPLE Red apple 1.50 = 1.88\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.88\n" +
				"parcel 1 from MAIN: 1.25 kg APPLE\nreturned 0.5 kg APPLE 0.75\n" +
				"APPLE 8 kg\n  MAIN 5.25 kg\n  SOUTH 2.75 kg\nPEN 5 (2 reserved)\n  SOUTH 5 (2 reserved)\n"},
		{"the errors of the kilo, in their order",
			"product APPLE Apple 1.00 kg\nproduct PEN Pen 2.00\nproduct APPLE Apple 2.00\nproduct PEN Pen 2.00 kg\n" +
				"product APPLE Apple 3.00 10% kg\nreceive PEN 2.5\nreceive APPLE 0.125\nreceive NOPE 2.5\nreceive APPLE 0.0\n" +
				"receive APPLE 1.5 NORTH\nreceive PEN 2.5 NORTH\nbulk PEN 2.5 1.00\nbulk APPLE 2.5 1.00\nstock\n",
			"error: APPLE is sold by the kilo\nerror: PEN is sold by the unit\nerror: PEN is sold by the unit\n" +
				"error: no product NOPE\nerror: bad command\nerror: no warehouse NORTH\nerror: no warehouse NORTH\n" +
				"error: PEN is sold by the unit\nAPPLE 0.125 kg\nPEN 0\n"},
		{"a kilo in an order: lines add up, a whole product cannot take decimals, bulk prices reached by a decimal QTY",
			"product APPLE \"Red apple\" 1.50 kg\nproduct PEN Pen 2.00\nreceive APPLE 3\nreceive PEN 1\norder A\n" +
				"add 1 APPLE 1.5\nadd 1 APPLE 1.5\nadd 1 PEN 2.5\nadd 1 APPLE 0.125\nshow 1\nbulk APPLE 2.5 1.20\nshow 1\n",
			"order 1\nerror: PEN is sold by the unit\n" +
				"order 1 A: draft\n  3.125 kg x APPLE Red apple 1.50 = 4.69\ntotal 4.69\n" +
				"order 1 A: draft\n  3.125 kg x APPLE Red apple 1.20 = 3.75\ntotal 3.75\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestParseQuantities(t *testing.T) {
	for _, c := range []struct {
		line string
		ok   bool
	}{
		{"receive APPLE 2.5", true},
		{"receive APPLE 0.125", true},
		{"receive APPLE 1.50", true},
		{"receive APPLE 3", true},
		{"receive APPLE 999999.999", true},
		{"receive APPLE 0.0", false},
		{"receive APPLE 0.", false},
		{"receive APPLE .5", false},
		{"receive APPLE 01.5", false},
		{"receive APPLE 0.5000", false},
		{"receive APPLE 1000000.5", false},
		{"add 1 APPLE 2.5", true},
		{"add 1 APPLE 0", false},
		{"move APPLE 2.5 MAIN SOUTH", true},
		{"return 1 APPLE 0.5", true},
		{"return 1 APPLE 0.5 SOUTH", true},
		{"bulk APPLE 2.5 1.00", true},
		{"bulk APPLE 0.0 1.00", false},
		{"product APPLE Pen 1.00 kg", true},
		{"product APPLE Pen 1.00 10% kg", true},
		{"product APPLE kg 1.00", true},
		{"product APPLE \"kg\" 1.00", true},
		{"product APPLE Pen kg", false},
		{"product APPLE Pen 1.00 kg 10%", false},
		{"product APPLE Pen 1.00 KG", false},
		{"product APPLE Pen 1.00 kg kg", false},
		{"orders waiting", true},
		{"orders waits", false},
	} {
		if _, ok := parse(c.line); ok != c.ok {
			t.Errorf("parse(%q) ok = %v, want %v", c.line, ok, c.ok)
		}
	}
}
