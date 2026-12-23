package shop

import (
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func billShop() Shop {
	return Shop{
		Products: map[string]Product{
			"APPLE": {Name: "Red apple", Price: 150, Tax: 10, Bulk: []Bulk{{From: 10 * one, Price: 125}, {From: 20 * one, Price: 100}}},
			"PEN":   {Name: "Blue pen", Price: 200, Tax: 21},
		},
		Warehouses: []string{mainWarehouse},
		Stock:      Stock{},
		Codes:      map[string]Code{"SPRING": {Name: "SPRING", Percent: 10}},
		Orders: []Order{
			{Number: 1, Customer: "Ana Paz", State: Draft, Code: Code{Name: "SPRING"},
				Lines: []Line{{SKU: "APPLE", Qty: 12 * one}, {SKU: "PEN", Qty: one}}},
			{Number: 2, Customer: "Bo", State: Placed, Lines: []Line{{SKU: "PEN", Qty: one, Name: "Old", Price: 5}}},
		},
		Accounts: map[string]Account{"Ana Paz": {Paid: 7}, "Bo": {}},
	}
}

func billSame(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\ngot  %+v\nwant %+v", what, got, want)
	}
}

func TestBillOfTheExample(t *testing.T) {
	s := billShop()
	o := s.today(s.Orders[0])
	billSame(t, "bill", o.bill(), Bill{
		Lines:    []LineBill{{1500, 150, 1350, 135}, {200, 20, 180, 38}},
		Discount: 170, Net: 1530, Taxes: []RateTax{{10, 135}, {21, 38}}, Total: 1703,
	})
	billSame(t, "name", o.Lines[0].Name, "Red apple")
	billSame(t, "shop", s, billShop())
	billSame(t, "placed", s.today(s.Orders[1]), s.Orders[1])
	billSame(t, "empty", Order{}.bill().Total, Money(0))
}

func TestBillPrice(t *testing.T) {
	p := billShop().Products["APPLE"]
	for q, want := range map[Qty]Money{one: 150, 10*one - 1: 150, 10 * one: 125, 20*one - 1: 125, 20 * one: 100, 99 * one: 100} {
		billSame(t, "price", billPrice(p, q), want)
	}
}

func TestBillCodes(t *testing.T) {
	lines := []Line{{SKU: "A", Qty: one, Price: 105}, {SKU: "B", Qty: one, Price: 300}, {SKU: "C", Qty: one, Price: 500}}
	for _, c := range []struct {
		code Code
		want [3]Money
	}{
		{Code{}, [3]Money{}},
		{Code{Name: "X", Percent: 10}, [3]Money{11, 30, 50}},
		{Code{Name: "X", Percent: 100, SKUs: []string{"C"}}, [3]Money{0, 0, 500}},
		{Code{Name: "X", Amount: 200}, [3]Money{105, 95, 0}},
		{Code{Name: "X", Amount: 400, SKUs: []string{"C", "A"}}, [3]Money{105, 0, 295}},
		{Code{Name: "X", Amount: 9999}, [3]Money{105, 300, 500}},
	} {
		b := Order{Lines: lines, Code: c.code}.bill()
		billSame(t, "discounts", [3]Money{b.Lines[0].Discount, b.Lines[1].Discount, b.Lines[2].Discount}, c.want)
		billSame(t, "net", b.Net, 905-c.want[0]-c.want[1]-c.want[2])
	}
}

// The tax is rounded in each line, and a rate is there also when it comes to nothing.
func TestBillTaxes(t *testing.T) {
	b := Order{Lines: []Line{
		{SKU: "A", Qty: one, Price: 5, Tax: 10}, {SKU: "B", Qty: one, Price: 5, Tax: 10},
		{SKU: "C", Qty: one, Price: 1, Tax: 4}, {SKU: "D", Qty: 1250, Price: 150},
	}}.bill()
	billSame(t, "taxes", b.Taxes, []RateTax{{4, 0}, {10, 2}})
	billSame(t, "total", b.Total, Money(5+5+1+188+2))
}

