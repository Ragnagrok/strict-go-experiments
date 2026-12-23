package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// addWarehouse writes nothing. Error: `warehouse SOUTH exists`.
func (s *Shop) addWarehouse(c AddWarehouse) (string, error) {
	if _, err := s.findWarehouse(c.Name); err == nil {
		return "", fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.warehouses = append(s.warehouses, &warehouse{name: c.Name, stock: map[string]stock{}})
	return "", nil
}

// receive writes what placeWaiting gives. Errors: `no product APPLE`, `no warehouse SOUTH`, `PEN is sold by the unit`.
func (s *Shop) receive(c Receive) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	if _, err := s.findWarehouse(c.Warehouse); err != nil {
		return "", err
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	s.change(c.SKU, c.Warehouse, c.Qty, 0)
	return s.placeWaiting(), nil
}

// move writes nothing. Errors: `no product APPLE`, `no warehouse SOUTH` (From, then To), `PEN is sold by the unit`,
// `not enough APPLE in SOUTH`, if From has not that many free. From and To may be the same.
func (s *Shop) move(c Move) (string, error) {
	p, err := s.findProduct(c.SKU)
	if err != nil {
		return "", err
	}
	from, err := s.findWarehouse(c.From)
	if err != nil {
		return "", err
	}
	if _, err := s.findWarehouse(c.To); err != nil {
		return "", err
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	if from.stock[c.SKU].free() < c.Qty {
		return "", fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	s.change(c.SKU, c.From, -c.Qty, 0)
	s.change(c.SKU, c.To, c.Qty, 0)
	return "", nil
}

// listStock writes the answer of `stock`. It has no errors.
func (s *Shop) listStock() (string, error) {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		kg := s.products[sku].kg
		all := s.stockOf(sku)
		fmt.Fprintf(&b, "%s %s\n", sku, all.text(kg))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if st := w.stock[sku]; st.has > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w.name, st.text(kg))
			}
		}
	}
	return b.String(), nil
}

// findWarehouse has the error `no warehouse SOUTH`.
func (s *Shop) findWarehouse(name string) (*warehouse, error) {
	for _, w := range s.warehouses {
		if w.name == name {
			return w, nil
		}
	}
	return nil, fmt.Errorf("no warehouse %s", name)
}

// free is how much of a product is not reserved, in all the warehouses together.
func (s *Shop) free(sku string) Qty { return s.stockOf(sku).free() }

// reserve reserves q of a product for a line of an order: all in the first warehouse that has it free, or else what each
// has free, in their order, until it is enough. It gives how much in each warehouse, by its name, only those with some.
// There has to be enough: free(sku) >= q.
func (s *Shop) reserve(sku string, q Qty) map[string]Qty {
	for _, w := range s.warehouses {
		if w.stock[sku].free() >= q {
			s.change(sku, w.name, 0, q)
			return map[string]Qty{w.name: q}
		}
	}
	reserved := map[string]Qty{}
	for _, w := range s.warehouses {
		if n := min(q, w.stock[sku].free()); n > 0 {
			s.change(sku, w.name, 0, n)
			reserved[w.name] = n
			q -= n
		}
	}
	return reserved
}

// change adds to what the warehouse has of a product, and to what it has reserved; both may be negative. What arrives is
// (q, 0), what is no longer reserved (0, -q), and what was reserved and leaves (-q, -q). The warehouse has to be there.
func (s *Shop) change(sku, warehouse string, has, reserved Qty) {
	w, err := s.findWarehouse(warehouse)
	if err != nil {
		panic(err)
	}
	st := w.stock[sku]
	w.stock[sku] = stock{has: st.has + has, reserved: st.reserved + reserved}
}

// stockOf is what there is of a product in all the warehouses together.
func (s *Shop) stockOf(sku string) stock {
	var all stock
	for _, w := range s.warehouses {
		st := w.stock[sku]
		all.has += st.has
		all.reserved += st.reserved
	}
	return all
}

func (st stock) free() Qty { return st.has - st.reserved }

// text is as in `10 (3 reserved)`.
func (st stock) text(kg bool) string {
	if st.reserved == 0 {
		return st.has.text(kg)
	}
	return fmt.Sprintf("%s (%s reserved)", st.has.text(kg), st.reserved.text(kg))
}
