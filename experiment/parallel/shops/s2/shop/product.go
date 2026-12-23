package shop

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const mainWarehouse = "MAIN"

type product struct {
	sku    string
	name   string
	price  Money
	tax    Percent
	byKilo bool
	bulks  []bulk           // from the smallest quantity
	stock  map[string]shelf // by warehouse
}

type bulk struct {
	from  Qty
	price Money
}

// shelf is what a warehouse has of a product. What is reserved is there too.
type shelf struct{ there, reserved Qty }

func (h shelf) free() Qty { return h.there - h.reserved }

// terms are what an order takes from a product: those of today, or of the moment it was placed.
type terms struct {
	name  string
	price Money
	tax   Percent
}

func (p *product) terms(qty Qty) terms {
	price := p.price
	for _, b := range p.bulks {
		if qty >= b.from {
			price = b.price
		}
	}
	return terms{name: p.name, price: price, tax: p.tax}
}

func (p *product) all() shelf {
	var sum shelf
	for _, h := range p.stock {
		sum.there += h.there
		sum.reserved += h.reserved
	}
	return sum
}

func (p *product) change(warehouse string, there, reserved Qty) {
	h := p.stock[warehouse]
	p.stock[warehouse] = shelf{there: h.there + there, reserved: h.reserved + reserved}
}

func (p *product) write(q Qty) string {
	if p.byKilo {
		return q.String() + " kg"
	}
	return q.String()
}

func (p *product) writeShelf(h shelf) string {
	if h.reserved == 0 {
		return p.write(h.there)
	}
	return fmt.Sprintf("%s (%s reserved)", p.write(h.there), p.write(h.reserved))
}

func (p *product) errSold() error {
	if p.byKilo {
		return fmt.Errorf("%s is sold by the kilo", p.sku)
	}
	return fmt.Errorf("%s is sold by the unit", p.sku)
}

// checkQty is for a quantity with decimals of what is sold by the unit.
func (p *product) checkQty(q Qty) error {
	if !p.byKilo && !q.whole() {
		return p.errSold()
	}
	return nil
}

func (s *Shop) product(sku string) (*product, error) {
	if p, ok := s.products[sku]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("no product %s", sku)
}

func (s *Shop) checkWarehouse(name string) error {
	if !slices.Contains(s.warehouses, name) {
		return fmt.Errorf("no warehouse %s", name)
	}
	return nil
}

func (c setProduct) do(s *Shop) (string, error) {
	p, ok := s.products[c.sku]
	if !ok {
		p = &product{sku: c.sku, name: "", price: 0, tax: 0, byKilo: c.byKilo, bulks: nil, stock: map[string]shelf{}}
		s.products[c.sku] = p
	}
	if p.byKilo != c.byKilo {
		return "", p.errSold()
	}
	p.name, p.price, p.tax = c.name, c.price, c.tax
	return "", nil
}

func (c setBulk) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := p.checkQty(c.from); err != nil {
		return "", err
	}
	b := bulk{from: c.from, price: c.price}
	i, found := slices.BinarySearchFunc(p.bulks, b, func(a, b bulk) int { return cmp.Compare(a.from, b.from) })
	if found {
		p.bulks[i] = b
	} else {
		p.bulks = slices.Insert(p.bulks, i, b)
	}
	return "", nil
}

func (c addWarehouse) do(s *Shop) (string, error) {
	if slices.Contains(s.warehouses, c.name) {
		return "", fmt.Errorf("warehouse %s exists", c.name)
	}
	s.warehouses = append(s.warehouses, c.name)
	return "", nil
}

func (c receive) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(c.warehouse); err != nil {
		return "", err
	}
	if err := p.checkQty(c.qty); err != nil {
		return "", err
	}
	p.change(c.warehouse, c.qty, 0)
	return s.placeWaiting(), nil
}

func (c move) do(s *Shop) (string, error) {
	p, err := s.product(c.sku)
	if err != nil {
		return "", err
	}
	for _, w := range []string{c.from, c.to} {
		if err := s.checkWarehouse(w); err != nil {
			return "", err
		}
	}
	if err := p.checkQty(c.qty); err != nil {
		return "", err
	}
	if p.stock[c.from].free() < c.qty {
		return "", fmt.Errorf("not enough %s in %s", c.sku, c.from)
	}
	p.change(c.from, -c.qty, 0)
	p.change(c.to, c.qty, 0)
	return "", nil
}

func (listStock) do(s *Shop) (string, error) {
	var out strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		fmt.Fprintf(&out, "%s %s\n", sku, p.writeShelf(p.all()))
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if h := p.stock[w]; h.there > 0 {
				fmt.Fprintf(&out, "  %s %s\n", w, p.writeShelf(h))
			}
		}
	}
	return out.String(), nil
}
