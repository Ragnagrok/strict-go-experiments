package shop

import (
	"errors"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadCommands(t *testing.T) {
	for line, want := range map[string]Command{
		"product APPLE Red 1.50":                  SetProduct{SKU: "APPLE", Name: "Red", Price: 150},
		`  product  T-SHIRT2  "Blue  pen" 0.05  `: SetProduct{SKU: "T-SHIRT2", Name: "Blue  pen", Price: 5},
		"product P kg 1.00":                       SetProduct{SKU: "P", Name: "kg", Price: 100},
		`product P "kg" 1.00 kg`:                  SetProduct{SKU: "P", Name: "kg", Price: 100, Kilo: true},
		"product P N 9999999.99 100% kg\n":        SetProduct{SKU: "P", Name: "N", Price: 999999999, Tax: 100, Kilo: true},
		"product P N 1.00 0%":                     SetProduct{SKU: "P", Name: "N", Price: 100},
		"bulk P 2.5 1.25":                         SetBulk{SKU: "P", From: 2500, Price: 125},
		"code SPRING 10%":                         SetCode{Code{Name: "SPRING", Percent: 10}},
		"code S 0.50 B A B":                       SetCode{Code{Name: "S", Amount: 50, SKUs: []string{"B", "A", "B"}}},
		"warehouse SOUTH":                         NewWarehouse{"SOUTH"},
		"receive P 999999.999":                    Receive{"P", 999999999, "MAIN"},
		"receive P 0.125 SOUTH":                   Receive{"P", 125, "SOUTH"},
		"move P 1.50 A B":                         Move{"P", 1500, "A", "B"},
		"stock":                                   ListStock{},
		`pay "Ana Paz" 1.00`:                      Pay{"Ana Paz", 100},
		"balance #1":                              Balance{"#1"},
		"customers":                               ListCustomers{},
		"limit Ana 0.00":                          SetLimit{"Ana", true, 0},
		"limit none none":                         SetLimit{"none", false, 0},
		`order " "`:                               NewOrder{" "},
		"order 1":                                 NewOrder{"1"},
		"order a\tb":                              NewOrder{"a\tb"},
		"add 7 P 3":                               Add{7, "P", 3000},
		"remove 999999 P":                         Remove{999999, "P"},
		"use 7 SPRING":                            Use{7, "SPRING"},
		"use 7 none":                              Use{7, ""},
		"show 7":                                  Show{7},
		"orders":                                  ListOrders{""},
		"orders draft":                            ListOrders{Draft},
		"orders waiting":                          ListOrders{Waiting},
		"orders placed":                           ListOrders{Placed},
		"orders sending":                          ListOrders{Sending},
		"orders shipped":                          ListOrders{Shipped},
		"orders cancelled":                        ListOrders{Cancelled},
		"place 7":                                 PlaceOrder{7},
		"ship 7":                                  Ship{7, ""},
		"ship 7 MAIN":                             Ship{7, "MAIN"},
		"cancel 7":                                Cancel{7},
		"return 7 P 1":                            Return{7, "P", 1000, "MAIN"},
		"return 7 P 0.5 SOUTH":                    Return{7, "P", 500, "SOUTH"},
		"":                                        nil,
		"   \n":                                   nil,
		`  # "`:                                   nil,
	} {
		if got, err := readLine(line); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %#v, %v; want %#v", line, got, err, want)
		}
	}
}

