package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// warehouseSetup is two warehouses: MAIN, and SOUTH with 4 APPLE. MAIN has 2 APPLE and 1 PEN.
const warehouseSetup = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\n" +
	"receive APPLE 2\nwarehouse SOUTH\nreceive APPLE 4 SOUTH\nreceive PEN 1\n"

func TestWarehouses(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"stock by warehouse, the ones with none left out",
			warehouseSetup + "stock\nstock\n",
			"APPLE 6\n  MAIN 2\n  SOUTH 4\nPEN 1\n  MAIN 1\nAPPLE 6\n  MAIN 2\n  SOUTH 4\nPEN 1\n  MAIN 1\n"},
		{"a warehouse with none of a product is left out", "product A \"X\" 1.00\nreceive A 3\nwarehouse SOUTH\nstock\n",
			"A 3\n  MAIN 3\n"},
		{"the errors of warehouses, in their order",
			warehouseSetup + "warehouse SOUTH\nwarehouse MAIN\nreceive NOPE 1 SOUTH\nreceive APPLE 1 NORTH\nmove NOPE 1 NORTH SOUTH\n" +
				"move APPLE 1 NORTH SOUTH\nmove APPLE 1 MAIN NORTH\nmove APPLE 3 MAIN SOUTH\n",
			"error: warehouse SOUTH exists\nerror: warehouse MAIN exists\nerror: no product NOPE\n" +
				"error: no warehouse NORTH\nerror: no product NOPE\nerror: no warehouse NORTH\n" +
				"error: no warehouse NORTH\nerror: not enough APPLE in MAIN\n"},
		{"move takes free stock from one warehouse to another",
			warehouseSetup + "move APPLE 1 SOUTH MAIN\nstock\nmove APPLE 4 MAIN SOUTH\nmove APPLE 3 MAIN MAIN\nstock\n",
			"APPLE 6\n  MAIN 3\n  SOUTH 3\nPEN 1\n  MAIN 1\n" +
				"error: not enough APPLE in MAIN\nAPPLE 6\n  MAIN 3\n  SOUTH 3\nPEN 1\n  MAIN 1\n"},
		{"what is reserved does not move",
			warehouseSetup + "order A\nadd 1 APPLE 2\nplace 1\nmove APPLE 1 MAIN SOUTH\nmove APPLE 3 SOUTH MAIN\nstock\n",
			"order 1\nerror: not enough APPLE in MAIN\nAPPLE 6 (2 reserved)\n  MAIN 5 (2 reserved)\n  SOUTH 1\nPEN 1\n  MAIN 1\n"},
		{"a line is reserved whole in the first warehouse that has all of it, else split in order",
			warehouseSetup + "order A\nadd 1 APPLE 3\nadd 1 PEN 1\nplace 1\nstock\norder B\nadd 2 APPLE 6\nplace 2\nstock\n",
			"order 1\n" +
				"APPLE 6 (3 reserved)\n  MAIN 2\n  SOUTH 4 (3 reserved)\nPEN 1 (1 reserved)\n  MAIN 1 (1 reserved)\n" +
				"order 2\norder 2 waits for APPLE\n" +
				"APPLE 6 (3 reserved)\n  MAIN 2\n  SOUTH 4 (3 reserved)\nPEN 1 (1 reserved)\n  MAIN 1 (1 reserved)\n"},
		{"a line split over the warehouses, and the parcels of the example",
			warehouseSetup + "order A\nadd 1 APPLE 6\nadd 1 PEN 1\nplace 1\nship 1\nshow 1\n",
			"order 1\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nparcel 2 from SOUTH: 4 APPLE\n" +
				"order 1 A: shipped\n  6 x APPLE Red apple 1.50 = 9.00\n  1 x PEN Blue pen 2.00 = 2.00\ntotal 11.00\n" +
				"parcel 1 from MAIN: 2 APPLE, 1 PEN\nparcel 2 from SOUTH: 4 APPLE\n"},
		{"ship a warehouse at a time; sending; cancel ends what has not left and keeps the rest",
			warehouseSetup + "order A\nadd 1 APPLE 6\nadd 1 PEN 1\nplace 1\nship 1 SOUTH\norders sending\nstock\n" +
				"cancel 1\nshow 1\norders\nstock\n",
			"order 1\nparcel 1 from SOUTH: 4 APPLE\n1 A sending 11.00\n" +
				"APPLE 2 (2 reserved)\n  MAIN 2 (2 reserved)\nPEN 1 (1 reserved)\n  MAIN 1 (1 reserved)\n" +
				"order 1 A: shipped\n  4 x APPLE Red apple 1.50 = 6.00\ntotal 6.00\nparcel 1 from SOUTH: 4 APPLE\n" +
				"1 A shipped 6.00\n" +
				"APPLE 2\n  MAIN 2\nPEN 1\n  MAIN 1\n"},
		{"the errors of ship",
			warehouseSetup + "order A\nadd 1 APPLE 1\nship 1 SOUTH\nship 1 NORTH\nship 9 NORTH\nplace 1\nship 1 SOUTH\nship 1 MAIN\nship 1 MAIN\n",
			"order 1\nerror: order 1 is draft\nerror: no warehouse NORTH\nerror: no order 9\n" +
				"error: order 1 has nothing in SOUTH\nparcel 1 from MAIN: 1 APPLE\nerror: order 1 is shipped\n"},
		{"a sending order cannot be placed, changed or used; orders sending lists it",
			warehouseSetup + "order A\nadd 1 APPLE 6\nplace 1\nship 1 SOUTH\nadd 1 PEN 1\nremove 1 APPLE\nplace 1\nuse 1 none\norders sending\norders placed\n",
			"order 1\nparcel 1 from SOUTH: 4 APPLE\nerror: order 1 is sending\nerror: order 1 is sending\nerror: order 1 is sending\nerror: order 1 is sending\n" +
				"1 A sending 9.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Lines that CHANGES.md does not give are bad commands, and change nothing.
func TestWarehouseBadCommands(t *testing.T) {
	for _, line := range []string{
		"warehouse", "warehouse A B", "warehouse \"A\"", "warehouse south", "warehouse 1A x",
		"receive APPLE 1 SOUTH extra", "receive APPLE 1 \"SOUTH\"", "receive APPLE 1 south",
		"move APPLE 1 MAIN", "move APPLE 0 MAIN SOUTH", "move APPLE 1 MAIN SOUTH extra", "move apple 1 MAIN SOUTH",
		"move APPLE 1 \"MAIN\" SOUTH", "MOVE APPLE 1 MAIN SOUTH",
		"ship 1 SOUTH extra", "ship 1 \"SOUTH\"", "ship 1 south", "ship", "ship 1 2",
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%q: got %q", line, got)
		}
	}
}

