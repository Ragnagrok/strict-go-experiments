package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// mainWarehouse is there from the start, and where what is received goes if nothing else is said.
const mainWarehouse = "MAIN"

type warehouse struct {
	name  string
	stock map[string]quantity // by SKU; what is not in it is none
}

// quantity is what there is of a product.
type quantity struct {
	have     measure
	reserved measure // of those there are, the ones that orders have still to send
}

func (q quantity) free() measure { return q.have - q.reserved }

func (q quantity) plus(r quantity) quantity {
	return quantity{have: q.have + r.have, reserved: q.reserved + r.reserved}
}

// write gives the quantity of a product that is sold so.
func (q quantity) write(u unit) string {
	if q.reserved > 0 {
		return fmt.Sprintf("%s (%s reserved)", u.write(q.have), u.write(q.reserved))
	}
	return u.write(q.have)
}

func newWarehouse(name string) *warehouse {
	return &warehouse{name: name, stock: map[string]quantity{}}
}

// change adds to what there is of a product; to take away, the change is negative.
func (w *warehouse) change(sku string, by quantity) { w.stock[sku] = w.stock[sku].plus(by) }

func (s *Shop) findWarehouse(name string) (*warehouse, error) {
	i := slices.IndexFunc(s.warehouses, func(w *warehouse) bool { return w.name == name })
	if i < 0 {
		return nil, fmt.Errorf("no warehouse %s", name)
	}
	return s.warehouses[i], nil
}

func (c addWarehouse) do(s *Shop) (string, error) {
	if _, err := s.findWarehouse(c.name); err == nil {
		return "", fmt.Errorf("warehouse %s exists", c.name)
	}
	s.warehouses = append(s.warehouses, newWarehouse(c.name))
	return "", nil
}

func (c receive) do(s *Shop) (string, error) {
	p, err := s.findProduct(c.sku)
	if err != nil {
		return "", err
	}
	w, err := s.findWarehouse(c.to)
	if err != nil {
		return "", err
	}
	if err := p.unit.check(c.sku, c.qty); err != nil {
		return "", err
	}
	w.change(c.sku, quantity{have: c.qty, reserved: 0})
	return s.placeWaiting(), nil
}

func (c move) do(s *Shop) (string, error) {
	p, err := s.findProduct(c.sku)
	if err != nil {
		return "", err
	}
	from, err := s.findWarehouse(c.from)
	if err != nil {
		return "", err
	}
	to, err := s.findWarehouse(c.to)
	if err != nil {
		return "", err
	}
	if err := p.unit.check(c.sku, c.qty); err != nil {
		return "", err
	}
	if from.stock[c.sku].free() < c.qty {
		return "", fmt.Errorf("not enough %s in %s", c.sku, c.from)
	}
	from.change(c.sku, quantity{have: -c.qty, reserved: 0})
	to.change(c.sku, quantity{have: c.qty, reserved: 0})
	return "", nil
}

func (showStock) do(s *Shop) (string, error) {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		unit, all := s.products[sku].unit, quantity{have: 0, reserved: 0}
		for _, w := range s.warehouses {
			all = all.plus(w.stock[sku])
		}
		fmt.Fprintf(&b, "%s %s\n", sku, all.write(unit))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if q := w.stock[sku]; q.have > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w.name, q.write(unit))
			}
		}
	}
	return b.String(), nil
}
