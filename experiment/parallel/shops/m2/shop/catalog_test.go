package shop

import (
	"maps"
	"testing"
)

// stockShop has APPLE by the kilo and PEN by the unit, and the warehouses MAIN, SOUTH and EAST.
func stockShop(t *testing.T) *Shop {
	t.Helper()
	s := New()
	for _, c := range []SetProduct{{SKU: "APPLE", Name: "Apple", Price: 150, Kg: true}, {SKU: "PEN", Name: "Pen", Price: 200, Tax: 21}} {
		_, err := s.setProduct(c)
		wantStockError(t, err, "")
	}
	for _, w := range []string{"SOUTH", "EAST"} {
		_, err := s.addWarehouse(AddWarehouse{w})
		wantStockError(t, err, "")
	}
	return s
}

func wantStockError(t *testing.T, err error, want string) {
	t.Helper()
	got := ""
	if err != nil {
		got = err.Error()
	}
	if got != want {
		t.Errorf("error %q, want %q", got, want)
	}
}

func TestCatalogProduct(t *testing.T) {
	s := stockShop(t)
	_, err := s.setBulk(SetBulk{"PEN", 10 * one, 100})
	wantStockError(t, err, "")
	_, err = s.setProduct(SetProduct{SKU: "PEN", Name: "No", Price: 1, Kg: true})
	wantStockError(t, err, "PEN is sold by the unit")
	_, err = s.setProduct(SetProduct{SKU: "APPLE", Name: "No", Price: 1})
	wantStockError(t, err, "APPLE is sold by the kilo")
	if p := s.products["PEN"]; p.name != "Pen" || p.price != 200 || p.tax != 21 || p.kg {
		t.Errorf("an error changed it: %+v", p)
	}
	_, err = s.setProduct(SetProduct{SKU: "PEN", Name: "Blue pen", Price: 300})
	wantStockError(t, err, "")
	if p := s.products["PEN"]; p.name != "Blue pen" || p.price != 300 || p.tax != 0 || p.bulk[10*one] != 100 {
		t.Errorf("got %+v", p)
	}
}

func TestCatalogErrors(t *testing.T) {
	s := stockShop(t)
	_, err := s.setBulk(SetBulk{"NUT", 1500, 1})
	wantStockError(t, err, "no product NUT")
	_, err = s.setBulk(SetBulk{"PEN", 1500, 1})
	wantStockError(t, err, "PEN is sold by the unit")
	_, err = s.setBulk(SetBulk{"APPLE", 1500, 1})
	wantStockError(t, err, "")
	_, err = s.setCode(SetCode{"X", discount{percent: 5, skus: []string{"PEN", "NUT", "FIG"}}})
	wantStockError(t, err, "no product NUT")
	if len(s.codes) != 0 {
		t.Error("an error made the code")
	}
	_, err = s.setCode(SetCode{"X", discount{percent: 5, skus: []string{"PEN"}}})
	wantStockError(t, err, "")
	if s.codes["X"].percent != 5 {
		t.Errorf("got %+v", s.codes["X"])
	}
}

func TestStockWarehouseAndReceiveErrors(t *testing.T) {
	s := stockShop(t)
	for _, w := range []string{"MAIN", "SOUTH"} {
		_, err := s.addWarehouse(AddWarehouse{w})
		wantStockError(t, err, "warehouse "+w+" exists")
	}
	_, err := s.receive(Receive{"NUT", 1500, "WEST"})
	wantStockError(t, err, "no product NUT")
	_, err = s.receive(Receive{"PEN", 1500, "WEST"})
	wantStockError(t, err, "no warehouse WEST")
	_, err = s.receive(Receive{"PEN", 1500, "MAIN"})
	wantStockError(t, err, "PEN is sold by the unit")
	if s.free("PEN") != 0 {
		t.Error("an error changed the stock")
	}
}

func TestStockMove(t *testing.T) {
	s := stockShop(t)
	s.change("PEN", "SOUTH", 5*one, 2*one)
	for _, c := range []struct {
		move Move
		want string
	}{
		{Move{"NUT", 1500, "WEST", "NORTH"}, "no product NUT"},
		{Move{"PEN", 1500, "WEST", "NORTH"}, "no warehouse WEST"},
		{Move{"PEN", 1500, "SOUTH", "NORTH"}, "no warehouse NORTH"},
		{Move{"PEN", 9500, "SOUTH", "MAIN"}, "PEN is sold by the unit"},
		{Move{"PEN", 4 * one, "SOUTH", "MAIN"}, "not enough PEN in SOUTH"},
		{Move{"PEN", 4 * one, "SOUTH", "SOUTH"}, "not enough PEN in SOUTH"},
		{Move{"PEN", 3 * one, "SOUTH", "SOUTH"}, ""},
		{Move{"PEN", 3 * one, "SOUTH", "MAIN"}, ""},
	} {
		_, err := s.move(c.move)
		wantStockError(t, err, c.want)
	}
	if got := s.warehouses[1].stock["PEN"]; got != (stock{2 * one, 2 * one}) {
		t.Errorf("SOUTH has %+v", got)
	}
	if got := s.warehouses[0].stock["PEN"]; got != (stock{3 * one, 0}) {
		t.Errorf("MAIN has %+v", got)
	}
}

func TestStockReserve(t *testing.T) {
	for _, c := range []struct {
		name string
		q    Qty
		want map[string]Qty
	}{
		{"whole in the first that has it", 2500, map[string]Qty{"SOUTH": 2500}},
		{"whole in a later one", 4000, map[string]Qty{"EAST": 4000}},
		{"what each has", 6000, map[string]Qty{"MAIN": 1000, "SOUTH": 3000, "EAST": 2000}},
		{"all", 8000, map[string]Qty{"MAIN": 1000, "SOUTH": 3000, "EAST": 4000}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := stockShop(t)
			s.change("APPLE", "MAIN", 2000, 1000)
			s.change("APPLE", "SOUTH", 3000, 0)
			s.change("APPLE", "EAST", 4000, 0)
			if got := s.reserve("APPLE", c.q); !maps.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
			if got := s.free("APPLE"); got != 8000-c.q {
				t.Errorf("%d are free", got)
			}
		})
	}
}

func TestCustomersPayAndLimit(t *testing.T) {
	s := New()
	_, err := s.pay(Pay{"Ana", 1})
	wantStockError(t, err, "no customer Ana")
	_, err = s.balance(Balance{"Ana"})
	wantStockError(t, err, "no customer Ana")
	_, err = s.setLimit(SetLimit{"Ana", true, 1})
	wantStockError(t, err, "no customer Ana")

	// Neither a draft nor a cancelled order is owed.
	s.customers["Ana"] = &customer{orders: []*order{{number: 1, state: draft}, {number: 2, state: cancelled}}}
	if got, _ := s.balance(Balance{"Ana"}); got != "Ana owes nothing\n" {
		t.Errorf("got %q", got)
	}
	_, err = s.setLimit(SetLimit{"Ana", true, 0})
	wantStockError(t, err, "")
	if a := s.customers["Ana"]; !a.limited || a.limit != 0 {
		t.Errorf("got %+v", a)
	}
	_, err = s.setLimit(SetLimit{Customer: "Ana"})
	wantStockError(t, err, "")
	if s.customers["Ana"].limited {
		t.Error("still limited")
	}
	for range 2 {
		_, err = s.pay(Pay{"Ana", 150})
		wantStockError(t, err, "")
	}
	if got := s.owes("Ana"); got != -300 {
		t.Errorf("owes %d", got)
	}
}
