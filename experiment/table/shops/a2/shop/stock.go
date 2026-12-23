package shop

import (
	"fmt"
	"slices"
	"strings"
)

// mainWarehouse is there from the start.
const mainWarehouse = "MAIN"

// warehouse is one of the places where the products are.
type warehouse struct {
	name   string
	stocks map[string]stock // by SKU: one that is not here has none
}

func newWarehouse(name string) *warehouse {
	return &warehouse{name: name, stocks: map[string]stock{}}
}

// change adds to what there is of a product, and to what is reserved of it. Either can be negative.
func (w *warehouse) change(sku string, count, reserved quantity) {
	st := w.stocks[sku]
	w.stocks[sku] = stock{count: st.count + count, reserved: st.reserved + reserved}
}

// stock is what there is of a product, in a warehouse or in all.
type stock struct {
	count    quantity // how many there are
	reserved quantity // of those, how many are of orders and have not left
}

func (st stock) free() quantity { return st.count - st.reserved }

// format writes the stock of a product that is sold by this unit.
func (st stock) format(u unit) string {
	if st.reserved == 0 {
		return u.format(st.count)
	}
	return fmt.Sprintf("%s (%s reserved)", u.format(st.count), u.format(st.reserved))
}

func (s *Shop) warehouse(name string) (*warehouse, error) {
	i := slices.IndexFunc(s.warehouses, func(w *warehouse) bool { return w.name == name })
	if i < 0 {
		return nil, fmt.Errorf("no warehouse %s", name)
	}
	return s.warehouses[i], nil
}

// stock is what there is of a product in all the warehouses together.
func (s *Shop) stock(sku string) stock {
	var sum stock
	for _, w := range s.warehouses {
		sum.count += w.stocks[sku].count
		sum.reserved += w.stocks[sku].reserved
	}
	return sum
}

// parcel is what an order has in a warehouse, or had when it left.
type parcel struct {
	from  *warehouse
	lines []line // in the order of the lines of the order
}

func (p parcel) String() string {
	var items []string
	for _, l := range p.lines {
		items = append(items, fmt.Sprintf("%s %s", l.quantity(), l.sku))
	}
	return fmt.Sprintf("from %s: %s", p.from.name, strings.Join(items, ", "))
}

// lacking is the SKU of the first of these lines of which there is not enough free, if there is one.
func (s *Shop) lacking(lines []line) (string, bool) {
	for _, l := range lines {
		if s.stock(l.sku).free() < l.qty {
			return l.sku, true
		}
	}
	return "", false
}

// reserve reserves these lines, of which there has to be enough, and gives a parcel for each warehouse that has some, in the
// order in which the warehouses were made.
func (s *Shop) reserve(lines []line) []parcel {
	parcels := make([]parcel, len(s.warehouses))
	for i, w := range s.warehouses {
		parcels[i].from = w
	}
	for _, l := range lines {
		for i, qty := range s.split(l) {
			if qty > 0 {
				s.warehouses[i].change(l.sku, 0, qty)
				parcels[i].lines = append(parcels[i].lines, l.with(qty))
			}
		}
	}
	return slices.DeleteFunc(parcels, func(p parcel) bool { return len(p.lines) == 0 })
}

// split is how many of a line to take from each warehouse: all from the first that has them free, or else what each has.
func (s *Shop) split(l line) []quantity {
	take := make([]quantity, len(s.warehouses))
	for i, w := range s.warehouses {
		if w.stocks[l.sku].free() >= l.qty {
			take[i] = l.qty
			return take
		}
	}
	left := l.qty
	for i, w := range s.warehouses {
		take[i] = min(left, w.stocks[l.sku].free())
		left -= take[i]
	}
	return take
}

// release ends the reservations of a parcel that has not left.
func (p parcel) release() {
	for _, l := range p.lines {
		p.from.change(l.sku, 0, -l.qty)
	}
}

// leave takes a parcel out of its warehouse.
func (p parcel) leave() {
	for _, l := range p.lines {
		p.from.change(l.sku, -l.qty, -l.qty)
	}
}
