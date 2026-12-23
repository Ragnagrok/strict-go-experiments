package shop

import (
	"reflect"
	"slices"
	"testing"
)

func TestOrderStateSent(t *testing.T) {
	sent := Line{SKU: "PEN", Quantity: 1000, Sent: 1000}
	left := Line{SKU: "APPLE", Quantity: 3000, Sent: 1000, Reserved: map[string]Quantity{"SOUTH": 2000}}
	if got := orderStateSent([]Line{sent, left}); got != Sending {
		t.Errorf("with something left: %s", got)
	}
	if got := orderStateSent([]Line{sent, sent}); got != Shipped {
		t.Errorf("with nothing left: %s", got)
	}
}

func TestOrderOnlySent(t *testing.T) {
	lines := []Line{
		{SKU: "APPLE", Quantity: 12000, Price: 125, Tax: 10, Sent: 4000},
		{SKU: "PEN", Quantity: 1000, Price: 200},
		{SKU: "TEA", Quantity: 2000, Price: 300, Sent: 2000},
	}
	before := slices.Clone(lines)
	want := []Line{
		{SKU: "APPLE", Quantity: 4000, Price: 125, Tax: 10, Sent: 4000},
		{SKU: "TEA", Quantity: 2000, Price: 300, Sent: 2000},
	}
	if got := orderOnlySent(lines); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(lines, before) {
		t.Errorf("it changed what it received: %+v", lines)
	}
}

func TestOrderWithout(t *testing.T) {
	numbers := []int{3, 1, 2}
	if got := orderWithout(numbers, 1); !slices.Equal(got, []int{3, 2}) {
		t.Errorf("got %v", got)
	}
	if !slices.Equal(numbers, []int{3, 1, 2}) {
		t.Errorf("it changed what it received: %v", numbers)
	}
}

func TestOrderScriptSplit(t *testing.T) {
	input, want := scriptSplit("\n> order Ana\norder 1\n>\n>   stock\n> show 1\norder 1 Ana: draft\ntotal 0.00\n")
	if input != "order Ana\n\n  stock\nshow 1\n" || want != "order 1\norder 1 Ana: draft\ntotal 0.00\n" {
		t.Errorf("input %q, want %q", input, want)
	}
}
