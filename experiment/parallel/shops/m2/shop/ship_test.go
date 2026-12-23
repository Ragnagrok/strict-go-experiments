package shop

import (
	"reflect"
	"testing"
)

// shipOrder is a placed order with 6 APPLE, in two warehouses, and 1.25 kg of PEAR, in the second.
func shipOrder() *order {
	return &order{number: 1, customer: "Ana", state: placed, lines: []*line{
		{sku: "APPLE", qty: 6 * one, reserved: map[string]Qty{"MAIN": 2 * one, "SOUTH": 4 * one}},
		{sku: "PEAR", qty: 1250, terms: terms{kg: true}, reserved: map[string]Qty{"SOUTH": 1250}},
	}}
}

func TestShipFromEachWarehouse(t *testing.T) {
	o := shipOrder()
	if _, some := o.shipFrom("NORTH"); some || o.state != placed || len(o.parcels) != 0 {
		t.Fatalf("sent something from NORTH: %+v", o)
	}
	if _, some := o.shipFrom("MAIN"); !some || o.state != sending {
		t.Fatalf("after MAIN: %v, %s", some, o.state)
	}
	if _, some := o.shipFrom("MAIN"); some {
		t.Fatal("sent twice from MAIN")
	}
	if _, some := o.shipFrom("SOUTH"); !some || o.state != shipped {
		t.Fatalf("after SOUTH: %v, %s", some, o.state)
	}
	want := []parcel{
		{warehouse: "MAIN", items: []item{{sku: "APPLE", qty: 2 * one}}},
		{warehouse: "SOUTH", items: []item{{sku: "APPLE", qty: 4 * one}, {sku: "PEAR", qty: 1250, kg: true}}},
	}
	if !reflect.DeepEqual(o.parcels, want) {
		t.Errorf("got %+v, want %+v", o.parcels, want)
	}
	for _, l := range o.lines {
		if l.sent != l.qty || len(l.reserved) != 0 {
			t.Errorf("line %+v", l)
		}
	}
}

func TestCancelRestOfPlaced(t *testing.T) {
	o := shipOrder()
	o.cancelRest()
	if o.state != cancelled || len(o.lines) != 2 || o.lines[0].qty != 6*one || o.lines[0].reserved != nil {
		t.Errorf("got %+v", o)
	}
}

func TestCancelRestOfSending(t *testing.T) {
	o := shipOrder()
	o.shipFrom("MAIN")
	o.cancelRest()
	if o.state != shipped || len(o.lines) != 1 {
		t.Fatalf("got %+v", o)
	}
	if l := o.lines[0]; l.sku != "APPLE" || l.qty != 2*one || l.sent != 2*one || l.reserved != nil {
		t.Errorf("got %+v", l)
	}
}

func TestPlaceWaitingWithNone(t *testing.T) {
	if got := (&Shop{}).placeWaiting(); got != "" {
		t.Errorf("says %q", got)
	}
}
