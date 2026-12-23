package shop

import (
	"errors"
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func billEqual(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\ngot  %#v\nwant %#v", what, got, want)
	}
}

func billShop() Shop {
	return Shop{
		Products: map[string]Product{
			"APPLE": {Name: "Red apple", Price: 150, Tax: 10, Bulk: []Bulk{{10_000, 125}, {20_000, 100}}},
			"PEN":   {Name: "Blue pen", Price: 200, Tax: 21},
		},
		Codes:    map[string]Code{"SPRING": {Name: "SPRING", Percent: 10}},
		Accounts: map[string]Account{},
	}
}

func TestBillPriced(t *testing.T) {
	s := billShop()
	for _, c := range []struct {
		q    Quantity
		want Money
	}{{9_999, 150}, {10_000, 125}, {19_999, 125}, {20_000, 100}, {50_000, 100}} {
		draft := Order{State: Draft, Code: Code{Name: "SPRING"}, Lines: []Line{{SKU: "APPLE", Quantity: c.q}}}
		o := priced(s, draft)
		billEqual(t, "line", o.Lines, []Line{{SKU: "APPLE", Quantity: c.q, Name: "Red apple", Price: c.want, Tax: 10}})
		billEqual(t, "code", o.Code, s.Codes["SPRING"])
		billEqual(t, "state", o.State, Draft)
		billEqual(t, "what it received", draft.Lines[0], Line{SKU: "APPLE", Quantity: c.q})
	}
	placed := Order{State: Placed, Code: Code{Name: "SPRING", Percent: 50}, Lines: []Line{{SKU: "PEN", Quantity: 1000, Name: "Old", Price: 7}}}
	billEqual(t, "placed", priced(s, placed), placed)
	billEqual(t, "no code", priced(s, Order{State: Draft}).Code, Code{})
}

func TestBillCounts(t *testing.T) {
	apple, pen := Line{SKU: "APPLE", Quantity: 12_000, Price: 125, Tax: 10}, Line{SKU: "PEN", Quantity: 1000, Price: 200, Tax: 21}
	small := func(sku string, tax int) Line { return Line{SKU: sku, Quantity: 1000, Price: 5, Tax: tax} }
	for _, c := range []struct {
		name  string
		code  Code
		lines []Line
		want  Bill
	}{
		{"empty", Code{}, nil, Bill{}},
		{"the example, taxes from the lowest", Code{Name: "SPRING", Percent: 10}, []Line{pen, apple},
			Bill{[]LineBill{{200, 180, 38}, {1500, 1350, 135}}, 170, 1530, []Tax{{10, 135}, {21, 38}}, 1703}},
		{"an amount, in order", Code{Name: "C", Amount: 1600}, []Line{apple, pen},
			Bill{[]LineBill{{1500, 0, 0}, {200, 100, 21}}, 1600, 100, []Tax{{10, 0}, {21, 21}}, 121}},
		{"more than they cost, only of its lines", Code{Name: "C", Amount: 9999, SKUs: []string{"PEN"}}, []Line{apple, pen},
			Bill{[]LineBill{{1500, 1500, 150}, {200, 0, 0}}, 200, 1500, []Tax{{10, 150}, {21, 0}}, 1650}},
		{"a tax is rounded in each line", Code{}, []Line{small("A", 10), small("B", 10), small("C", 0)},
			Bill{[]LineBill{{5, 5, 1}, {5, 5, 1}, {5, 5, 0}}, 0, 15, []Tax{{10, 2}}, 17}},
		{"half a cent of discount goes up", Code{Name: "C", Percent: 10}, []Line{small("A", 0)},
			Bill{[]LineBill{{5, 4, 0}}, 1, 4, nil, 4}},
		{"by the kilo", Code{}, []Line{{SKU: "A", Quantity: 1250, Kilo: true, Price: 150}},
			Bill{[]LineBill{{188, 188, 0}}, 0, 188, nil, 188}},
		{"very large", Code{}, []Line{{SKU: "A", Quantity: 100_000_000_000, Price: 999_999_999, Tax: 100}},
			Bill{[]LineBill{{99_999_999_900_000_000, 99_999_999_900_000_000, 99_999_999_900_000_000}}, 0, 99_999_999_900_000_000,
				[]Tax{{100, 99_999_999_900_000_000}}, 199_999_999_800_000_000}},
	} {
		billEqual(t, c.name, bill(Order{State: Placed, Code: c.code, Lines: c.lines}), c.want)
	}
}

