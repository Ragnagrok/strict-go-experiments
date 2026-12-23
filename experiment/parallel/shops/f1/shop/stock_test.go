package shop

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

// stockShop has APPLE by the kilo and PEN by the unit, in MAIN, SOUTH and NORTH, and an order of each state.
func stockShop() Shop {
	s := newShop()
	s.Products["APPLE"] = Product{Name: "Apple", Price: 150, Tax: 10, Kilo: true, Bulk: []Bulk{{From: 5000, Price: 120}}}
	s.Products["PEN"] = Product{Name: "Pen", Price: 200}
	s.Codes["SPRING"] = Code{Name: "SPRING", Percent: 10}
	s.Warehouses = []string{Main, "SOUTH", "NORTH"}
	s.Stock[Location{"APPLE", Main}] = Held{There: 6000, Reserved: 2000}
	s.Stock[Location{"APPLE", "SOUTH"}] = Held{There: 2750}
	s.Stock[Location{"APPLE", "NORTH"}] = Held{There: 5000}
	s.Stock[Location{"PEN", "SOUTH"}] = Held{There: 3000}
	s.Orders = []Order{
		{Customer: "Ana", State: Draft, Lines: []Line{{SKU: "PEN", Quantity: 1000}, {SKU: "APPLE", Quantity: 500, Kilo: true}}},
		{Customer: "Bo", State: Placed, Lines: []Line{{SKU: "APPLE", Quantity: 2000, Kilo: true, Reserved: map[string]Quantity{Main: 2000}}}},
	}
	return s
}

func findText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// catalogueDo calls the function of a command of this part.
func catalogueDo(s Shop, c Command) (Shop, error) {
	switch c := c.(type) {
	case AddProduct:
		return addProduct(s, c)
	case AddBulk:
		return addBulk(s, c)
	case AddCode:
		return addCode(s, c)
	case AddWarehouse:
		return addWarehouse(s, c)
	case Receive:
		return receive(s, c)
	case Move:
		return move(s, c)
	case NewOrder:
		after, _ := newOrder(s, c)
		return after, nil
	case AddLine:
		return addLine(s, c)
	case RemoveLine:
		return removeLine(s, c)
	case UseCode:
		return useCode(s, c)
	default:
		panic(fmt.Sprintf("not of this part: %T", c))
	}
}

func TestCatalogueErrors(t *testing.T) {
	for _, c := range []struct {
		command Command
		want    string
	}{
		{AddProduct{SKU: "APPLE", Name: "A", Price: 1}, "APPLE is sold by the kilo"},
		{AddProduct{SKU: "PEN", Name: "A", Price: 1, Kilo: true}, "PEN is sold by the unit"},
		{AddBulk{"NO", 1500, 1}, "no product NO"},
		{AddBulk{"PEN", 1500, 1}, "PEN is sold by the unit"},
		{AddCode{Code{Name: "X", Percent: 1, SKUs: []string{"PEN", "NO", "NEITHER"}}}, "no product NO"},
		{AddWarehouse{"SOUTH"}, "warehouse SOUTH exists"},
		{AddWarehouse{Main}, "warehouse MAIN exists"},
		{Receive{"NO", 1500, "WEST"}, "no product NO"},
		{Receive{"PEN", 1500, "WEST"}, "no warehouse WEST"},
		{Receive{"PEN", 1500, Main}, "PEN is sold by the unit"},
		{Move{"NO", 1500, "WEST", "EAST"}, "no product NO"},
		{Move{"PEN", 1500, "WEST", "EAST"}, "no warehouse WEST"},
		{Move{"PEN", 1500, Main, "EAST"}, "no warehouse EAST"},
		{Move{"PEN", 1500, Main, "SOUTH"}, "PEN is sold by the unit"},
		{Move{"PEN", 1000, Main, "SOUTH"}, "not enough PEN in MAIN"},
		{Move{"APPLE", 4001, Main, Main}, "not enough APPLE in MAIN"},
		{AddLine{0, "NO", 1500}, "no order 0"},
		{AddLine{3, "NO", 1500}, "no order 3"},
		{AddLine{2, "NO", 1500}, "no product NO"},
		{AddLine{2, "PEN", 1500}, "PEN is sold by the unit"},
		{AddLine{2, "PEN", 1000}, "order 2 is placed"},
		{RemoveLine{3, "NO"}, "no order 3"},
		{RemoveLine{2, "NO"}, "order 2 is placed"},
		{RemoveLine{1, "NO"}, "order 1 has no NO"},
		{UseCode{3, "NO"}, "no order 3"},
		{UseCode{2, "NO"}, "no code NO"},
		{UseCode{2, "SPRING"}, "order 2 is placed"},
		{UseCode{2, ""}, "order 2 is placed"},
	} {
		s := stockShop()
		after, err := catalogueDo(s, c.command)
		if findText(err) != c.want {
			t.Errorf("%T%v: %q, want %q", c.command, c.command, findText(err), c.want)
		}
		if !reflect.DeepEqual(after, stockShop()) || !reflect.DeepEqual(s, stockShop()) {
			t.Errorf("%T%v changes the shop", c.command, c.command)
		}
	}
}

