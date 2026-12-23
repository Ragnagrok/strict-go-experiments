package shop

// parcelText is the line of the parcel at that index of o.Parcels, with its "\n": "parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN".
// Index 0 is parcel 1.
func (o Order) parcelText(index int) string { panic("part 4") }

// placeWaiting looks at the orders of s.Waiting, in order: each that Stock.reserve has enough for is reserved, Placed and out of
// Waiting, with the terms it had and without looking at the limit. Text is a line "order 7 placed" for each, or "".
func (s Shop) placeWaiting() (after Shop, text string) { panic("part 4") }

// do fixes the terms of the order and reserves what it has, and writes nothing; or, if there is not enough, makes it Waiting, the last
// of s.Waiting, with nothing reserved, and writes "order 7 waits for APPLE".
// Errors: that of order, that of checkState (Draft), "order 7 is empty", and in both cases, if what the customer owes with this order
// is over their limit, "Ana Paz would owe 30.00, over 20.00".
func (c PlaceOrder) do(s Shop) (Shop, string, error) { panic("part 4") }

// do sends what is reserved in that warehouse, or a parcel from each that has some, in the order of s.Warehouses. The order is then
// Shipped if nothing is left reserved, or Sending. It writes the parcelText of each new parcel.
// Errors: that of order, that of checkWarehouse (if one is given), that of checkState (Placed, Sending), "order 7 has nothing in SOUTH".
func (c Ship) do(s Shop) (Shop, string, error) { panic("part 4") }

// do ends the order, and then does Shop.placeWaiting, whose text is all that it writes. A draft has its terms fixed and is Cancelled; one
// that waits leaves s.Waiting and is Cancelled; one Placed is released and is Cancelled, all three with the lines they had. One Sending is
// released and is Shipped, each line with what was sent of it, at the same terms, and those of which nothing was sent go away.
// Errors: that of order, that of checkState (Draft, Waiting, Placed, Sending), "order 7 has returns".
func (c Cancel) do(s Shop) (Shop, string, error) { panic("part 4") }

// do receives it in the warehouse, notes it in Returned and Refunded of the line, and then does Shop.placeWaiting. It writes
// "refund 3.21", which is Order.refund for all returned by now less what was Refunded before, and then the text of placeWaiting.
// Errors: that of order, that of checkWarehouse, that of checkState (Sending, Shipped), "order 7 has no APPLE", that of checkUnit,
// "not enough APPLE was sent" (what is in the parcels less what was Returned before).
func (c Return) do(s Shop) (Shop, string, error) { panic("part 4") }
