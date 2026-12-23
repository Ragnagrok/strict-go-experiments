package shop

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadGood(t *testing.T) {
	for line, want := range map[string]Command{
		"":                                 Nothing{},
		"   ":                              Nothing{},
		`  # "a`:                           Nothing{},
		"product APPLE Red 1.50":           AddProduct{SKU: "APPLE", Name: "Red", Price: 150},
		`  product  T-2 "a  b"  0.05  0% `: AddProduct{SKU: "T-2", Name: "a  b", Price: 5},
		"product A kg 1234567.89 100% kg":  AddProduct{SKU: "A", Name: "kg", Price: 123456789, Tax: 100, Kilo: true},
		"product A 10% 0.50 kg":            AddProduct{SKU: "A", Name: "10%", Price: 50, Kilo: true},
		`product A " " 1.00 21%`:           AddProduct{SKU: "A", Name: " ", Price: 100, Tax: 21},
		"bulk A 0.125 1.00":                AddBulk{SKU: "A", From: 125, Price: 100},
		"code SPRING 10%":                  AddCode{Code{Name: "SPRING", Percent: 10, SKUs: []string{}}},
		"code S 100%  A   B-1 ":            AddCode{Code{Name: "S", Percent: 100, SKUs: []string{"A", "B-1"}}},
		"code S 0.10 A":                    AddCode{Code{Name: "S", Amount: 10, SKUs: []string{"A"}}},
		"warehouse SOUTH":                  AddWarehouse{"SOUTH"},
		"receive A 2.5":                    Receive{"A", 2500, "MAIN"},
		"receive A 999999.999 S":           Receive{"A", 999999999, "S"},
		"move A 1.50 S T":                  Move{"A", 1500, "S", "T"},
		"stock ":                           ListStock{},
		`order "Ana Paz"`:                  NewOrder{"Ana Paz"},
		"order Ñandú":                      NewOrder{"Ñandú"},
		"order #1":                         NewOrder{"#1"},
		"add 999999 A 0.001":               AddLine{999999, "A", 1},
		"remove 1 A":                       RemoveLine{1, "A"},
		"use 1 SPRING":                     UseCode{1, "SPRING"},
		"use 1 none":                       UseCode{1, ""},
		"place 1":                          PlaceOrder{1},
		"ship 1":                           ShipOrder{1, ""},
		"ship 1 S":                         ShipOrder{1, "S"},
		"cancel 1":                         CancelOrder{1},
		"return 1 A 0.01":                  ReturnGoods{1, "A", 10, "MAIN"},
		"return 1 A 3 S":                   ReturnGoods{1, "A", 3000, "S"},
		"show 1":                           ShowOrder{1},
		"orders":                           ListOrders{""},
		"orders draft":                     ListOrders{Draft},
		"orders waiting":                   ListOrders{Waiting},
		"orders placed":                    ListOrders{Placed},
		"orders sending":                   ListOrders{Sending},
		"orders shipped":                   ListOrders{Shipped},
		"orders cancelled":                 ListOrders{Cancelled},
		"pay Ana 0.01":                     Pay{"Ana", 1},
		`limit "Ana" 0.00`:                 SetLimit{"Ana", true, 0},
		"limit none 20.00":                 SetLimit{"none", true, 2000},
		"limit Ana none":                   SetLimit{"Ana", false, 0},
		"balance Ana":                      ShowBalance{"Ana"},
		"customers":                        ListCustomers{},
	} {
		if got, err := readCommand(line); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %#v, %v, want %#v", line, got, err, want)
		}
	}
}

func TestReadBad(t *testing.T) {
	for line := range strings.Lines(`fly
Stock
stock 1
"stock"
stock"
customers x
product A
product a B 1.00
product 1A B 1.00
product "A" B 1.00
product A B 0.00
product A B 1.0
product A B 01.00
product A B 00.50
product A B .50
product A B 12345678.00
product A B 1
product A B -1.00
product A B "1.00"
product A B 1.00 01%
product A B 1.00 101%
product A B 1.00 5
product A B 1.00 00%
product A B 1.00 kg 5%
product A B 1.00 kg kg
product A B 1.00 KG
product A Blue pen 1.00
product A "" 1.00
product A "Blue 1.00
product A "Blue"1.00
product A x"Blue" 1.00
product A Bl"ue 1.00
product A"B" 1.00
bulk A 5 0.00
bulk A 0 1.00
code S 0%
code S 0.00
code S
code S 10% a
code none 10%
warehouse south
receive A 0
receive A 0.0
receive A 0.000
receive A 00.5
receive A 01
receive A 1.
receive A .5
receive A 1.2345
receive A 1234567
receive A 1 S T
move A 1 S
order
order Ana Paz
order ""
order "Ana" "Paz"
add 0 A 1
add 01 A 1
add 1234567 A 1
add 1.5 A 1
use 1
use 1 "none"
place
place 1 2
place "1"
orders lost
orders "draft"
orders draft placed
pay Ana 0.00
limit Ana 0
limit Ana "none"
limit Ana
balance
`) {
		if got, err := readCommand(strings.TrimSuffix(line, "\n")); err != errBadCommand {
			t.Errorf("%q: got %#v, %v", line, got, err)
		}
	}
	if got, err := readCommand("stock\t"); err != errBadCommand {
		t.Errorf("a tab: got %#v, %v", got, err)
	}
}