// Random scripts with warehouses, moves and partial shipments: the shop never fails, and what it keeps is consistent.
func TestRandomWarehouseScriptsStayConsistent(t *testing.T) {
	skus := []string{"A", "B", "C-1"}
	places := []string{"MAIN", "SOUTH", "EAST"}
	for range 200 {
		s := New()
		for range 80 {
			var line string
			switch rand.Intn(16) {
			case 0:
				line = fmt.Sprintf("product %s \"P %d\" %d.%02d", skus[rand.Intn(3)], rand.Intn(9), rand.Intn(20), 1+rand.Intn(99))
			case 1:
				line = fmt.Sprintf("warehouse %s", places[rand.Intn(3)])
			case 2, 3:
				line = fmt.Sprintf("receive %s %d %s", skus[rand.Intn(3)], 1+rand.Intn(20), places[rand.Intn(3)])
			case 4:
				line = fmt.Sprintf("receive %s %d", skus[rand.Intn(3)], 1+rand.Intn(20))
			case 5, 6:
				line = fmt.Sprintf("move %s %d %s %s", skus[rand.Intn(3)], 1+rand.Intn(9), places[rand.Intn(3)], places[rand.Intn(3)])
			case 7:
				line = fmt.Sprintf("order C%d", rand.Intn(3))
			case 8:
				line = fmt.Sprintf("add %d %s %d", 1+rand.Intn(6), skus[rand.Intn(3)], 1+rand.Intn(9))
			case 9:
				line = fmt.Sprintf("place %d", 1+rand.Intn(6))
			case 10:
				line = fmt.Sprintf("ship %d %s", 1+rand.Intn(6), places[rand.Intn(3)])
			case 11:
				line = fmt.Sprintf("ship %d", 1+rand.Intn(6))
			case 12:
				line = fmt.Sprintf("cancel %d", 1+rand.Intn(6))
			case 13:
				line = fmt.Sprintf("show %d", 1+rand.Intn(6))
			case 14:
				line = fmt.Sprintf("remove %d %s", 1+rand.Intn(6), skus[rand.Intn(3)])
			default:
				line = "orders sending"
			}
			out := s.Line(line)
			if strings.Contains(out, "bad command") {
				t.Fatalf("%q is a bad command in a random script", line)
			}
			checkConsistent(t, s)
			checkBills(t, s)
		}
	}
}