func TestReadBadCommands(t *testing.T) {
	for line := range strings.Lines(`what
Stock
"stock"
stock 1
customers 1
product P N
product P N 0.00
product P N 01.00
product P N 1.5
product P N .50
product P N 12345678.00
product P N -1.00
product P N 1.00 101%
product P N 1.00 05%
product P N 1.00 5
product P N 1.00 kg 5%
product P N 1.00 kg kg
product P N 1.00 5% 5%
product P N 1.00 5% kg 1
product P N 1.00 "kg"
product P N 1.00 "5%"
product P N "1.00"
product "P" N 1.00
product p N 1.00
product 1P N 1.00
product P_1 N 1.00
product P "" 1.00
product P "N 1.00
product P "N"1.00
product P a"b" 1.00
product P "a""b" 1.00
product P Blue pen 1.00
bulk P 5
bulk P 5 0.00
bulk P 0 1.00
code
code S
code S 0%
code S 0.00
code S 10
code s 10%
code S 10% p
code S 10% "P"
warehouse
warehouse south
warehouse A B
receive P
receive P 0
receive P 0.000
receive P 00.5
receive P 05
receive P 1.
receive P .5
receive P 1.0000
receive P 1234567
receive P +1
receive P 1 A B
receive P 1 none
move P 1 A
move P 1 A B C
pay Ana
pay Ana 0.00
pay Ana 1
balance
balance Ana Paz
limit Ana
limit Ana "none"
limit Ana None
limit Ana 1
order
order Ana Paz
order "Ana
order "
order ""
add 1 P
add 0 P 1
add 01 P 1
add 1234567 P 1
add 1.0 P 1
add 1 P 1 1
remove 1
remove 1 P 1
use 1
use 1 spring
use 1 "none"
use x none
show
show "1"
show 1 1
orders "placed"
orders ready
orders placed 1
place
ship
ship 1 main
ship 1 A B
cancel 1 1
return 1 P
return 1 P 0
return 1 P 1 A B
place	1
stock` + "\r\n") {
		if got, err := readLine(line); err == nil || err.Error() != "bad command" || got != nil {
			t.Errorf("%q: %#v, %v", line, got, err)
		}
	}
}

func TestReadText(t *testing.T) {
	for m, want := range map[Money]string{0: "0.00", 5: "0.05", 50: "0.50", 120000: "1200.00"} {
		if got := m.String(); got != want {
			t.Errorf("%d: %s, want %s", int64(m), got, want)
		}
	}
	for q, want := range map[Qty]string{0: "0", 125: "0.125", 50: "0.05", 2500: "2.5", 3000: "3", 100000: "100", 10010: "10.01"} {
		if got := q.text(true); got != want+" kg" {
			t.Errorf("%d: %s, want %s kg", int64(q), got, want)
		}
		if got := q.text(false); got != want {
			t.Errorf("%d: %s, want %s", int64(q), got, want)
		}
	}
}

// What is written of any amount or quantity is read as the same.
func TestReadWhatIsWritten(t *testing.T) {
	for range 10000 {
		m, q := Money(rand.Int63n(1e9)), Qty(1+rand.Int63n(1e9-1))
		if got, ok := readAmount(readWord{text: m.String(), quoted: false}); !ok || got != m {
			t.Fatalf("%v is read as %v, %v", m, got, ok)
		}
		if got, ok := readQty(readWord{text: q.text(false), quoted: false}); !ok || got != q {
			t.Fatalf("%s is read as %d, %v", q.text(false), int64(got), ok)
		}
	}
}

func TestReadRun(t *testing.T) {
	long := strings.Repeat("x", 1<<20)
	const bad = "error: bad command\n"
	for _, c := range []struct{ input, want string }{
		{"\n   \n# what\n  #\n", ""},
		{"what\n\nshow 0\n", bad + bad},
		{"what", bad},
		{"#" + long + "\n" + long + "\nwhat", bad + bad},
	} {
		var out strings.Builder
		if err := Run(strings.NewReader(c.input), &out); err != nil || out.String() != c.want {
			t.Errorf("%.20q: %q, %v; want %q", c.input, out.String(), err, c.want)
		}
	}
}

type readNoWriter struct{}

func (readNoWriter) Write([]byte) (int, error) { return 0, errors.New("full") }

func TestReadRunFails(t *testing.T) {
	broken := errors.New("broken")
	if err := Run(iotest.ErrReader(broken), &strings.Builder{}); !errors.Is(err, broken) {
		t.Errorf("reading: %v", err)
	}
	if err := Run(strings.NewReader("what\n"), readNoWriter{}); err == nil {
		t.Error("writing: no error")
	}
}

func TestReadNewShop(t *testing.T) {
	s := newShop()
	if s.Products == nil || s.Stock == nil || s.Codes == nil || s.Accounts == nil || !reflect.DeepEqual(s.Warehouses, []string{"MAIN"}) {
		t.Errorf("%#v", s)
	}
}