func writeCheck(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteSmall(t *testing.T) {
	for m, want := range map[Money]string{0: "0.00", 5: "0.05", 150: "1.50", 120000: "1200.00", -200: "-2.00", -5: "-0.05"} {
		writeCheck(t, m.String(), want)
	}
	for q, want := range map[Quantity]string{0: "0", 2500: "2.5", 3000: "3", 125: "0.125", 10000: "10", 100050: "100.05"} {
		writeCheck(t, writeQuantity(q, false), want)
		writeCheck(t, writeQuantity(q, true), want+" kg")
	}
	writeCheck(t, OverLimit{"Ana Paz", 3000, 2000}.Error(), "Ana Paz would owe 30.00, over 20.00")
	writeCheck(t, writeBalance("Ana Paz", 1230)+writeBalance("Ana Paz", 0)+writeBalance("Ana Paz", -200),
		"Ana Paz owes 12.30\nAna Paz owes nothing\nAna Paz is owed 2.00\n")
	writeCheck(t, writeOrderRow(2, Order{Customer: "Bo", State: Draft}, 0), "2 Bo draft 0.00\n")
}

func TestWriteEvents(t *testing.T) {
	writeCheck(t, writeEvents(nil), "")
	writeCheck(t, writeEvents([]Event{
		OrderMade{1},
		ParcelSent{2, Parcel{"MAIN", []Item{{"APPLE", 1250, true}, {"PEN", 1000, false}}}},
		RefundGiven{321}, OrderWaits{7, "APPLE"}, OrderPlaced{7},
	}), "order 1\nparcel 2 from MAIN: 1.25 kg APPLE, 1 PEN\nrefund 3.21\norder 7 waits for APPLE\norder 7 placed\n")
}

func TestWriteStock(t *testing.T) {
	s := Shop{
		Products:   map[string]Product{"PEN": {}, "APPLE": {Kilo: true}, "BAG": {}},
		Warehouses: []string{"MAIN", "SOUTH", "EAST"},
		Stock: map[Location]Held{
			{"APPLE", "MAIN"}: {6000, 2000}, {"APPLE", "SOUTH"}: {2750, 0}, {"APPLE", "EAST"}: {},
			{"BAG", "EAST"}: {4000, 4000},
		},
	}
	writeCheck(t, writeStock(s), `APPLE 8.75 kg (2 kg reserved)
  MAIN 6 kg (2 kg reserved)
  SOUTH 2.75 kg
BAG 4 (4 reserved)
  EAST 4 (4 reserved)
PEN 0
`)
	s.Warehouses = []string{"MAIN"}
	writeCheck(t, writeStock(s), "APPLE 6 kg (2 kg reserved)\nBAG 0\nPEN 0\n")
	writeCheck(t, writeStock(Shop{}), "")
}

func TestWriteOrder(t *testing.T) {
	o := Order{Customer: "Ana Paz", State: Placed, Code: Code{Name: "SPRING"}, Lines: []Line{
		{SKU: "APPLE", Quantity: 12000, Name: "Red apple", Price: 125},
		{SKU: "PEN", Quantity: 1000, Name: "Blue pen", Price: 200},
	}}
	b := Bill{Lines: []LineBill{{Cost: 1500}, {Cost: 200}}, Discount: 170, Net: 1530, Taxes: []Tax{{10, 135}, {21, 38}}, Total: 1703}
	writeCheck(t, writeOrder(1, o, b), `order 1 Ana Paz: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
`)
	o = Order{Customer: "Ana Paz", State: Sending, Lines: []Line{
		{SKU: "APPLE", Quantity: 1250, Kilo: true, Name: "Red apple", Price: 150, Returned: 500, Refunded: 75},
		{SKU: "PEN", Quantity: 2000, Name: "Blue pen", Price: 200},
	}, Parcels: []Parcel{{"MAIN", []Item{{"APPLE", 1250, true}}}}}
	b = Bill{Lines: []LineBill{{Cost: 188}, {Cost: 400}}, Net: 588, Total: 588}
	writeCheck(t, writeOrder(1, o, b), `order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE
returned 0.5 kg APPLE 0.75
`)
	writeCheck(t, writeOrder(2, Order{Customer: "Bo", State: Draft, Code: Code{Name: "S"}}, Bill{}),
		"order 2 Bo: draft\ncode S -0.00\nnet 0.00\ntotal 0.00\n")
	writeCheck(t, writeOrder(2, Order{Customer: "Bo", State: Draft}, Bill{Taxes: []Tax{{5, 0}}}),
		"order 2 Bo: draft\nnet 0.00\ntax 5% 0.00\ntotal 0.00\n")
}
