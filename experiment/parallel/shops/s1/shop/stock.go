package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const mainWarehouse = "MAIN"

type product struct {
	sku     string
	name    string
	price   Money
	tax     Percent
	measure Measure
	bulk    map[Quantity]Money // the price from each quantity
	shelves map[string]shelf   // by warehouse
}

// shelf is what a warehouse has of a product.
type shelf struct{ has, reserved Quantity }

func (h shelf) free() Quantity { return h.has - h.reserved }

// put changes what a warehouse has, and what is reserved of it.
func (p *product) put(warehouse string, has, reserved Quantity) {
	h := p.shelves[warehouse]
	p.shelves[warehouse] = shelf{h.has + has, h.reserved + reserved}
}

// all is the product in all the warehouses together.
func (p *product) all() shelf {
	var sum shelf
	for _, h := range p.shelves {
		sum.has += h.has
		sum.reserved += h.reserved
	}
	return sum
}

func (p *product) priceFor(q Quantity) Money {
	price, reached := p.price, Quantity(0)
	for from, bulkPrice := range p.bulk {
		if from <= q && from > reached {
			price, reached = bulkPrice, from
		}
	}
	return price
}

// admits is an error if a quantity cannot be of this product.
func (p *product) admits(q Quantity) error {
	if p.measure == byUnit && !q.whole() {
		return p.soldAsIs()
	}
	return nil
}

func (p *product) soldAsIs() error { return fmt.Errorf("%s is sold by the %v", p.sku, p.measure) }

func (s *Shop) product(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (s *Shop) checkWarehouse(w string) error {
	if !slices.Contains(s.warehouses, w) {
		return fmt.Errorf("no warehouse %s", w)
	}
	return nil
}

func (s *Shop) setProduct(sku, name string, price Money, tax Percent, measure Measure) (string, error) {
	p, ok := s.products[sku]
	if !ok {
		p = &product{sku: sku, measure: measure, bulk: map[Quantity]Money{}, shelves: map[string]shelf{}}
		s.products[sku] = p
	}
	if p.measure != measure {
		return "", p.soldAsIs()
	}
	p.name, p.price, p.tax = name, price, tax
	return "", nil
}

func (s *Shop) setBulk(sku string, from Quantity, price Money) (string, error) {
	p, err := s.product(sku)
	if err != nil {
		return "", err
	}
	if err := p.admits(from); err != nil {
		return "", err
	}
	p.bulk[from] = price
	return "", nil
}

func (s *Shop) addWarehouse(w string) (string, error) {
	if slices.Contains(s.warehouses, w) {
		return "", fmt.Errorf("warehouse %s exists", w)
	}
	s.warehouses = append(s.warehouses, w)
	return "", nil
}

func (s *Shop) receive(sku string, q Quantity, w string) (string, error) {
	p, err := s.product(sku)
	if err != nil {
		return "", err
	}
	if err := s.checkWarehouse(w); err != nil {
		return "", err
	}
	if err := p.admits(q); err != nil {
		return "", err
	}
	p.put(w, q, 0)
	return s.placeWaiting(), nil
}

func (s *Shop) move(sku string, q Quantity, from, to string) (string, error) {
	p, err := s.product(sku)
	if err != nil {
		return "", err
	}
	for _, w := range []string{from, to} {
		if err := s.checkWarehouse(w); err != nil {
			return "", err
		}
	}
	if err := p.admits(q); err != nil {
		return "", err
	}
	if p.shelves[from].free() < q {
		return "", fmt.Errorf("not enough %s in %s", sku, from)
	}
	p.put(from, -q, 0)
	p.put(to, q, 0)
	return "", nil
}

// reserve reserves what is known to be free, and says how much in each
// warehouse: in the first that has all of it, or in as many as it takes.
func (s *Shop) reserve(p *product, q Quantity) map[string]Quantity {
	reserved := map[string]Quantity{}
	whole := slices.IndexFunc(s.warehouses, func(w string) bool { return p.shelves[w].free() >= q })
	if whole >= 0 {
		reserved[s.warehouses[whole]] = q
	} else {
		for _, w := range s.warehouses {
			if part := min(q, p.shelves[w].free()); part > 0 {
				reserved[w] = part
				q -= part
			}
		}
	}
	for w, part := range reserved {
		p.put(w, 0, part)
	}
	return reserved
}

func (s *Shop) showStock() string {
	var out strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		writeShelf(&out, sku, p.measure, p.all())
		if len(s.warehouses) == 1 {
			continue
		}
		for _, w := range s.warehouses {
			if h := p.shelves[w]; h.has > 0 {
				writeShelf(&out, "  "+w, p.measure, h)
			}
		}
	}
	return out.String()
}

func writeShelf(out *strings.Builder, title string, m Measure, h shelf) {
	fmt.Fprintf(out, "%s %s", title, m.write(h.has))
	if h.reserved > 0 {
		fmt.Fprintf(out, " (%s reserved)", m.write(h.reserved))
	}
	out.WriteString("\n")
}
