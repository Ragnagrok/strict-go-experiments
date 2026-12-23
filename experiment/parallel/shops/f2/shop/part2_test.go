package shop

import (
	"maps"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

// stockShop is made anew each time, so that a test can see if a command changed the one it got.
func stockShop() Shop {
	return Shop{
		Products: map[string]Product{
			"APPLE": {Name: "Red apple", Price: 150, Tax: 10, Kilo: true, Bulk: []Bulk{{From: 2 * one, Price: 140}, {From: 9 * one, Price: 100}}},
			"PEN":   {Name: "Blue pen", Price: 200},
		},
		Warehouses: []string{"MAIN", "SOUTH", "EAST"},
		Stock: Stock{
			{"APPLE", "MAIN"}:  {There: 6 * one, Reserved: 2 * one},
			{"APPLE", "SOUTH"}: {There: 2750},
			{"PEN", "SOUTH"}:   {There: 5 * one},
		},
		Codes:    map[string]Code{"SPRING": {Name: "SPRING", Percent: 10}},
		Accounts: map[string]Account{"Ana Paz": {}, "Bo": {Paid: 200}},
	}
}

func TestStockCommands(t *testing.T) {
	for _, c := range []struct {
		name    string
		command Command
		change  func(s *Shop) // what is another after it
		err     string
	}{
		{"new product", SetProduct{SKU: "INK", Name: "Ink", Price: 5, Tax: 21}, func(s *Shop) {
			s.Products["INK"] = Product{Name: "Ink", Price: 5, Tax: 21}
		}, ""},
		{"product again keeps bulk, not tax", SetProduct{SKU: "APPLE", Name: "Apple", Price: 7, Kilo: true}, func(s *Shop) {
			s.Products["APPLE"] = Product{Name: "Apple", Price: 7, Kilo: true, Bulk: s.Products["APPLE"].Bulk}
		}, ""},
		{"product was by the kilo", SetProduct{SKU: "APPLE", Name: "Apple", Price: 7}, nil, "APPLE is sold by the kilo"},
		{"product was by the unit", SetProduct{SKU: "PEN", Name: "Pen", Price: 7, Kilo: true}, nil, "PEN is sold by the unit"},
		{"bulk between", SetBulk{"APPLE", 2500, 120}, func(s *Shop) {
			p := s.Products["APPLE"]
			p.Bulk = []Bulk{{2 * one, 140}, {2500, 120}, {9 * one, 100}}
			s.Products["APPLE"] = p
		}, ""},
		{"bulk again", SetBulk{"APPLE", 2 * one, 120}, func(s *Shop) {
			p := s.Products["APPLE"]
			p.Bulk = []Bulk{{2 * one, 120}, {9 * one, 100}}
			s.Products["APPLE"] = p
		}, ""},
		{"bulk first of all", SetBulk{"PEN", 3 * one, 120}, func(s *Shop) {
			p := s.Products["PEN"]
			p.Bulk = []Bulk{{3 * one, 120}}
			s.Products["PEN"] = p
		}, ""},
		{"bulk of nothing", SetBulk{"INK", 2500, 120}, nil, "no product INK"},
		{"bulk of a part", SetBulk{"PEN", 2500, 120}, nil, "PEN is sold by the unit"},
		{"code", SetCode{Code{Name: "SPRING", Amount: 100, SKUs: []string{"PEN"}}}, func(s *Shop) {
			s.Codes["SPRING"] = Code{Name: "SPRING", Amount: 100, SKUs: []string{"PEN"}}
		}, ""},
		{"code of nothing", SetCode{Code{Name: "A", Percent: 1, SKUs: []string{"PEN", "INK", "CAP"}}}, nil, "no product INK"},
		{"warehouse", NewWarehouse{"WEST"}, func(s *Shop) { s.Warehouses = append(s.Warehouses, "WEST") }, ""},
		{"warehouse again", NewWarehouse{"MAIN"}, nil, "warehouse MAIN exists"},
		{"receive of nothing", Receive{"INK", 500, "WEST"}, nil, "no product INK"},
		{"receive nowhere", Receive{"PEN", 500, "WEST"}, nil, "no warehouse WEST"},
		{"receive a part", Receive{"PEN", 500, "MAIN"}, nil, "PEN is sold by the unit"},
		{"move all that is free", Move{"APPLE", 4 * one, "MAIN", "SOUTH"}, func(s *Shop) {
			s.Stock[Spot{"APPLE", "MAIN"}] = Level{There: 2 * one, Reserved: 2 * one}
			s.Stock[Spot{"APPLE", "SOUTH"}] = Level{There: 6750}
		}, ""},
		{"move to the same", Move{"APPLE", 4 * one, "MAIN", "MAIN"}, func(*Shop) {}, ""},
		{"move too many to the same", Move{"APPLE", 4001, "MAIN", "MAIN"}, nil, "not enough APPLE in MAIN"},
		{"move what is reserved", Move{"APPLE", 4001, "MAIN", "SOUTH"}, nil, "not enough APPLE in MAIN"},
		{"move of nothing", Move{"INK", 500, "WEST", "NORTH"}, nil, "no product INK"},
		{"move from nowhere", Move{"PEN", 500, "WEST", "NORTH"}, nil, "no warehouse WEST"},
		{"move to nowhere", Move{"PEN", 500, "MAIN", "NORTH"}, nil, "no warehouse NORTH"},
		{"move a part", Move{"PEN", 99500, "MAIN", "SOUTH"}, nil, "PEN is sold by the unit"},
		{"pay", Pay{"Bo", 50}, func(s *Shop) { s.Accounts["Bo"] = Account{Paid: 250} }, ""},
		{"pay of nobody", Pay{"Cy", 50}, nil, "no customer Cy"},
		{"limit of 0", SetLimit{Customer: "Bo", Limited: true}, func(s *Shop) { s.Accounts["Bo"] = Account{Paid: 200, Limited: true} }, ""},
		{"limit of nobody", SetLimit{Customer: "Cy"}, nil, "no customer Cy"},
		{"balance of nobody", Balance{"Cy"}, nil, "no customer Cy"},
	} {
		t.Run(c.name, func(t *testing.T) {
			before, want := stockShop(), stockShop()
			if c.change != nil {
				c.change(&want)
			}
			after, text, err := c.command.do(before)
			said := ""
			if err != nil {
				said = err.Error()
			}
			if said != c.err || text != "" {
				t.Errorf("says %q, error %q; want error %q", text, said, c.err)
			}
			if !reflect.DeepEqual(after, want) {
				t.Errorf("got  %v\nwant %v", after, want)
			}
			if !reflect.DeepEqual(before, stockShop()) {
				t.Errorf("changed what it received: %v", before)
			}
		})
	}
}

func TestStockOwes(t *testing.T) {
	s := stockShop()
	s.Orders = []Order{{Number: 1, Customer: "Bo", State: Draft}, {Number: 2, Customer: "Bo", State: Cancelled}}
	if got := s.owes("Bo"); got != -200 {
		t.Errorf("Bo owes %d", int64(got))
	}
	if _, text, err := (Balance{"Ana Paz"}).do(s); text != "Ana Paz owes nothing\n" || err != nil {
		t.Errorf("says %q, %v", text, err)
	}
}

func TestStockReserve(t *testing.T) {
	at := func(sku, w string, q Qty) Reservation { return Reservation{Spot{sku, w}, q} }
	for _, c := range []struct {
		name  string
		lines []Line
		want  []Reservation
		short string
	}{
		{"whole in the first", []Line{{SKU: "APPLE", Qty: 2 * one}}, []Reservation{at("APPLE", "MAIN", 2*one)}, ""},
		{"whole in a later one", []Line{{SKU: "PEN", Qty: 5 * one}}, []Reservation{at("PEN", "SOUTH", 5*one)}, ""},
		{"in parts", []Line{{SKU: "PEN", Qty: one}, {SKU: "APPLE", Qty: 5 * one}},
			[]Reservation{at("PEN", "SOUTH", one), at("APPLE", "MAIN", 4*one), at("APPLE", "SOUTH", one)}, ""},
		{"short", []Line{{SKU: "PEN", Qty: one}, {SKU: "APPLE", Qty: 6751}, {SKU: "INK", Qty: one}}, nil, "APPLE"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := stockShop()
			after, got, short := s.Stock.reserve(s.Warehouses, c.lines)
			if short != c.short || !slices.Equal(got, c.want) {
				t.Errorf("got %v, short %q", got, short)
			}
			if short != "" && !maps.Equal(after, s.Stock) {
				t.Errorf("short, and the stock is %v", after)
			}
			if !reflect.DeepEqual(s, stockShop()) {
				t.Error("changed what it received")
			}
		})
	}
}

