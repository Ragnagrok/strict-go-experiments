package shop

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadGoodCommands(t *testing.T) {
	limit, zero := Cents(2000), Cents(0)
	for line, want := range map[string]Command{
		`product APPLE Red 1.50`:                  SetProduct{SKU: "APPLE", Name: "Red", Price: 150},
		`  product  T-SHIRT2  "Blue  pen" 0.05  `: SetProduct{SKU: "T-SHIRT2", Name: "Blue  pen", Price: 5},
		`product A- " " 9999999.99 0%`:            SetProduct{SKU: "A-", Name: " ", Price: 999999999},
		`product A kg 1.00 kg`:                    SetProduct{SKU: "A", Name: "kg", Price: 100, Kilo: true},
		`product A #x 1.00 100% kg`:               SetProduct{SKU: "A", Name: "#x", Price: 100, Tax: 100, Kilo: true},
		`product A "10%" 1.00 21%`:                SetProduct{SKU: "A", Name: "10%", Price: 100, Tax: 21},
		`bulk A 2.5 1.25`:                         SetBulk{SKU: "A", From: 2500, Price: 125},
		`code SPRING 10%`:                         SetCode{Code: "SPRING", Discount: Discount{Percent: 10}},
		`code SPRING 100% B A`:                    SetCode{Code: "SPRING", Discount: Discount{Percent: 100, SKUs: []string{"B", "A"}}},
		`code S 0.01 A`:                           SetCode{Code: "S", Discount: Discount{Amount: 1, SKUs: []string{"A"}}},
		`warehouse SOUTH`:                         AddWarehouse{Name: "SOUTH"},
		`receive A 999999.999`:                    Receive{SKU: "A", Qty: 999999999, Warehouse: "MAIN"},
		`receive A 0.125 SOUTH`:                   Receive{SKU: "A", Qty: 125, Warehouse: "SOUTH"},
		`move A 1.50 MAIN SOUTH`:                  Move{SKU: "A", Qty: 1500, From: "MAIN", To: "SOUTH"},
		`stock`:                                   ListStock{},
		`order "Ana Paz"`:                         NewOrder{Customer: "Ana Paz"},
		`order none`:                              NewOrder{Customer: "none"},
		"order a\tb":                              NewOrder{Customer: "a\tb"},
		`add 999999 A 3`:                          AddLine{Order: 999999, SKU: "A", Qty: 3000},
		`remove 1 A`:                              RemoveLine{Order: 1, SKU: "A"},
		`use 1 SPRING`:                            UseCode{Order: 1, Code: "SPRING"},
		`use 1 none`:                              UseCode{Order: 1},
		`place 1`:                                 Place{Order: 1},
		`ship 1`:                                  Ship{Order: 1},
		`ship 1 SOUTH`:                            Ship{Order: 1, Warehouse: "SOUTH"},
		`cancel 10`:                               Cancel{Order: 10},
		`show 1`:                                  ShowOrder{Order: 1},
		`orders`:                                  ListOrders{},
		`orders draft`:                            ListOrders{State: Draft},
		`orders waiting`:                          ListOrders{State: Waiting},
		`orders placed`:                           ListOrders{State: Placed},
		`orders sending`:                          ListOrders{State: Sending},
		`orders shipped`:                          ListOrders{State: Shipped},
		`orders cancelled`:                        ListOrders{State: Cancelled},
		`return 1 A 0.5`:                          Return{Order: 1, SKU: "A", Qty: 500, Warehouse: "MAIN"},
		`return 1 A 1 SOUTH`:                      Return{Order: 1, SKU: "A", Qty: 1000, Warehouse: "SOUTH"},
		`pay Ana 0.50`:                            Pay{Customer: "Ana", Amount: 50},
		`balance "Ana"`:                           ShowBalance{Customer: "Ana"},
		`customers`:                               ListCustomers{},
		`limit Ana 20.00`:                         SetLimit{Customer: "Ana", Limit: &limit},
		`limit Ana 0.00`:                          SetLimit{Customer: "Ana", Limit: &zero},
		`limit "none" none`:                       SetLimit{Customer: "none"},
	} {
		if got, ok := readCommand(line); !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %#v, %v; want %#v", line, got, ok, want)
		}
	}
}

