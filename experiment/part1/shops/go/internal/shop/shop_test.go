package shop

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// TestInvariants does things at random, and checks after each that the parts of
// the shop agree with one another.
func TestInvariants(t *testing.T) {
	for seed := range uint64(50) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 0))
			s := newTestShop(t)
			for range 400 {
				doSomething(s, r)
				checkInvariants(t, s)
				if t.Failed() {
					return
				}
			}
		})
	}
}

var (
	testSKUs       = []SKU{"A", "B", "C"}
	testWarehouses = []WarehouseName{Main, "SOUTH", "EAST"}
	testCustomers  = []string{"Ana", "Bo"}
)

func newTestShop(t *testing.T) *Shop {
	t.Helper()
	s := New()
	for i, sku := range testSKUs {
		if err := s.SetProduct(sku, "x", Money(33*(i+1)), Percent(7*i), Kilo); err != nil {
			t.Fatal(err)
		}
	}
	for _, w := range testWarehouses[1:] {
		if err := s.AddWarehouse(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetCode("TEN", Percent(10), testSKUs[:2]); err != nil {
		t.Fatal(err)
	}
	return s
}

// doSomething may well fail, as when the order is not in the right state.
func doSomething(s *Shop, r *rand.Rand) {
	sku := testSKUs[r.IntN(len(testSKUs))]
	w := testWarehouses[r.IntN(len(testWarehouses))]
	n := OrderNumber(len(s.orders) - r.IntN(5))
	qty := Qty(1 + r.IntN(5000))
	switch r.IntN(10) {
	case 0:
		n = s.NewOrder(testCustomers[r.IntN(len(testCustomers))])
		_ = s.UseCode(n, "TEN")
	case 1, 2:
		_ = s.Add(n, sku, qty)
	case 3, 4:
		_, _ = s.Place(n)
	case 5:
		_, _ = s.Receive(sku, qty, w)
	case 6:
		_, _ = s.ShipFrom(n, w)
	case 7:
		_, _, _ = s.Return(n, sku, qty/4+1, w)
	case 8:
		_, _ = s.Cancel(n)
	case 9:
		_ = s.Move(sku, qty, w, testWarehouses[r.IntN(len(testWarehouses))])
	}
}

func checkInvariants(t *testing.T, s *Shop) {
	t.Helper()
	type place struct {
		sku SKU
		w   WarehouseName
	}
	reserved := map[place]Qty{}
	for _, o := range s.orders {
		if (o.fixed == nil) != (o.state == Draft) {
			t.Errorf("order %d is %s, and its terms are %v", o.number, o.state, o.fixed)
		}
		if slices.Contains(s.waiting, o) != (o.state == Waiting) {
			t.Errorf("order %d is %s, but the queue does not agree", o.number, o.state)
		}
		if o.state == Waiting && o.lacking() == nil {
			t.Errorf("order %d waits, and there is enough for it", o.number)
		}
		for i, l := range o.lines {
			var toSend Qty
			for w, qty := range l.reserved {
				reserved[place{l.product.sku, w}] += qty
				toSend += qty
			}
			if o.canShip() || o.state == Shipped {
				if l.sent+toSend != l.qty {
					t.Errorf("order %d: %s sent and %s to send of %s", o.number, l.sent, toSend, l.qty)
				}
			} else if l.sent+toSend != 0 {
				t.Errorf("order %d is %s and has something sent or to send", o.number, o.state)
			}
			if o.state == Shipped && toSend != 0 {
				t.Errorf("order %d is shipped, with %s to send", o.number, toSend)
			}
			if l.returned > l.sent {
				t.Errorf("order %d: %s returned of %s", o.number, l.returned, l.sent)
			}
			if l.returned == l.qty && l.refunded != o.fixed.bill(o.lines).Lines[i].paid() {
				t.Errorf("order %d: all of %s is back, but not all it cost", o.number, l.product.sku)
			}
		}
	}
	for sku, p := range s.products {
		for _, w := range s.warehouses {
			l := p.levels[w]
			if l.Reserved != reserved[place{sku, w}] {
				t.Errorf("%s in %s: %s reserved, and %s in the orders", sku, w, l.Reserved, reserved[place{sku, w}])
			}
			if l.Reserved < 0 || l.free() < 0 {
				t.Errorf("%s in %s: %+v", sku, w, l)
			}
		}
	}
}
