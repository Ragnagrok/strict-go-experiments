package shop

import (
	"reflect"
	"testing"
)

func deliveryReservation(sku, warehouse string, q Qty) Reservation {
	return Reservation{Spot: Spot{SKU: sku, Warehouse: warehouse}, Qty: q}
}

// deliveryOrder is placed, with APPLE in two warehouses, PEN in one and TEA in the other.
func deliveryOrder() Order {
	return Order{
		Number: 1, Customer: "Ana", State: Placed,
		Lines: []Line{
			{SKU: "APPLE", Qty: 6 * one, Price: 150},
			{SKU: "PEN", Qty: 1 * one, Price: 200},
			{SKU: "TEA", Qty: 1250, Price: 300, Kilo: true},
		},
		Reserved: []Reservation{
			deliveryReservation("APPLE", "MAIN", 2*one),
			deliveryReservation("APPLE", "SOUTH", 4*one),
			deliveryReservation("PEN", "MAIN", 1*one),
			deliveryReservation("TEA", "SOUTH", 1250),
		},
	}
}

func deliverySame(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %+v, want %+v", what, got, want)
	}
}

var (
	deliveryMain  = Parcel{From: "MAIN", Items: []Item{{"APPLE", 2 * one}, {"PEN", 1 * one}}}
	deliverySouth = Parcel{From: "SOUTH", Items: []Item{{"APPLE", 4 * one}, {"TEA", 1250}}}
)

func TestDeliverySendsAll(t *testing.T) {
	o := deliveryOrder()
	after, gone := o.deliverySend([]string{"MAIN", "NORTH", "SOUTH"})
	deliverySame(t, "parcels", after.Parcels, []Parcel{deliveryMain, deliverySouth})
	deliverySame(t, "state", after.State, Shipped)
	deliverySame(t, "left", len(after.Reserved), 0)
	deliverySame(t, "gone", len(gone), 4)
	deliverySame(t, "the order before", o, deliveryOrder())
}

func TestDeliverySendsInParts(t *testing.T) {
	o := deliveryOrder()
	first, gone := o.deliverySend([]string{"SOUTH"})
	deliverySame(t, "state", first.State, Sending)
	deliverySame(t, "gone", gone, []Reservation{o.Reserved[1], o.Reserved[3]})
	deliverySame(t, "left", first.Reserved, []Reservation{o.Reserved[0], o.Reserved[2]})
	deliverySame(t, "sent", first.deliverySent("APPLE"), 4*one)
	deliverySame(t, "not sent", first.deliverySent("PEN"), Qty(0))

	_, none := first.deliverySend([]string{"SOUTH"})
	deliverySame(t, "nothing there", len(none), 0)

	last, _ := first.deliverySend([]string{"MAIN", "SOUTH"})
	deliverySame(t, "state", last.State, Shipped)
	deliverySame(t, "parcels", last.Parcels, []Parcel{deliverySouth, deliveryMain})
	deliverySame(t, "sent", last.deliverySent("APPLE"), 6*one)
	deliverySame(t, "parcels before", first.Parcels, []Parcel{deliverySouth})
}

func TestDeliveryEnds(t *testing.T) {
	for _, state := range []State{Draft, Waiting, Placed} {
		o := deliveryOrder()
		o.State = state
		after := o.deliveryEnd()
		deliverySame(t, "state", after.State, Cancelled)
		deliverySame(t, "lines", after.Lines, o.Lines)
		deliverySame(t, "reserved", len(after.Reserved), 0)
	}
	sending, _ := deliveryOrder().deliverySend([]string{"SOUTH"})
	after := sending.deliveryEnd()
	deliverySame(t, "state", after.State, Shipped)
	deliverySame(t, "reserved", len(after.Reserved), 0)
	deliverySame(t, "lines", after.Lines, []Line{
		{SKU: "APPLE", Qty: 4 * one, Price: 150},
		{SKU: "TEA", Qty: 1250, Price: 300, Kilo: true},
	})
	deliverySame(t, "lines before", sending.Lines, deliveryOrder().Lines)
}

func TestDeliveryNotesReturns(t *testing.T) {
	o := deliveryOrder()
	after := o.deliveryReturn(1, 1*one, 200)
	deliverySame(t, "returned", after.Lines[1].Returned, 1*one)
	deliverySame(t, "refunded", after.Lines[1].Refunded, Money(200))
	deliverySame(t, "the order before", o, deliveryOrder())
}

func TestDeliveryNoneWaits(t *testing.T) {
	s := Shop{Orders: []Order{deliveryOrder()}}
	after, text := s.placeWaiting()
	deliverySame(t, "text", text, "")
	deliverySame(t, "shop", after, s)
}