func TestReadBadCommands(t *testing.T) {
	for line := range strings.Lines(`shelve
Stock
"stock"
stock now
stock "x"
product
product A
product A N
product a N 1.00
product 1A N 1.00
product -A N 1.00
product "A" N 1.00
product A "" 1.00
product A "N 1.00
product A N" 1.00
product A N"x" 1.00
product A "N"x 1.00
product A "N""x" 1.00
product A "N"1.00
product A N 0.00
product A N 1
product A N 1.0
product A N 1.000
product A N .50
product A N 01.00
product A N 00.50
product A N -1.00
product A N +1.00
product A N 10000000.00
product A N "1.00"
product A N 1.00 21
product A N 1.00 021%
product A N 1.00 00%
product A N 1.00 101%
product A N 1.00 %
product A N 1.00 -1%
product A N 1.00 KG
product A N 1.00 "kg"
product A N 1.00 "10%"
product A N 1.00 kg 10%
product A N 1.00 kg kg
product A N 1.00 10% 10%
product A N 1.00 10% kg x
bulk A 0 1.00
bulk A 1 0.00
bulk A 1
bulk A 1 1.00 x
code S
code S 0%
code S 0.00
code S 101%
code S 5
code S "5%"
code S 5% a
code S 5% A "B"
code s 5%
warehouse
warehouse south
warehouse "SOUTH"
warehouse A B
receive A
receive A 0
receive A 0.0
receive A 0.000
receive A 01
receive A 00.5
receive A 1.
receive A .5
receive A 1.2345
receive A 1000000
receive A 1,5
receive A 1e3
receive A -1
receive A 1 b
receive A 1 B C
move A 1 MAIN
move A 1 MAIN SOUTH X
order
order Ana Paz
order ""
order "Ana
add 0 A 1
add 1.0 A 1
add 01 A 1
add 1000000 A 1
add 1 A
add 1 A 1 X
remove 1
remove 1 A 1
use 1
use 1 "none"
use 1 None
use 1 none none
place
place x
place "1"
place 1 2
ship
ship 1 none
ship 1 A B
cancel
cancel 1 A
show
show 1 1
orders Placed
orders all
orders "placed"
orders placed placed
return 1 A
return 1 A 1 B C
pay Ana
pay Ana 0.00
pay Ana Paz 1.00
balance
balance Ana Paz
customers x
limit Ana
limit Ana "none"
limit Ana 5
limit Ana none x
`) {
		line = strings.TrimSuffix(line, "\n")
		if got, ok := readCommand(line); ok {
			t.Errorf("%s: it is read as %#v", line, got)
		}
	}
	for _, line := range []string{"\t", "stock\t", "place\t1", "order Ana\t\"Paz\""} {
		if got, ok := readCommand(line); ok {
			t.Errorf("%q: it is read as %#v", line, got)
		}
	}
}

func TestRunLines(t *testing.T) {
	bad := "error: bad command\n"
	for _, c := range []struct{ input, want string }{
		{"\n   \n# x\n   #\"\n#\n", ""},
		{"x\n\nx", bad + bad},
		{"x\nx\n", bad + bad},
		{"#" + strings.Repeat("a", 1<<20) + "\n" + strings.Repeat("a", 1<<20), bad},
	} {
		var out strings.Builder
		if err := Run(strings.NewReader(c.input), &out); err != nil || out.String() != c.want {
			t.Errorf("%.20q: got %q, %v; want %q", c.input, out.String(), err, c.want)
		}
	}
}

func TestRunSaysThatItCannotRead(t *testing.T) {
	broken := errors.New("broken")
	if err := Run(iotest.ErrReader(broken), &strings.Builder{}); !errors.Is(err, broken) {
		t.Errorf("got %v", err)
	}
}

func TestNewShop(t *testing.T) {
	s := New()
	if s.Products == nil || s.Codes == nil || s.Customers == nil {
		t.Error("a map is not made")
	}
	if len(s.Warehouses) != 1 || s.Warehouses[0].Name != Main || s.Warehouses[0].Shelves == nil {
		t.Errorf("the warehouses are %v", s.Warehouses)
	}
}
