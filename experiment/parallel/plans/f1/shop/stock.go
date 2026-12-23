package shop

// What orders do to the stock. These give the lines that they received with what changed in them, in the same order; they touch
// s.Stock, and never s.Orders: whoever calls them puts the lines in the order.

// arrive gives the shop with q more of the product in the warehouse. Both exist.
func arrive(s Shop, sku, warehouse string, q Quantity) Shop { panic("part 2") }

// reserve reserves the Quantity of every line, none of which has anything reserved, and sets their Reserved: a line is whole in the
// first warehouse that has all of it free, and if none has, it is what each has free, in their order, until there is enough. missing is
// "" if it could. If not, it is the SKU of the first line of which all the warehouses together have not enough free, and the shop and the
// lines are the same that it received.
func reserve(s Shop, lines []Line) (after Shop, reserved []Line, missing string) { panic("part 2") }

// release ends the reservations of the lines, whose Reserved is then nil. What they have sent stays.
func release(s Shop, lines []Line) (Shop, []Line) { panic("part 2") }

// send takes out of the warehouse all that the lines have reserved in it: it is no longer there nor reserved, and it is added to their
// Sent. items is what left, in the order of the lines, and it is empty if they had nothing there.
func send(s Shop, lines []Line, warehouse string) (after Shop, left []Line, items []Item) {
	panic("part 2")
}