func TestCatalogueChanges(t *testing.T) {
	at := func(sku, w string) Location { return Location{SKU: sku, Warehouse: w} }
	for _, c := range []struct {
		command Command
		want    func(s *Shop) // what it does to a shop of its own
	}{
		{AddProduct{SKU: "APPLE", Name: "Red", Price: 9, Kilo: true}, func(s *Shop) {
			s.Products["APPLE"] = Product{Name: "Red", Price: 9, Kilo: true, Bulk: []Bulk{{5000, 120}}}
		}},
		{AddProduct{SKU: "FIG", Name: "Fig", Price: 9, Tax: 21}, func(s *Shop) { s.Products["FIG"] = Product{Name: "Fig", Price: 9, Tax: 21} }},
		{AddBulk{"APPLE", 5000, 7}, func(s *Shop) { s.Products["APPLE"].Bulk[0].Price = 7 }},
		{AddBulk{"APPLE", 2500, 130}, func(s *Shop) {
			p := s.Products["APPLE"]
			p.Bulk = []Bulk{{2500, 130}, {5000, 120}}
			s.Products["APPLE"] = p
		}},
		{AddBulk{"APPLE", 9000, 90}, func(s *Shop) {
			p := s.Products["APPLE"]
			p.Bulk = []Bulk{{5000, 120}, {9000, 90}}
			s.Products["APPLE"] = p
		}},
		{AddCode{Code{Name: "SPRING", Amount: 5, SKUs: []string{"PEN"}}}, func(s *Shop) {
			s.Codes["SPRING"] = Code{Name: "SPRING", Amount: 5, SKUs: []string{"PEN"}}
		}},
		{AddWarehouse{"WEST"}, func(s *Shop) { s.Warehouses = append(s.Warehouses, "WEST") }},
		{Receive{"PEN", 2000, Main}, func(s *Shop) { s.Stock[at("PEN", Main)] = Held{There: 2000} }},
		{Move{"APPLE", 4000, Main, "SOUTH"}, func(s *Shop) {
			s.Stock[at("APPLE", Main)] = Held{There: 2000, Reserved: 2000}
			s.Stock[at("APPLE", "SOUTH")] = Held{There: 6750}
		}},
		{Move{"APPLE", 4000, Main, Main}, func(*Shop) {}},
		{NewOrder{"Cy"}, func(s *Shop) { s.Orders = append(s.Orders, Order{Customer: "Cy", State: Draft}) }},
		{AddLine{1, "APPLE", 250}, func(s *Shop) { s.Orders[0].Lines[1].Quantity = 750 }},
		{RemoveLine{1, "PEN"}, func(s *Shop) { s.Orders[0].Lines = s.Orders[0].Lines[1:] }},
		{UseCode{1, "SPRING"}, func(s *Shop) { s.Orders[0].Code = Code{Name: "SPRING"} }},
		{UseCode{1, ""}, func(*Shop) {}},
	} {
		s, want := stockShop(), stockShop()
		c.want(&want)
		after, err := catalogueDo(s, c.command)
		if err != nil || !reflect.DeepEqual(after, want) {
			t.Errorf("%T%v: %v\n got %v\nwant %v", c.command, c.command, err, after, want)
		}
		if !reflect.DeepEqual(s, stockShop()) {
			t.Errorf("%T%v changes the shop that it received", c.command, c.command)
		}
	}
}

func TestDraftNew(t *testing.T) {
	s, events := newOrder(newShop(), NewOrder{"Ana"})
	if !reflect.DeepEqual(events, []Event{OrderMade{1}}) {
		t.Errorf("says %v", events)
	}
	s, err := addLine(draftFig(t, s), AddLine{1, "FIG", 1500})
	if want := []Line{{SKU: "FIG", Quantity: 1500, Kilo: true}}; err != nil || !reflect.DeepEqual(s.Orders[0].Lines, want) {
		t.Errorf("%v, %v", s.Orders[0].Lines, err)
	}
}

