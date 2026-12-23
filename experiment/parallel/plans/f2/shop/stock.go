package shop

// receive has q more there, free.
func (k Stock) receive(at Spot, q Qty) Stock { panic("part 2") }

// reserve reserves all the lines, one after another: each whole in the first of the warehouses that has all of it free or, if none
// has, what each has free, in order, until there is enough. It gives what it reserved, by line and then by warehouse, none of 0.
// If there is not enough of a line in all of them together, short is the SKU of the first such line, the stock is k and there are no
// reservations; if there is, short is "".
func (k Stock) reserve(warehouses []string, lines []Line) (after Stock, reserved []Reservation, short string) {
	panic("part 2")
}

// release ends those reservations: what they had is free again.
func (k Stock) release(rs []Reservation) Stock { panic("part 2") }

// send takes out of the shop what those reservations had: it is no longer there nor reserved.
func (k Stock) send(rs []Reservation) Stock { panic("part 2") }

// do receives it, and then does Shop.placeWaiting, whose text is all that it writes.
// Errors: that of product, that of checkWarehouse, that of checkUnit.
func (c Receive) do(s Shop) (Shop, string, error) { panic("part 2") }

// do moves it, from what is free in From. It writes nothing; From and To may be the same, and then nothing changes.
// Errors: that of product, that of checkWarehouse for From and then for To, that of checkUnit, "not enough APPLE in SOUTH".
func (c Move) do(s Shop) (Shop, string, error) { panic("part 2") }

// do writes the products by SKU, each with all there is and, if there is more than one warehouse, a line for each with any (There,
// reserved or not): "APPLE 8.75 kg (2 kg reserved)", "  MAIN 6 kg (2 kg reserved)", "PEN 0". No errors.
func (c ListStock) do(s Shop) (Shop, string, error) { panic("part 2") }
