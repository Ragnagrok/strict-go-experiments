package shop

import (
	"reflect"
	"testing"
)

// shipTestShop has the order 1, Placed: 6 APPLE, 4 in MAIN and 2 in SOUTH, and 1 PEN in MAIN.
func shipTestShop() (s *Shop, main, south *Warehouse) {
	main = &Warehouse{Name: Main, Shelves: map[string]Shelf{"APPLE": {There: 5000, Reserved: 4000}, "PEN": {There: 1000, Reserved: 1000}}}
	south = &Warehouse{Name: "SOUTH", Shelves: map[string]Shelf{"APPLE": {There: 9000, Reserved: 3000}}}
	return &Shop{
		Products: map[string]*Product{
			"APPLE": {SKU: "APPLE", Name: "Red apple", Price: 150, Kilo: true},
			"PEN":   {SKU: "PEN", Name: "Blue pen", Price: 200},
		},
		Warehouses: []*Warehouse{main, south},
		Customers:  map[string]*Customer{"Ana": {Name: "Ana"}},
		Orders: []*Order{{Number: 1, Customer: "Ana", State: Placed, Lines: []*Line{
			{SKU: "APPLE", Qty: 6000, Terms: Terms{Name: "Red apple", Price: 150}, Reserved: map[*Warehouse]Qty{main: 4000, south: 2000}},
			{SKU: "PEN", Qty: 1000, Terms: Terms{Name: "Blue pen", Price: 200}, Reserved: map[*Warehouse]Qty{main: 1000}},
		}}},
	}, main, south
}

func TestFind(t *testing.T) {
	s, _, south := shipTestShop()
	if p, err := s.findProduct("PEN"); err != nil || p != s.Products["PEN"] {
		t.Errorf("product: %v, %v", p, err)
	}
	if w, err := s.findWarehouse("SOUTH"); err != nil || w != south {
		t.Errorf("warehouse: %v, %v", w, err)
	}
	if o, err := s.findOrder(1); err != nil || o != s.Orders[0] {
		t.Errorf("order: %v, %v", o, err)
	}
	if c, err := s.findCustomer("Ana"); err != nil || c != s.Customers["Ana"] {
		t.Errorf("customer: %v, %v", c, err)
	}
	if o := s.Orders[0]; o.line("PEN") != o.Lines[1] || o.line("PEAR") != nil {
		t.Error("line")
	}
}

func TestErrors(t *testing.T) {
	in := func(state State, do func(*Shop) (string, error)) func(*Shop) (string, error) {
		return func(s *Shop) (string, error) {
			s.Orders[0].State = state
			return do(s)
		}
	}
	ship := func(c Ship) func(*Shop) (string, error) {
		return func(s *Shop) (string, error) { return s.ship(c) }
	}
	cancel := func(n int) func(*Shop) (string, error) {
		return func(s *Shop) (string, error) { return s.cancel(Cancel{n}) }
	}
	giveBack := func(c Return) func(*Shop) (string, error) {
		return func(s *Shop) (string, error) { return s.returnGoods(c) }
	}
	for _, c := range []struct {
		want string
		do   func(*Shop) (string, error)
	}{
		{"no product PEAR", func(s *Shop) (string, error) { _, err := s.findProduct("PEAR"); return "", err }},
		{"no customer Bo", func(s *Shop) (string, error) { _, err := s.findCustomer("Bo"); return "", err }},
		{"no order 2", func(s *Shop) (string, error) { return s.showOrder(ShowOrder{2}) }},
		{"no order 2", ship(Ship{2, "WEST"})},
		{"no warehouse WEST", in(Draft, ship(Ship{1, "WEST"}))},
		{"order 1 is waiting", in(Waiting, ship(Ship{1, "SOUTH"}))},
		{"order 1 is shipped", in(Shipped, ship(Ship{1, ""}))},
		{"order 1 has nothing in SOUTH", func(s *Shop) (string, error) {
			s.Warehouses[1] = &Warehouse{Name: "SOUTH", Shelves: map[string]Shelf{}}
			return s.ship(Ship{1, "SOUTH"})
		}},
		{"no order 2", cancel(2)},
		{"order 1 is shipped", in(Shipped, cancel(1))},
		{"order 1 is cancelled", in(Cancelled, cancel(1))},
		{"order 1 has returns", func(s *Shop) (string, error) {
			s.Orders[0].State, s.Orders[0].Lines[0].Returned = Sending, 1000
			return s.cancel(Cancel{1})
		}},
		{"no order 2", giveBack(Return{2, "PEAR", 1000, "WEST"})},
		{"no warehouse WEST", giveBack(Return{1, "PEAR", 1000, "WEST"})},
		{"order 1 is placed", giveBack(Return{1, "PEAR", 1000, Main})},
		{"order 1 has no PEAR", in(Sending, giveBack(Return{1, "PEAR", 1000, Main}))},
	} {
		s, _, _ := shipTestShop()
		if got, err := c.do(s); got != "" || err == nil || err.Error() != c.want {
			t.Errorf("got %q, %v; want the error %q", got, err, c.want)
		}
	}
}

