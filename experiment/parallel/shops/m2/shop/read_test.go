package shop

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadCommand(t *testing.T) {
	for line, want := range map[string]Command{
		`product APPLE "Red apple" 1.50`:  SetProduct{SKU: "APPLE", Name: "Red apple", Price: 150},
		`product T-SHIRT2 kg 0.05 0%`:     SetProduct{SKU: "T-SHIRT2", Name: "kg", Price: 5},
		`product A a 9999999.99 100% kg`:  SetProduct{SKU: "A", Name: "a", Price: 999999999, Tax: 100, Kg: true},
		`product A a 1.00 kg`:             SetProduct{SKU: "A", Name: "a", Price: 100, Kg: true},
		`  product   A  " a  b "  1.00  `: SetProduct{SKU: "A", Name: " a  b ", Price: 100},
		`bulk A 2.5 1.25`:                 SetBulk{SKU: "A", Qty: 2500, Price: 125},
		`code SPRING 10%`:                 SetCode{Code: "SPRING", Discount: discount{percent: 10}},
		`code X-1 0.50 A B`:               SetCode{Code: "X-1", Discount: discount{amount: 50, skus: []string{"A", "B"}}},
		`warehouse SOUTH`:                 AddWarehouse{Name: "SOUTH"},
		`receive A 0.125`:                 Receive{SKU: "A", Qty: 125, Warehouse: "MAIN"},
		`receive A 999999.999 SOUTH`:      Receive{SKU: "A", Qty: 999999999, Warehouse: "SOUTH"},
		`move A 1.50 MAIN SOUTH`:          Move{SKU: "A", Qty: 1500, From: "MAIN", To: "SOUTH"},
		`stock`:                           ListStock{},
		`pay "Ana Paz" 12.30`:             Pay{Customer: "Ana Paz", Amount: 1230},
		`balance "Ana"`:                   Balance{Customer: "Ana"},
		`customers`:                       ListCustomers{},
		`limit Ana none`:                  SetLimit{Customer: "Ana"},
		`limit none 0.00`:                 SetLimit{Customer: "none", Limited: true},
		`limit Ana 20.00`:                 SetLimit{Customer: "Ana", Limited: true, Limit: 2000},
		`order "#1 año"`:                  AddOrder{Customer: "#1 año"},
		`order " "`:                       AddOrder{Customer: " "},
		`add 1 A 3`:                       AddLine{Order: 1, SKU: "A", Qty: 3000},
		`remove 999999 A`:                 RemoveLine{Order: 999999, SKU: "A"},
		`use 1 SPRING`:                    UseCode{Order: 1, Code: "SPRING"},
		`use 1 none`:                      UseCode{Order: 1},
		`show 10`:                         Show{Order: 10},
		`orders`:                          ListOrders{},
		`orders waiting`:                  ListOrders{State: waiting},
		`orders sending`:                  ListOrders{State: sending},
		`place 1`:                         Place{Order: 1},
		`ship 1`:                          Ship{Order: 1},
		`ship 1 MAIN`:                     Ship{Order: 1, Warehouse: "MAIN"},
		`cancel 1`:                        Cancel{Order: 1},
		`return 1 A 0.5`:                  Return{Order: 1, SKU: "A", Qty: 500, Warehouse: "MAIN"},
		`return 1 A 2 SOUTH`:              Return{Order: 1, SKU: "A", Qty: 2000, Warehouse: "SOUTH"},
	} {
		if got, ok := readCommand(line); !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %#v, %v; want %#v", line, got, ok, want)
		}
	}
}

func TestReadBadCommand(t *testing.T) {
	for _, line := range strings.Split(`fly
Stock
"stock"
stock x
product
product A a
product a a 1.00
product 1A a 1.00
product "A" a 1.00
product A "" 1.00
product A "a 1.00
product A "a"b 1.00
product A a"b" 1.00
product A a"b 1.00
product A "a""b" 1.00
product A a "1.00"
product A a b 1.00
product A a 0.00
product A a 1
product A a 1.5
product A a 1.500
product A a .50
product A a 01.00
product A a 00.50
product A a 10000000.00
product A a -1.00
product A a 1.00 5
product A a 1.00 05%
product A a 1.00 00%
product A a 1.00 101%
product A a 1.00 1.5%
product A a 1.00 kg 5%
product A a 1.00 5% kg kg
product A a 1.00 5% KG
product A a 1.00 "kg"
bulk A 0 1.00
bulk A 1 0.00
bulk A 1
code X 0%
code X 0.00
code X 101%
code X
code X 5% a
code none 5%
warehouse south
warehouse
receive A 0
receive A 0.000
receive A 00.5
receive A 01
receive A 1.
receive A .5
receive A 1.0000
receive A 1000000
receive A +1
receive A 1 MAIN MAIN
receive A
move A 1 MAIN
pay Ana 0.00
pay Ana
pay Ana Paz 1.00
balance
limit Ana
limit Ana "none"
limit Ana none none
order
order Ana Paz
order "Ana	Paz
add 0 A 1
add 01 A 1
add 1000000 A 1
add 1.0 A 1
add 1 A
remove 1
use 1
use 1 spring
use 1 "none"
show
show 1 2
orders open
orders "placed"
orders placed placed
place A
ship 1 south
ship
cancel 1 MAIN
return 1 A
return 1 A 1 MAIN MAIN
stock	
	stock`, "\n") {
		if got, ok := readCommand(line); ok {
			t.Errorf("%q is read as %#v", line, got)
		}
		if _, err := (&Shop{}).Do(line); err == nil || err.Error() != "bad command" {
			t.Errorf("%q: error %v", line, err)
		}
	}
}

func TestRunLines(t *testing.T) {
	long := strings.Repeat("x", 200_000)
	echo := func(line string) (string, error) {
		if line == "wrong" {
			return "", errors.New("it is wrong")
		}
		if line == "quiet" {
			return "", nil
		}
		return line + "\n", nil
	}
	var out strings.Builder
	if err := runLines(strings.NewReader("a\n\n   \n  # no\n#\nwrong\nquiet\n"+long+"\n b #"), &out, echo); err != nil {
		t.Fatal(err)
	}
	if want := "a\nerror: it is wrong\n" + long + "\n b #\n"; out.String() != want {
		t.Errorf("got %q", out.String())
	}
	broken := errors.New("broken")
	if err := runLines(iotest.ErrReader(broken), &out, echo); !errors.Is(err, broken) {
		t.Errorf("error %v", err)
	}
}

func TestMoneyString(t *testing.T) {
	for m, want := range map[Money]string{0: "0.00", 5: "0.05", 150: "1.50", 120005: "1200.05"} {
		if got := m.String(); got != want {
			t.Errorf("%d: %s, want %s", int64(m), got, want)
		}
	}
}

func TestQtyText(t *testing.T) {
	for _, c := range []struct {
		q    Qty
		kg   bool
		want string
	}{
		{0, false, "0"}, {2000, false, "2"}, {100000, false, "100"}, {0, true, "0 kg"}, {10000, true, "10 kg"},
		{2500, true, "2.5 kg"}, {125, true, "0.125 kg"}, {1050, true, "1.05 kg"}, {1005, true, "1.005 kg"},
	} {
		if got := c.q.text(c.kg); got != c.want {
			t.Errorf("%d: %q, want %q", int64(c.q), got, c.want)
		}
	}
}
