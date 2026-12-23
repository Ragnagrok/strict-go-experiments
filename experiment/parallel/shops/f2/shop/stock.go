package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// receive has q more there, free.
func (k Stock) receive(at Spot, q Qty) Stock {
	level := k[at]
	level.There += q
	after := maps.Clone(k)
	after[at] = level
	return after
}

// reserve reserves all the lines, one after another: each whole in the first of the warehouses that has all of it free or, if none
// has, what each has free, in order, until there is enough. It gives what it reserved, by line and then by warehouse, none of 0.
// If there is not enough of a line in all of them together, short is the SKU of the first such line, the stock is k and there are no
// reservations; if there is, short is "".
func (k Stock) reserve(warehouses []string, lines []Line) (after Stock, reserved []Reservation, short string) {
	after = maps.Clone(k)
	for _, line := range lines {
		taken := after.stockTake(warehouses, line)
		if taken == nil {
			return k, nil, line.SKU
		}
		for _, r := range taken {
			level := after[r.Spot]
			level.Reserved += r.Qty
			after[r.Spot] = level
		}
		reserved = append(reserved, taken...)
	}
	return after, reserved, ""
}

// release ends those reservations: what they had is free again.
func (k Stock) release(rs []Reservation) Stock {
	after := maps.Clone(k)
	for _, r := range rs {
		level := after[r.Spot]
		level.Reserved -= r.Qty
		after[r.Spot] = level
	}
	return after
}

// send takes out of the shop what those reservations had: it is no longer there nor reserved.
func (k Stock) send(rs []Reservation) Stock {
	after := maps.Clone(k)
	for _, r := range rs {
		level := after[r.Spot]
		level.There -= r.Qty
		level.Reserved -= r.Qty
		after[r.Spot] = level
	}
	return after
}

// do receives it, and then does Shop.placeWaiting, whose text is all that it writes.
// Errors: that of product, that of checkWarehouse, that of checkUnit.
func (c Receive) do(s Shop) (Shop, string, error) {
	p, err := s.product(c.SKU)
	if err != nil {
		return s, "", err
	}
	if err := s.checkWarehouse(c.Warehouse); err != nil {
		return s, "", err
	}
	if err := checkUnit(c.SKU, p.Kilo, c.Qty); err != nil {
		return s, "", err
	}
	s.Stock = s.Stock.receive(Spot{SKU: c.SKU, Warehouse: c.Warehouse}, c.Qty)
	after, text := s.placeWaiting()
	return after, text, nil
}

// do moves it, from what is free in From. It writes nothing; From and To may be the same, and then nothing changes.
// Errors: that of product, that of checkWarehouse for From and then for To, that of checkUnit, "not enough APPLE in SOUTH".
func (c Move) do(s Shop) (Shop, string, error) {
	p, err := s.product(c.SKU)
	if err != nil {
		return s, "", err
	}
	for _, w := range []string{c.From, c.To} {
		if err := s.checkWarehouse(w); err != nil {
			return s, "", err
		}
	}
	if err := checkUnit(c.SKU, p.Kilo, c.Qty); err != nil {
		return s, "", err
	}
	from := Spot{SKU: c.SKU, Warehouse: c.From}
	if s.Stock[from].stockFree() < c.Qty {
		return s, "", fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	s.Stock = s.Stock.receive(from, -c.Qty).receive(Spot{SKU: c.SKU, Warehouse: c.To}, c.Qty)
	return s, "", nil
}

// do writes the products by SKU, each with all there is and, if there is more than one warehouse, a line for each with any (There,
// reserved or not): "APPLE 8.75 kg (2 kg reserved)", "  MAIN 6 kg (2 kg reserved)", "PEN 0". No errors.
func (c ListStock) do(s Shop) (Shop, string, error) {
	var text strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.Products)) {
		kilo := s.Products[sku].Kilo
		var all Level
		var places strings.Builder
		for _, w := range s.Warehouses {
			level := s.Stock[Spot{SKU: sku, Warehouse: w}]
			all.There += level.There
			all.Reserved += level.Reserved
			if level.There > 0 && len(s.Warehouses) > 1 {
				places.WriteString("  " + level.stockText(w, kilo))
			}
		}
		text.WriteString(all.stockText(sku, kilo) + places.String())
	}
	return s, text.String(), nil
}

func (l Level) stockFree() Qty { return l.There - l.Reserved }

// stockText is "APPLE 10 (3 reserved)", with its "\n".
func (l Level) stockText(name string, kilo bool) string {
	if l.Reserved == 0 {
		return fmt.Sprintf("%s %s\n", name, l.There.text(kilo))
	}
	return fmt.Sprintf("%s %s (%s reserved)\n", name, l.There.text(kilo), l.Reserved.text(kilo))
}

// stockTake says from where the line would be reserved, or nil if there is not enough in all the warehouses together.
func (k Stock) stockTake(warehouses []string, line Line) []Reservation {
	var parts []Reservation
	left := line.Qty
	for _, w := range warehouses {
		at := Spot{SKU: line.SKU, Warehouse: w}
		free := k[at].stockFree()
		if free >= line.Qty {
			return []Reservation{{Spot: at, Qty: line.Qty}}
		}
		if q := min(free, left); q > 0 {
			parts = append(parts, Reservation{Spot: at, Qty: q})
			left -= q
		}
	}
	if left > 0 {
		return nil
	}
	return parts
}
