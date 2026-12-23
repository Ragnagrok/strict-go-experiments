package shop

import (
	"math/rand"
	"testing"
)

// stockTestShop has a warehouse for each quantity of APPLE.
func stockTestShop(apples ...Qty) *Shop {
	s := &Shop{}
	for i, q := range apples {
		s.Warehouses = append(s.Warehouses, &Warehouse{
			Name:    string(rune('A' + i)),
			Shelves: map[string]Shelf{"APPLE": {There: q}},
		})
	}
	return s
}

// stockTestWaits adds an order that waits for this many APPLE.
func stockTestWaits(s *Shop, q Qty) *Order {
	o := &Order{Number: len(s.Orders) + 1, State: Waiting, Lines: []*Line{{SKU: "APPLE", Qty: q}}}
	s.Orders, s.Waiting = append(s.Orders, o), append(s.Waiting, o)
	return o
}

func TestAddWarehouse(t *testing.T) {
	s := stockTestShop(0)
	if out, err := s.addWarehouse(AddWarehouse{Name: "SOUTH"}); out != "" || err != nil {
		t.Fatalf("got %q, %v", out, err)
	}
	s.Warehouses[1].stockChange("APPLE", 5, 2)
	if got := s.Warehouses[1].stockFree("APPLE"); got != 3 {
		t.Errorf("free: %d", got)
	}
	if _, err := s.addWarehouse(AddWarehouse{Name: "SOUTH"}); err == nil || err.Error() != "warehouse SOUTH exists" {
		t.Errorf("got %v", err)
	}
	if len(s.Warehouses) != 2 {
		t.Errorf("%d warehouses", len(s.Warehouses))
	}
}

func TestReserve(t *testing.T) {
	for _, c := range []struct {
		name string
		free []Qty
		qty  Qty
		want []Qty
	}{
		{"whole in the first that has all", []Qty{2, 5, 9}, 5, []Qty{0, 5, 0}},
		{"in parts if none has all", []Qty{2, 0, 4, 4}, 5, []Qty{2, 0, 3, 0}},
		{"all that there is", []Qty{2, 4}, 6, []Qty{2, 4}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := stockTestShop(c.free...)
			l := &Line{SKU: "APPLE", Qty: c.qty}
			s.placeReserveLine(l)
			for i, w := range s.Warehouses {
				if l.Reserved[w] != c.want[i] || w.Shelves["APPLE"] != (Shelf{There: c.free[i], Reserved: c.want[i]}) {
					t.Errorf("%s: line %d, shelf %+v, want %d", w.Name, l.Reserved[w], w.Shelves["APPLE"], c.want[i])
				}
				if _, ok := l.Reserved[w]; ok && c.want[i] == 0 {
					t.Errorf("%s: a reservation of 0", w.Name)
				}
			}
		})
	}
}

func TestPlaceWaiting(t *testing.T) {
	s := stockTestShop(3, 3)
	first, second, third := stockTestWaits(s, 7), stockTestWaits(s, 5), stockTestWaits(s, 2)
	if got := s.placeWaiting(); got != "order 2 placed\n" {
		t.Errorf("got %q", got)
	}
	if first.State != Waiting || second.State != Placed || third.State != Waiting {
		t.Errorf("states: %s, %s, %s", first.State, second.State, third.State)
	}
	s.Warehouses[0].stockChange("APPLE", 9, 0)
	if got := s.placeWaiting(); got != "order 1 placed\norder 3 placed\n" || len(s.Waiting) != 0 {
		t.Errorf("got %q, and %d wait", got, len(s.Waiting))
	}
}

func TestShortIsTheFirstLine(t *testing.T) {
	s := stockTestShop(3)
	o := &Order{Lines: []*Line{{SKU: "APPLE", Qty: 3}, {SKU: "PEN", Qty: 1}, {SKU: "CUP", Qty: 1}}}
	if sku, short := s.placeShort(o); sku != "PEN" || !short {
		t.Errorf("got %q, %v", sku, short)
	}
}

func TestNothingOwed(t *testing.T) {
	s := &Shop{Orders: []*Order{{Customer: "Ana", State: Draft}, {Customer: "Ana", State: Cancelled}}}
	if got := s.accountOwed(&Customer{Name: "Ana"}); got != 0 {
		t.Errorf("owes %d", got)
	}
	if got := accountLine("Ana", 0); got != "Ana owes nothing\n" {
		t.Errorf("got %q", got)
	}
}

// Whatever comes and is asked for, the shelves and the lines agree, and nothing is reserved that there is not.
func TestReservationsAgree(t *testing.T) {
	for range 200 {
		s := stockTestShop(0, 0, 0)
		for range 30 {
			if rand.Intn(2) == 0 {
				s.Warehouses[rand.Intn(3)].stockChange("APPLE", Qty(1+rand.Intn(9)), 0)
			} else {
				stockTestWaits(s, Qty(1+rand.Intn(20)))
			}
			s.placeWaiting()
			reserved := map[*Warehouse]Qty{}
			for _, o := range s.Orders {
				var sum Qty
				for w, q := range o.Lines[0].Reserved {
					reserved[w] += q
					sum += q
				}
				if o.State == Placed && sum != o.Lines[0].Qty || o.State == Waiting && sum != 0 {
					t.Fatalf("order %d is %s with %d reserved, of %d", o.Number, o.State, sum, o.Lines[0].Qty)
				}
			}
			for _, w := range s.Warehouses {
				if shelf := w.Shelves["APPLE"]; shelf.Reserved != reserved[w] || shelf.Reserved > shelf.There {
					t.Fatalf("%s: %+v, and the lines have %d", w.Name, shelf, reserved[w])
				}
			}
		}
	}
}
