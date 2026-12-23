package shop

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// MainWarehouse is the warehouse there is from the start, and where a receive goes when it names none.
const MainWarehouse = "MAIN"

// product is what the shop sells: its name, whether it is sold by the kilo, its price and tax, its bulk prices, and,
// for each warehouse, how much of it there is and how much of that is reserved for orders.
type product struct {
	name     string
	kilo     bool // sold by the kilo, so its quantities may have decimals; else by the unit, in whole ones
	price    Money
	tax      int    // a percent
	bulks    []bulk // by QTY, from the least
	stock    map[string]Qty
	reserved map[string]Qty
}

// bulk is the price of a product for an order with qty of it or more.
type bulk struct {
	qty   Qty
	price Money
}

// free is how much of the product is in a warehouse and not reserved.
func (p *product) free(w string) Qty { return p.stock[w] - p.reserved[w] }

// freeTotal is how much of the product is free in all the warehouses together.
func (p *product) freeTotal() Qty { return sumOf(p.stock) - sumOf(p.reserved) }

// count writes a quantity of the product as the page does: 3, or 2.5 kg for what is sold by the kilo.
func (p *product) count(q Qty) string { return q.text(p.kilo) }

// checkQty is the error of a quantity that is not whole, for a product sold by the unit.
func (p *product) checkQty(sku string, q Qty) error {
	if !p.kilo && q%qtyUnit != 0 {
		return soldBy(sku, p.kilo)
	}
	return nil
}

// soldBy is the error of a product that is sold in the other way: by the kilo when kilo is true, else by the unit.
func soldBy(sku string, kilo bool) error {
	if kilo {
		return fmt.Errorf("%s is sold by the kilo", sku)
	}
	return fmt.Errorf("%s is sold by the unit", sku)
}

// sumOf adds up the quantities of a warehouse map.
func sumOf(m map[string]Qty) Qty {
	var n Qty
	for _, v := range m {
		n += v
	}
	return n
}

// unitPrice is what each of qty of the product costs in an order: the price of the largest bulk QTY that
// qty reaches, or else the price.
func (p *product) unitPrice(qty Qty) Money {
	price := p.price
	for _, b := range p.bulks {
		if qty >= b.qty {
			price = b.price
		}
	}
	return price
}

func (s *Shop) findProduct(sku string) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, fmt.Errorf("no product %s", sku)
	}
	return p, nil
}

func (s *Shop) hasWarehouse(w string) bool { return slices.Contains(s.warehouses, w) }

func (s *Shop) findWarehouse(w string) error {
	if !s.hasWarehouse(w) {
		return fmt.Errorf("no warehouse %s", w)
	}
	return nil
}

// newWarehouse makes a warehouse, after those there are.
func (s *Shop) newWarehouse(name string) error {
	if s.hasWarehouse(name) {
		return fmt.Errorf("warehouse %s exists", name)
	}
	s.warehouses = append(s.warehouses, name)
	return nil
}

// defineProduct gives a product its name, price and tax. A product that is there keeps what there is of it and its
// bulk prices, and stays sold as it was: by the kilo or by the unit.
func (s *Shop) defineProduct(sku, name string, price Money, tax int, kilo bool) error {
	p, ok := s.products[sku]
	if !ok {
		p = &product{kilo: kilo, stock: map[string]Qty{}, reserved: map[string]Qty{}}
		s.products[sku] = p
	} else if p.kilo != kilo {
		return soldBy(sku, p.kilo)
	}
	p.name, p.price, p.tax = name, price, tax
	return nil
}

// defineBulk gives a product a bulk price for qty of it or more. The same qty again takes the new price.
func (s *Shop) defineBulk(sku string, qty Qty, price Money) error {
	p, err := s.findProduct(sku)
	if err != nil {
		return err
	}
	if err := p.checkQty(sku, qty); err != nil {
		return err
	}
	i, found := slices.BinarySearchFunc(p.bulks, qty, func(b bulk, q Qty) int { return cmp.Compare(b.qty, q) })
	if found {
		p.bulks[i].price = price
	} else {
		p.bulks = slices.Insert(p.bulks, i, bulk{qty, price})
	}
	return nil
}

// receive adds to what there is of a product in a warehouse.
func (s *Shop) receive(sku string, qty Qty, w string) error {
	p, err := s.findProduct(sku)
	if err != nil {
		return err
	}
	if err := s.findWarehouse(w); err != nil {
		return err
	}
	if err := p.checkQty(sku, qty); err != nil {
		return err
	}
	p.stock[w] += qty
	return nil
}

// move takes qty of a product that is free in one warehouse to another. What is reserved stays where it is.
func (s *Shop) move(sku string, qty Qty, from, to string) error {
	p, err := s.findProduct(sku)
	if err != nil {
		return err
	}
	if err := s.findWarehouse(from); err != nil {
		return err
	}
	if err := s.findWarehouse(to); err != nil {
		return err
	}
	if err := p.checkQty(sku, qty); err != nil {
		return err
	}
	if p.free(from) < qty {
		return fmt.Errorf("not enough %s in %s", sku, from)
	}
	p.stock[from] -= qty
	p.stock[to] += qty
	return nil
}

// allocate says from where qty of a product is reserved: from the first warehouse, in the order they were made,
// that has all of it free; else what each warehouse has free, in that order, until there is enough. It says false
// when there is not enough in all of them together.
func (s *Shop) allocate(p *product, qty Qty) (map[string]Qty, bool) {
	for _, w := range s.warehouses {
		if p.free(w) >= qty {
			return map[string]Qty{w: qty}, true
		}
	}
	if p.freeTotal() < qty {
		return nil, false
	}
	alloc, left := map[string]Qty{}, qty
	for _, w := range s.warehouses {
		if n := min(p.free(w), left); n > 0 {
			alloc[w] = n
			left -= n
		}
	}
	return alloc, true
}

// stock lists the products by SKU, with how many there are and, if any, how many of those are reserved. With more
// than one warehouse, a line follows for each warehouse that has any of the product.
func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p := s.products[sku]
		p.countLine(&b, "", sku, sumOf(p.stock), sumOf(p.reserved))
		if len(s.warehouses) > 1 {
			for _, w := range s.warehouses {
				if p.stock[w] > 0 {
					p.countLine(&b, "  ", w, p.stock[w], p.reserved[w])
				}
			}
		}
	}
	return b.String()
}

// countLine writes a name with a count, and the reserved part of it when there is some.
func (p *product) countLine(b *strings.Builder, indent, name string, n, reserved Qty) {
	fmt.Fprintf(b, "%s%s %s", indent, name, p.count(n))
	if reserved > 0 {
		fmt.Fprintf(b, " (%s reserved)", p.count(reserved))
	}
	b.WriteString("\n")
}
