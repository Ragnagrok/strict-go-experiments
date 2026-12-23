package shop

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// product is what the shop sells: its name, price and tax now, whether it is sold by the kilo, its bulk prices, and
// its stock, by warehouse.
type product struct {
	sku   string
	name  string
	price int     // cents, a unit (a kilo, for what is sold by the kilo)
	tax   int     // percent
	kg    bool    // sold by the kilo: its quantities may have decimals
	bulks []bulk  // by QTY, from the smallest
	stock []level // by warehouse, in the order the warehouses were made
}

// level is how many of a product a warehouse has, and how many of those are reserved by placed orders. Both are in
// thousandths.
type level struct {
	onHand   int
	reserved int
}

func (l level) free() int { return l.onHand - l.reserved }

// bulk is the price of each one in an order that has QTY (thousandths) of the product or more.
type bulk struct {
	qty   int
	price int // cents, a unit
}

// newProduct is a product with no stock, in a shop that has the given number of warehouses.
func newProduct(sku, name string, price, percent int, kg bool, warehouses int) *product {
	return &product{sku: sku, name: name, price: price, tax: percent, kg: kg, bulks: nil, stock: make([]level, warehouses)}
}

// checkQty is the error for a quantity of the product that is not whole, when it is sold by the unit.
func (p *product) checkQty(qty int) error {
	if !p.kg && qty%1000 != 0 {
		return fmt.Errorf("%s is sold by the unit", p.sku)
	}
	return nil
}

// totalOnHand is how many there are in all the warehouses together.
func (p *product) totalOnHand() int {
	n := 0
	for _, l := range p.stock {
		n += l.onHand
	}
	return n
}

// totalReserved is how many of those are reserved.
func (p *product) totalReserved() int {
	n := 0
	for _, l := range p.stock {
		n += l.reserved
	}
	return n
}

// totalFree is how many there are in all the warehouses together that are not reserved.
func (p *product) totalFree() int {
	n := 0
	for _, l := range p.stock {
		n += l.free()
	}
	return n
}

// split is how much of qty each warehouse reserves, by place: all of it in the first warehouse that has all of it
// free, else what each has free, in order, until there is enough. The caller has checked that there is enough.
func (p *product) split(qty int) []int {
	out := make([]int, len(p.stock))
	for w, l := range p.stock {
		if l.free() >= qty {
			out[w] = qty
			return out
		}
	}
	left := qty
	for w, l := range p.stock {
		out[w] = min(l.free(), left)
		left -= out[w]
	}
	return out
}

// unitPrice is what one of the product costs in an order that has qty of it: the price of the largest bulk QTY that
// qty reaches, else the price.
func (p *product) unitPrice(qty int) int {
	price := p.price
	for _, b := range p.bulks { // from the smallest QTY, so the last one reached is the largest
		if b.qty <= qty {
			price = b.price
		}
	}
	return price
}

// addProduct makes a product, or gives the one there is another name, price and tax. Its stock and bulk prices stay,
// and it stays sold as it was: by the kilo, or by the unit.
func (s *Shop) addProduct(c Product) (string, error) {
	if p, ok := s.products[c.SKU]; ok {
		if p.kg && !c.Kg {
			return "", fmt.Errorf("%s is sold by the kilo", c.SKU)
		}
		if !p.kg && c.Kg {
			return "", fmt.Errorf("%s is sold by the unit", c.SKU)
		}
		p.name, p.price, p.tax = c.Name, c.Price, c.Tax
		return "", nil
	}
	s.products[c.SKU] = newProduct(c.SKU, c.Name, c.Price, c.Tax, c.Kg, len(s.warehouses))
	return "", nil
}

// addBulk gives the product a price for an order with qty of it or more. Given again for the same qty, the new price
// takes the place of the old one.
func (s *Shop) addBulk(c Bulk) (string, error) {
	p, ok := s.products[c.SKU]
	if !ok {
		return "", fmt.Errorf("no product %s", c.SKU)
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	if i := slices.IndexFunc(p.bulks, func(b bulk) bool { return b.qty == c.Qty }); i >= 0 {
		p.bulks[i].price = c.Price
		return "", nil
	}
	p.bulks = append(p.bulks, bulk{qty: c.Qty, price: c.Price})
	slices.SortFunc(p.bulks, func(a, b bulk) int { return cmp.Compare(a.qty, b.qty) })
	return "", nil
}

// receive adds to the stock of a product in a warehouse.
func (s *Shop) receive(c Receive) (string, error) {
	p, ok := s.products[c.SKU]
	if !ok {
		return "", fmt.Errorf("no product %s", c.SKU)
	}
	w := s.warehouseIndex(c.Warehouse)
	if w < 0 {
		return "", fmt.Errorf("no warehouse %s", c.Warehouse)
	}
	if err := p.checkQty(c.Qty); err != nil {
		return "", err
	}
	p.stock[w].onHand += c.Qty
	return "", nil
}

// stock lists every product by its SKU, with how many there are and how many of those are reserved. When there is more
// than one warehouse, a line follows for each warehouse that has any of it, in the order the warehouses were made.
func (s *Shop) stock() (string, error) {
	ps := slices.Collect(maps.Values(s.products))
	slices.SortFunc(ps, func(a, b *product) int { return strings.Compare(a.sku, b.sku) })
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "%s %s", p.sku, qtyText(p.totalOnHand(), p.kg))
		if r := p.totalReserved(); r > 0 {
			fmt.Fprintf(&b, " (%s reserved)", qtyText(r, p.kg))
		}
		b.WriteString("\n")
		if len(s.warehouses) < 2 {
			continue
		}
		for w, name := range s.warehouses {
			l := p.stock[w]
			if l.onHand == 0 {
				continue
			}
			fmt.Fprintf(&b, "  %s %s", name, qtyText(l.onHand, p.kg))
			if l.reserved > 0 {
				fmt.Fprintf(&b, " (%s reserved)", qtyText(l.reserved, p.kg))
			}
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}