// Whatever is reserved can be released, which leaves all as it was, or sent, which takes just that.
func TestStockReserveRandom(t *testing.T) {
	warehouses := []string{"MAIN", "SOUTH", "EAST"}
	for range 2000 {
		k, free := Stock{}, map[string]Qty{}
		for _, sku := range []string{"A", "B"} {
			for _, w := range warehouses {
				there := Qty(rand.Intn(8))
				reserved := Qty(rand.Intn(int(there) + 1))
				k[Spot{sku, w}] = Level{there, reserved}
				free[sku] += there - reserved
			}
		}
		before := maps.Clone(k)
		lines := []Line{{SKU: "B", Qty: Qty(1 + rand.Intn(9))}, {SKU: "A", Qty: Qty(1 + rand.Intn(9))}}
		want := ""
		for _, l := range slices.Backward(lines) {
			if free[l.SKU] < l.Qty {
				want = l.SKU
			}
		}
		after, rs, short := k.reserve(warehouses, lines)
		if short != want {
			t.Fatalf("%v of %v: short %q, want %q", lines, k, short, want)
		}
		if !maps.Equal(after.release(rs), k) {
			t.Fatalf("%v of %v: release of %v", lines, k, rs)
		}
		sent, taken := after.send(rs), map[string]Qty{}
		for at, level := range sent {
			if level.Reserved != k[at].Reserved || level.There < level.Reserved {
				t.Fatalf("%v of %v: sent %v", lines, k, sent)
			}
			taken[at.SKU] += k[at].There - level.There
		}
		for _, l := range lines {
			if short == "" && taken[l.SKU] != l.Qty {
				t.Fatalf("%v of %v: sent %v", lines, k, sent)
			}
		}
		if !maps.Equal(k, before) {
			t.Fatal("changed what it received")
		}
	}
}
