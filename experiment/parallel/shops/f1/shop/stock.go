package shop

import (
	"maps"
	"slices"
)

// What orders do to the stock. These give the lines that they received with what changed in them, in the same order; they touch
// s.Stock, and never s.Orders: whoever calls them puts the lines in the order.

// arrive gives the shop with q more of the product in the warehouse. Both exist.
func arrive(s Shop, sku, warehouse string, q Quantity) Shop {
	at := Location{SKU: sku, Warehouse: warehouse}
	held := s.Stock[at]
	held.There += q
	s.Stock = maps.Clone(s.Stock)
	s.Stock[at] = held
	return s
}

// reserve reserves the Quantity of every line, none of which has anything reserved, and sets their Reserved: a line is whole in the
// first warehouse that has all of it free, and if none has, it is what each has free, in their order, until there is enough. missing is
// "" if it could. If not, it is the SKU of the first line of which all the warehouses together have not enough free, and the shop and the
// lines are the same that it received.
func reserve(s Shop, lines []Line) (after Shop, reserved []Line, missing string) {
	stock, reserved := maps.Clone(s.Stock), slices.Clone(lines)
	for i, l := range lines {
		taken, ok := stockTake(stock, s.Warehouses, l.SKU, l.Quantity)
		if !ok {
			return s, lines, l.SKU
		}
		for w, q := range taken {
			at := Location{SKU: l.SKU, Warehouse: w}
			held := stock[at]
			held.Reserved += q
			stock[at] = held
		}
		reserved[i].Reserved = taken
	}
	s.Stock = stock
	return s, reserved, ""
}

// release ends the reservations of the lines, whose Reserved is then nil. What they have sent stays.
func release(s Shop, lines []Line) (Shop, []Line) {
	stock, released := maps.Clone(s.Stock), slices.Clone(lines)
	for i, l := range lines {
		for w, q := range l.Reserved {
			at := Location{SKU: l.SKU, Warehouse: w}
			held := stock[at]
			held.Reserved -= q
			stock[at] = held
		}
		released[i].Reserved = nil
	}
	s.Stock = stock
	return s, released
}

// send takes out of the warehouse all that the lines have reserved in it: it is no longer there nor reserved, and it is added to their
// Sent. items is what left, in the order of the lines, and it is empty if they had nothing there.
func send(s Shop, lines []Line, warehouse string) (after Shop, left []Line, items []Item) {
	stock, left := maps.Clone(s.Stock), slices.Clone(lines)
	for i, l := range lines {
		q := l.Reserved[warehouse]
		if q == 0 {
			continue
		}
		at := Location{SKU: l.SKU, Warehouse: warehouse}
		held := stock[at]
		held.There -= q
		held.Reserved -= q
		stock[at] = held

		left[i].Sent += q
		left[i].Reserved = nil
		if len(l.Reserved) > 1 {
			rest := maps.Clone(l.Reserved)
			delete(rest, warehouse)
			left[i].Reserved = rest
		}
		items = append(items, Item{SKU: l.SKU, Quantity: q, Kilo: l.Kilo})
	}
	s.Stock = stock
	return s, left, items
}

// stockFree gives what is there and is not reserved.
func stockFree(h Held) Quantity { return h.There - h.Reserved }

// stockTake gives from which warehouses q of the product would be reserved, and how much from each, with none of 0. ok is false if all of them
// together have not enough free.
func stockTake(stock map[Location]Held, warehouses []string, sku string, q Quantity) (taken map[string]Quantity, ok bool) {
	for _, w := range warehouses {
		if stockFree(stock[Location{SKU: sku, Warehouse: w}]) >= q {
			return map[string]Quantity{w: q}, true
		}
	}
	taken = map[string]Quantity{}
	for _, w := range warehouses {
		if part := min(q, stockFree(stock[Location{SKU: sku, Warehouse: w}])); part > 0 {
			taken[w] = part
			q -= part
		}
	}
	return taken, q == 0
}