func draftFig(t *testing.T, s Shop) Shop {
	t.Helper()
	s, err := addProduct(s, AddProduct{SKU: "FIG", Name: "Fig", Price: 1, Kilo: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestStockReserve(t *testing.T) {
	for _, c := range []struct {
		name    string
		lines   []Line
		want    []map[string]Quantity
		missing string
	}{
		{"whole in the first that has all", []Line{{SKU: "APPLE", Quantity: 4500}}, []map[string]Quantity{{"NORTH": 4500}}, ""},
		{"in parts", []Line{{SKU: "APPLE", Quantity: 7000}}, []map[string]Quantity{{Main: 4000, "SOUTH": 2750, "NORTH": 250}}, ""},
		{"all, and another", []Line{{SKU: "APPLE", Quantity: 11750}, {SKU: "PEN", Quantity: 3000}},
			[]map[string]Quantity{{Main: 4000, "SOUTH": 2750, "NORTH": 5000}, {"SOUTH": 3000}}, ""},
		{"the second is missing", []Line{{SKU: "APPLE", Quantity: 1000}, {SKU: "PEN", Quantity: 4000}}, nil, "PEN"},
		{"the first of two", []Line{{SKU: "APPLE", Quantity: 11751}, {SKU: "PEN", Quantity: 4000}}, nil, "APPLE"},
	} {
		s := stockShop()
		after, lines, missing := reserve(s, c.lines)
		if missing != c.missing {
			t.Errorf("%s: missing %q", c.name, missing)
		}
		for i, l := range lines {
			if c.missing == "" && !reflect.DeepEqual(l.Reserved, c.want[i]) || c.missing != "" && l.Reserved != nil {
				t.Errorf("%s: line %d is %v", c.name, i, l.Reserved)
			}
			if c.lines[i].Reserved != nil {
				t.Errorf("%s: changes the lines that it received", c.name)
			}
		}
		if c.missing != "" && !reflect.DeepEqual(after, stockShop()) || !reflect.DeepEqual(s, stockShop()) {
			t.Errorf("%s: changes the shop", c.name)
		}
	}
}

func TestStockSend(t *testing.T) {
	s, lines, _ := reserve(stockShop(), []Line{{SKU: "PEN", Quantity: 1000}, {SKU: "APPLE", Quantity: 7000, Kilo: true}})
	after, left, items := send(s, lines, "SOUTH")
	if want := []Item{{"PEN", 1000, false}, {"APPLE", 2750, true}}; !reflect.DeepEqual(items, want) {
		t.Errorf("left %v", items)
	}
	if left[0].Reserved != nil || left[0].Sent != 1000 || left[1].Sent != 2750 ||
		!reflect.DeepEqual(left[1].Reserved, map[string]Quantity{Main: 4000, "NORTH": 250}) {
		t.Errorf("lines %v", left)
	}
	if h := after.Stock[Location{"APPLE", "SOUTH"}]; h != (Held{}) {
		t.Errorf("in SOUTH %v", h)
	}
	if len(lines[1].Reserved) != 3 || s.Stock[Location{"APPLE", "SOUTH"}] != (Held{2750, 2750}) {
		t.Error("changes what it received")
	}
	if _, _, none := send(after, left, "SOUTH"); len(none) != 0 {
		t.Errorf("sends twice %v", none)
	}
	after, left = release(after, left)
	if left[1].Reserved != nil || left[1].Sent != 2750 || after.Stock[Location{"APPLE", Main}] != (Held{6000, 2000}) {
		t.Errorf("released %v %v", left, after.Stock)
	}
}

// Whatever is there, a line is reserved exactly when there is enough, never more than is free, and releasing it leaves all as it was.
func TestStockRandom(t *testing.T) {
	for range 2000 {
		s, free := stockShop(), Quantity(0)
		for _, w := range s.Warehouses {
			there := Quantity(rand.Intn(5))
			h := Held{There: there, Reserved: Quantity(rand.Intn(int(there) + 1))}
			s.Stock[Location{"APPLE", w}] = h
			free += h.There - h.Reserved
		}
		q := Quantity(1 + rand.Intn(12))
		after, lines, missing := reserve(s, []Line{{SKU: "APPLE", Quantity: q}})
		if (missing == "") != (q <= free) {
			t.Fatalf("%d of %d: missing %q", q, free, missing)
		}
		if missing != "" {
			continue
		}
		sum := Quantity(0)
		for w, part := range lines[0].Reserved {
			h := after.Stock[Location{"APPLE", w}]
			if part <= 0 || h.Reserved > h.There {
				t.Fatalf("%d reserved in %s, of %v", part, w, h)
			}
			sum += part
		}
		back, _ := release(after, lines)
		if sum != q || !reflect.DeepEqual(back, s) {
			t.Fatalf("%d of %d reserved; after releasing %v, before %v", sum, q, back.Stock, s.Stock)
		}
	}
}