func TestBillRefund(t *testing.T) {
	o := Order{State: Shipped, Lines: []Line{{SKU: "A", Qty: 3 * one, Price: 33, Tax: 1}}} // 0.99 and 0.01
	for returned, want := range map[Qty]Money{0: 0, one: 33, 2 * one: 67, 3 * one: 100, 1500: 50} {
		billSame(t, "refund", o.refund(0, returned), want)
	}
	const many = 5_000_000 * one
	o = Order{Lines: []Line{{SKU: "A", Qty: many, Price: 999_999_999, Tax: 100}}}
	billSame(t, "large", o.refund(0, many), Money(2*5_000_000*999_999_999))
}

func TestBillShareIsExact(t *testing.T) {
	for range 10000 {
		d := 1 + rand.Int63n(1<<uint(1+rand.Intn(40)))
		a, b := rand.Int63n(1<<50), rand.Int63n(d+1)
		want := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
		want.Mul(want, big.NewInt(2)).Add(want, big.NewInt(d)).Div(want, big.NewInt(2*d))
		if got := billShare(a, b, d); got != want.Int64() {
			t.Fatalf("%d * %d / %d = %d, not %v", a, b, d, got, want)
		}
	}
}

func TestBillOrderCommands(t *testing.T) {
	s := billShop()
	after, text, err := NewOrder{Customer: "Cy"}.do(s)
	if text != "order 3\n" || err != nil || len(after.Orders) != 3 || after.Orders[2].State != Draft || len(after.Accounts) != 3 {
		t.Errorf("new order: %q, %v, %+v", text, err, after)
	}
	after, _, _ = NewOrder{Customer: "Ana Paz"}.do(s)
	billSame(t, "accounts", after.Accounts, s.Accounts)

	after, text, err = Remove{Order: 1, SKU: "APPLE"}.do(s)
	if text != "" || err != nil || len(after.Orders[0].Lines) != 1 || after.Orders[0].Lines[0].SKU != "PEN" {
		t.Errorf("remove: %q, %v, %+v", text, err, after)
	}
	after, _, err = Use{Order: 1}.do(s)
	if err != nil || after.Orders[0].Code.Name != "" {
		t.Errorf("use none: %v, %+v", err, after)
	}
	after, _, err = Use{Order: 1, Code: "SPRING"}.do(after)
	if err != nil || after.today(after.Orders[0]).Code.Percent != 10 {
		t.Errorf("use: %v, %+v", err, after)
	}

	o := s.Orders[0].billAdd("APPLE", 500).billAdd("KIWI", one)
	billSame(t, "added", o.Lines, []Line{{SKU: "APPLE", Qty: 12500}, {SKU: "PEN", Qty: one}, {SKU: "KIWI", Qty: one}})
	billSame(t, "the shop is as it was", s, billShop())
}

func TestBillOrderErrors(t *testing.T) {
	for _, c := range []struct {
		command Command
		want    string
	}{
		{Add{Order: 7, SKU: "NO", Qty: 1}, "no order 7"},
		{Show{Order: 3}, "no order 3"},
		{Remove{Order: 7, SKU: "NO"}, "no order 7"},
		{Remove{Order: 2, SKU: "NO"}, "order 2 is placed"},
		{Remove{Order: 1, SKU: "NO"}, "order 1 has no NO"},
		{Use{Order: 7, Code: "NO"}, "no order 7"},
		{Use{Order: 2, Code: "NO"}, "no code NO"},
		{Use{Order: 2, Code: "SPRING"}, "order 2 is placed"},
		{Use{Order: 2}, "order 2 is placed"},
	} {
		after, text, err := c.command.do(billShop())
		if err == nil || err.Error() != c.want || text != "" {
			t.Errorf("%+v: %q, %v, not %s", c.command, text, err, c.want)
		}
		billSame(t, "shop", after, billShop())
	}
}