func TestBillRefund(t *testing.T) {
	o := Order{State: Shipped, Lines: []Line{{SKU: "PEN", Quantity: 1000, Price: 1}, {SKU: "APPLE", Quantity: 3000, Price: 100, Tax: 10}}}
	o.Lines[1].Price = 333 // 9.99 and 1.00 of tax: 10.99
	for returned, want := range map[Quantity]Money{0: 0, 1000: 366, 2000: 733, 3000: 1099} {
		billEqual(t, "refund", refundOf(o, 1, returned), want)
	}
	o = Order{State: Shipped, Lines: []Line{{SKU: "A", Quantity: 999_999_999, Price: 999_999_999, Tax: 100}}}
	billEqual(t, "all of a large one", refundOf(o, 0, 999_999_999), bill(o).Total)
}

func TestBillPart(t *testing.T) {
	for range 10_000 {
		a, b, c := rand.Int63n(1e15), rand.Int63n(1e9), 1+rand.Int63n(1e9)
		b = min(b, c)
		n := new(big.Int).Mul(big.NewInt(a), big.NewInt(2*b))
		n.Add(n, big.NewInt(c)).Div(n, big.NewInt(2*c))
		if got := billPart(a, b, c); got != n.Int64() {
			t.Fatalf("%d * %d / %d = %d, not %v", a, b, c, got, n)
		}
	}
}

func accountShop() Shop {
	s := billShop()
	for _, state := range []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled} {
		s.Orders = append(s.Orders, Order{Customer: "Bo", State: state, Lines: []Line{{SKU: "PEN", Quantity: 1000, Price: 100}}})
	}
	s.Orders[4].Lines[0].Refunded = 30
	s.Orders = append(s.Orders, Order{Customer: "Ana Paz", State: Draft})
	return s
}

func TestAccountOwes(t *testing.T) {
	s := accountShop()
	billEqual(t, "owes", accountOwes(s, "Bo"), Money(370))
	billEqual(t, "balances", accountBalances(s), []accountBalance{{"Ana Paz", 0}, {"Bo", 370}})
	paid, err := accountPay(s, Pay{"Bo", 300})
	billEqual(t, "error", err, nil)
	paid, _ = accountPay(paid, Pay{"Bo", 100})
	billEqual(t, "owes", accountOwes(paid, "Bo"), Money(-30))
	billEqual(t, "balances", accountBalances(paid), []accountBalance{{"Ana Paz", 0}, {"Bo", -30}})
	billEqual(t, "what it received", s, accountShop())
}

func TestAccountLimit(t *testing.T) {
	s := accountShop()
	billEqual(t, "none", checkLimit(s, "Bo"), nil)
	at, _ := accountLimit(s, SetLimit{"Bo", true, 370})
	billEqual(t, "at it", checkLimit(at, "Bo"), nil)
	over, _ := accountLimit(at, SetLimit{"Bo", true, 369})
	billEqual(t, "over it", checkLimit(over, "Bo"), error(OverLimit{"Bo", 370, 369}))
	paid, _ := accountPay(over, Pay{"Bo", 1})
	billEqual(t, "paid", checkLimit(paid, "Bo"), nil)
	none, _ := accountLimit(paid, SetLimit{"Bo", false, 0})
	billEqual(t, "none again", none.Accounts["Bo"], Account{Paid: 1})
	billEqual(t, "what it received", s, accountShop())
}

func TestRunCommand(t *testing.T) {
	s := accountShop()
	for _, c := range []Command{Pay{"Eve", 1}, SetLimit{"Eve", true, 1}, ShowBalance{"Eve"}} {
		after, answer, err := runCommand(s, c)
		if err == nil || err.Error() != "no customer Eve" || answer != "" {
			t.Errorf("%#v: %q, %v", c, answer, err)
		}
		billEqual(t, "the shop", after, s)
	}
	after, answer, err := runCommand(s, Pay{"Bo", 5})
	if err != nil || answer != "" || after.Accounts["Bo"].Paid != 5 {
		t.Errorf("pay: %q, %v, %v", answer, err, after.Accounts)
	}
	after, answer, err = runCommand(s, Nothing{})
	billEqual(t, "nothing", []any{after, answer, err}, []any{s, "", nil})
	billEqual(t, "an error", runError(errors.New("no order 7")), "error: no order 7\n")
}