func TestShipFrom(t *testing.T) {
	s, main, south := shipTestShop()
	o := s.Orders[0]
	o.shipFrom([]*Warehouse{south})
	if o.State != Sending || south.Shelves["APPLE"] != (Shelf{There: 7000, Reserved: 1000}) || o.Lines[0].Sent != 2000 {
		t.Errorf("one: %s, %v, %v", o.State, south.Shelves, o.Lines[0])
	}
	o.shipFrom(s.Warehouses)
	if o.State != Shipped || main.Shelves["APPLE"] != (Shelf{There: 1000}) || main.Shelves["PEN"] != (Shelf{}) {
		t.Errorf("all: %s, %v", o.State, main.Shelves)
	}
	want := []Parcel{{"SOUTH", []Item{{"APPLE", 2000}}}, {Main, []Item{{"APPLE", 4000}, {"PEN", 1000}}}}
	if !reflect.DeepEqual(o.Parcels, want) {
		t.Errorf("parcels: %v", o.Parcels)
	}
}

func TestCancel(t *testing.T) {
	s, main, south := shipTestShop()
	o := s.Orders[0]
	if got, err := s.cancel(Cancel{1}); got != "" || err != nil {
		t.Fatal(got, err)
	}
	if o.State != Cancelled || len(o.Lines) != 2 || main.Shelves["APPLE"] != (Shelf{There: 5000}) ||
		south.Shelves["APPLE"] != (Shelf{There: 9000, Reserved: 1000}) {
		t.Errorf("placed: %v, %v, %v", o, main, south)
	}

	s, main, south = shipTestShop()
	o = s.Orders[0]
	o.shipFrom([]*Warehouse{south})
	if got, err := s.cancel(Cancel{1}); got != "" || err != nil {
		t.Fatal(got, err)
	}
	if o.State != Shipped || len(o.Lines) != 1 || o.Lines[0].Qty != 2000 || main.Shelves["APPLE"] != (Shelf{There: 5000}) ||
		main.Shelves["PEN"] != (Shelf{There: 1000}) {
		t.Errorf("sending: %v, %v", o, main)
	}

	s, _, _ = shipTestShop()
	o = s.Orders[0]
	other := &Order{Number: 2, State: Waiting}
	o.State, o.Lines[0].Reserved, o.Lines[1].Reserved = Waiting, nil, nil
	s.Waiting = []*Order{o, other}
	if got, err := s.cancel(Cancel{1}); got != "" || err != nil {
		t.Fatal(got, err)
	}
	if o.State != Cancelled || len(s.Waiting) != 1 || s.Waiting[0] != other {
		t.Errorf("waiting: %v, %v", o, s.Waiting)
	}
}
