package shop

import (
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func billTestShop() *Shop {
	return &Shop{
		Products: map[string]*Product{
			"APPLE": {SKU: "APPLE", Name: "Red apple", Price: 150, Tax: 10, Bulk: []Bulk{{From: 10000, Price: 125}, {From: 20000, Price: 100}}},
			"PEN":   {SKU: "PEN", Name: "Blue pen", Price: 200, Tax: 21},
			"PEAR":  {SKU: "PEAR", Name: "Pear", Price: 150, Kilo: true},
		},
		Codes:     map[string]Discount{"SPRING": {Percent: 10}},
		Customers: map[string]*Customer{},
	}
}

func TestMoney(t *testing.T) {
	for c, want := range map[Cents]string{0: "0.00", 5: "0.05", 120000: "1200.00", -170: "-1.70", -5: "-0.05"} {
		if got := c.String(); got != want {
			t.Errorf("%d is %q, not %q", int64(c), got, want)
		}
	}
}

func TestQuantity(t *testing.T) {
	for _, c := range []struct {
		q    Qty
		kilo bool
		want string
	}{
		{3000, false, "3"}, {0, false, "0"}, {10000, false, "10"},
		{2500, true, "2.5 kg"}, {3000, true, "3 kg"}, {125, true, "0.125 kg"}, {1050, true, "1.05 kg"}, {5, true, "0.005 kg"}, {0, true, "0 kg"},
	} {
		if got := c.q.text(c.kilo); got != c.want {
			t.Errorf("%d is %q, not %q", int64(c.q), got, c.want)
		}
	}
}

func TestShare(t *testing.T) {
	for range 10000 {
		a, p, w := rand.Int63n(1e15), rand.Int63n(1e12), 1+rand.Int63n(1e12)
		if rand.Intn(2) == 0 { // small ones, with many halves
			a, p, w = a%50, p%50, 1+w%20
		}
		p = min(p, w)
		want := new(big.Int).Mul(big.NewInt(2*a), big.NewInt(p))
		want.Add(want, big.NewInt(w)).Div(want, big.NewInt(2*w))
		if got := share(Cents(a), p, w); int64(got) != want.Int64() {
			t.Fatalf("share(%d, %d, %d) is %d, not %v", a, p, w, int64(got), want)
		}
	}
}

func TestCheckQty(t *testing.T) {
	s := billTestShop()
	if err := s.Products["PEN"].checkQty(1500); err == nil || err.Error() != "PEN is sold by the unit" {
		t.Errorf("1.5 pens: %v", err)
	}
	if err := s.Products["PEN"].checkQty(3000); err != nil {
		t.Errorf("3 pens: %v", err)
	}
	if err := s.Products["PEAR"].checkQty(1500); err != nil {
		t.Errorf("1.5 kg: %v", err)
	}
}

func TestSetProduct(t *testing.T) {
	s := billTestShop()
	for _, c := range []struct {
		command SetProduct
		want    string
	}{
		{SetProduct{SKU: "APPLE", Name: "Apple", Price: 1, Kilo: true}, "APPLE is sold by the unit"},
		{SetProduct{SKU: "PEAR", Name: "P", Price: 1}, "PEAR is sold by the kilo"},
	} {
		if _, err := s.setProduct(c.command); err == nil || err.Error() != c.want {
			t.Errorf("%v: %v", c.command, err)
		}
	}
	if !reflect.DeepEqual(s, billTestShop()) {
		t.Error("an error changed the shop")
	}
	if out, err := s.setProduct(SetProduct{SKU: "APPLE", Name: "Apple", Price: 1}); out != "" || err != nil {
		t.Errorf("%q, %v", out, err)
	}
	if p := s.Products["APPLE"]; p.Name != "Apple" || p.Price != 1 || p.Tax != 0 || len(p.Bulk) != 2 {
		t.Errorf("%+v", p)
	}
}

func TestPutBulk(t *testing.T) {
	var p Product
	for _, b := range []Bulk{{20000, 3}, {5000, 5}, {10000, 4}, {5000, 6}} {
		p.putBulk(b)
	}
	if want := []Bulk{{5000, 6}, {10000, 4}, {20000, 3}}; !reflect.DeepEqual(p.Bulk, want) {
		t.Errorf("%v, not %v", p.Bulk, want)
	}
}

func TestNewOrder(t *testing.T) {
	s := billTestShop()
	for _, want := range []string{"order 1\n", "order 2\n"} {
		if out, err := s.newOrder(NewOrder{Customer: "Ana Paz"}); out != want || err != nil {
			t.Errorf("%q, %v", out, err)
		}
	}
	if len(s.Customers) != 1 || s.Customers["Ana Paz"].Name != "Ana Paz" || s.Orders[1].State != Draft {
		t.Errorf("%+v", s)
	}
}

func TestBill(t *testing.T) {
	apple := Terms{Name: "Red apple", Price: 125, Tax: 10}
	pen := Terms{Name: "Blue pen", Price: 200, Tax: 21}
	for _, c := range []struct {
		name     string
		discount Discount
		want     Bill
	}{
		{"percent", Discount{Percent: 10}, Bill{
			Lines:    []BillLine{{pen, 200, 180, 38}, {apple, 1500, 1350, 135}},
			Discount: 170, Net: 1530, Taxes: []TaxSum{{10, 135}, {21, 38}}, Total: 1703}},
		{"percent for one", Discount{Percent: 100, SKUs: []string{"PEN"}}, Bill{
			Lines:    []BillLine{{pen, 200, 0, 0}, {apple, 1500, 1500, 150}},
			Discount: 200, Net: 1500, Taxes: []TaxSum{{10, 150}, {21, 0}}, Total: 1650}},
		{"amount", Discount{Amount: 300}, Bill{
			Lines:    []BillLine{{pen, 200, 0, 0}, {apple, 1500, 1400, 140}},
			Discount: 300, Net: 1400, Taxes: []TaxSum{{10, 140}, {21, 0}}, Total: 1540}},
		{"amount over the cost", Discount{Amount: 300, SKUs: []string{"PEN"}}, Bill{
			Lines:    []BillLine{{pen, 200, 0, 0}, {apple, 1500, 1500, 150}},
			Discount: 200, Net: 1500, Taxes: []TaxSum{{10, 150}, {21, 0}}, Total: 1650}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := billTestShop()
			s.Codes["SPRING"] = c.discount
			o := &Order{Number: 1, State: Draft, Code: "SPRING", Lines: []*Line{{SKU: "PEN", Qty: 1000}, {SKU: "APPLE", Qty: 12000}}}
			if got := s.bill(o); !reflect.DeepEqual(got, c.want) {
				t.Errorf("a draft:\n%+v, not\n%+v", got, c.want)
			}
			s.fixTerms(o)
			o.State = Placed
			s.Codes["SPRING"] = Discount{Percent: 50}
			s.Products["PEN"].Price, s.Products["APPLE"].Bulk = 1, nil
			if got := s.bill(o); !reflect.DeepEqual(got, c.want) {
				t.Errorf("placed, and then the shop changes:\n%+v, not\n%+v", got, c.want)
			}
		})
	}
}

// The tax of each line is rounded, and then added; and 1.25 kg at 1.50 is 1.88.
func TestBillRounds(t *testing.T) {
	s := billTestShop()
	s.Products["PEAR"].Tax = 10
	s.Products["PEN"] = &Product{SKU: "PEN", Price: 5, Tax: 10}
	s.Products["CAP"] = &Product{SKU: "CAP", Price: 5, Tax: 10}
	b := s.bill(&Order{State: Draft, Lines: []*Line{{SKU: "PEN", Qty: 1000}, {SKU: "CAP", Qty: 1000}, {SKU: "PEAR", Qty: 1250}}})
	if b.Lines[2].Cost != 188 || b.Taxes[0].Sum != 1+1+19 || b.Total != 198+21 {
		t.Errorf("%+v", b)
	}
	if b := s.bill(&Order{State: Draft}); b.Total != 0 || b.Net != 0 || b.Lines != nil || b.Taxes != nil {
		t.Errorf("with no lines: %+v", b)
	}
}
