package shop

import (
	"math"
	"reflect"
	"testing"
)

// billShop has an order, a draft of 12 APPLE and 1 PEN with the code SPRING, made by hand.
func billShop() (*Shop, *order) {
	s := &Shop{
		products: map[string]*product{
			"APPLE": {sku: "APPLE", name: "Red apple", price: 150, tax: 10, bulk: map[Qty]Money{10 * one: 125, 5 * one: 140, 20 * one: 100}},
			"PEN":   {sku: "PEN", name: "Blue pen", price: 200, tax: 21, bulk: map[Qty]Money{}},
			"PEAR":  {sku: "PEAR", name: "Pear", price: 150, kg: true, bulk: map[Qty]Money{}},
		},
		codes:     map[string]discount{"SPRING": {percent: 10}},
		customers: map[string]*customer{},
	}
	_, _ = s.addOrder(AddOrder{Customer: "Ana Paz"})
	o := s.orders[0]
	o.code = "SPRING"
	o.lines = []*line{{sku: "APPLE", qty: 12 * one}, {sku: "PEN", qty: one}}
	return s, o
}

func TestBillOfTheSpec(t *testing.T) {
	s, o := billShop()
	want := bill{
		lines: []billLine{
			{terms: terms{name: "Red apple", price: 125, tax: 10}, cost: 1500, net: 1350, tax: 135},
			{terms: terms{name: "Blue pen", price: 200, tax: 21}, cost: 200, net: 180, tax: 38},
		},
		taken: 170, net: 1530, taxes: []rateTax{{10, 135}, {21, 38}}, total: 1703,
	}
	if got := s.bill(o); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestBillAmountIsUsedUpInOrder(t *testing.T) {
	for _, c := range []struct {
		d         discount
		taken     Money
		net1, net Money
	}{
		{discount{amount: 1600}, 1600, 0, 100},
		{discount{amount: 9999}, 1700, 0, 0},
		{discount{amount: 300, skus: []string{"PEN"}}, 200, 1500, 1500},
		{discount{percent: 100, skus: []string{"PEAR"}}, 0, 1500, 1700},
	} {
		s, o := billShop()
		s.codes["SPRING"] = c.d
		b := s.bill(o)
		if b.taken != c.taken || b.lines[0].net != c.net1 || b.net != c.net {
			t.Errorf("%+v: %+v", c.d, b)
		}
		if len(b.taxes) != 2 {
			t.Errorf("%+v: a rate that comes to 0.00 is there too: %+v", c.d, b.taxes)
		}
	}
}

func TestBillBulk(t *testing.T) {
	s, o := billShop()
	for _, c := range []struct {
		qty   Qty
		price Money
	}{{4999, 150}, {5000, 140}, {9999, 140}, {10000, 125}, {20000, 100}, {900000, 100}} {
		o.lines[0].qty = c.qty
		if got := s.bill(o).lines[0].terms.price; got != c.price {
			t.Errorf("%d: %d, want %d", c.qty, got, c.price)
		}
	}
}

// The tax is of each line, and not of the sum of those of a rate.
func TestBillTaxOfEachLine(t *testing.T) {
	s, o := billShop()
	o.code = ""
	s.products["APPLE"] = &product{price: 5, tax: 10}
	s.products["PEN"] = &product{price: 5, tax: 10}
	o.lines[0].qty = one
	if b := s.bill(o); b.total != 12 || !reflect.DeepEqual(b.taxes, []rateTax{{10, 2}}) {
		t.Errorf("%+v", b)
	}
}

func TestBillByTheKilo(t *testing.T) {
	s, o := billShop()
	o.code, o.lines = "", []*line{{sku: "PEAR", qty: 1250}}
	if b := s.bill(o); b.total != 188 || b.taxes != nil || !b.lines[0].terms.kg {
		t.Errorf("%+v", b)
	}
}

func TestFreezeKeepsWhatItHad(t *testing.T) {
	s, o := billShop()
	before := s.bill(o)
	s.freeze(o)
	o.state = placed
	s.products["APPLE"] = &product{name: "Other", price: 1}
	s.codes["SPRING"] = discount{amount: 1}
	if got := s.bill(o); !reflect.DeepEqual(got, before) {
		t.Errorf("got  %+v\nwant %+v", got, before)
	}
	o.lines[0].qty = one // it keeps the price of bulk, and the discount is counted again
	if got := s.bill(o); got.lines[0].cost != 125 || got.taken != 13+20 {
		t.Errorf("%+v", got)
	}
}

func TestMulDiv(t *testing.T) {
	for _, c := range [][4]int64{
		{1, 1, 2, 1}, {1, 1, 3, 0}, {2, 1, 3, 1}, {5, 10, 100, 1}, {49, 1, 100, 0}, {0, 7, 1, 0}, {7, 3, 1, 21},
		{math.MaxInt64, math.MaxInt64, math.MaxInt64, math.MaxInt64},
	} {
		if got := mulDiv(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%v: %d", c, got)
		}
	}
}

func TestOrderErrors(t *testing.T) {
	s, _ := billShop()
	wantErr := func(want string) func(string, error) {
		return func(got string, err error) {
			t.Helper()
			if got != "" || (err == nil && want != "") || (err != nil && err.Error() != want) {
				t.Errorf("got %q, %v; want %q", got, err, want)
			}
		}
	}
	wantErr("no order 7")(s.addLine(AddLine{Order: 7, SKU: "NO", Qty: one}))
	wantErr("no order 7")(s.show(Show{Order: 7}))
	wantErr("no order 2")(s.removeLine(RemoveLine{Order: 2, SKU: "PEN"}))
	wantErr("order 1 has no PEAR")(s.removeLine(RemoveLine{Order: 1, SKU: "PEAR"}))
	wantErr("")(s.removeLine(RemoveLine{Order: 1, SKU: "APPLE"}))
	wantErr("order 1 has no APPLE")(s.removeLine(RemoveLine{Order: 1, SKU: "APPLE"}))
	wantErr("no order 7")(s.useCode(UseCode{Order: 7, Code: "NO"}))
	wantErr("no code NO")(s.useCode(UseCode{Order: 1, Code: "NO"}))
	wantErr("")(s.useCode(UseCode{Order: 1}))
	if o := s.orders[0]; o.code != "" || len(o.lines) != 1 || o.lines[0].sku != "PEN" {
		t.Errorf("%+v", o)
	}
	s.orders[0].state = sending
	wantErr("no code NO")(s.useCode(UseCode{Order: 1, Code: "NO"}))
	wantErr("order 1 is sending")(s.useCode(UseCode{Order: 1}))
	wantErr("order 1 is sending")(s.removeLine(RemoveLine{Order: 1, SKU: "APPLE"}))
}

func TestOrderOfTheSameCustomer(t *testing.T) {
	s, _ := billShop()
	if got, err := s.addOrder(AddOrder{Customer: "Ana Paz"}); got != "order 2\n" || err != nil {
		t.Errorf("%q, %v", got, err)
	}
	if c := s.customers["Ana Paz"]; len(s.customers) != 1 || len(c.orders) != 2 || c.orders[1].number != 2 {
		t.Errorf("%+v", s.customers)
	}
}
