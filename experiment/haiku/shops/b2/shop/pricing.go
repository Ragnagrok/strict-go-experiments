package shop

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// bulk is the price of a product, in cents, for an order with at least qty of it.
type bulk struct {
	qty   quantity
	price int
}

// unitPrice is what one unit of the product costs in an order with qty of it: the price of the largest bulk
// qty that qty reaches, or else the price of the product.
func (p product) unitPrice(qty quantity) int {
	price := p.price
	for _, b := range p.bulks { // from the lowest qty, so the last one reached is the largest
		if qty >= b.qty {
			price = b.price
		}
	}
	return price
}

// withBulk is the bulk prices of the product with one for qty: a price given again for the same qty
// takes the place of the old one. It makes a new slice and changes none.
func (p product) withBulk(qty quantity, price int) []bulk {
	bs := slices.DeleteFunc(slices.Clone(p.bulks), func(b bulk) bool { return b.qty == qty })
	bs = append(bs, bulk{qty: qty, price: price})
	slices.SortFunc(bs, func(a, b bulk) int { return cmp.Compare(a.qty, b.qty) })
	return bs
}

// setBulk gives a product a bulk price.
func (s *Shop) setBulk(c Bulk) error {
	p, ok := s.products[c.SKU]
	if !ok {
		return fmt.Errorf("no product %s", c.SKU)
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	p.bulks = p.withBulk(c.Qty, c.Price)
	s.products[c.SKU] = p
	return nil
}

// setCode makes a code, or gives the one there is another discount and products.
func (s *Shop) setCode(c Code) error {
	for _, sku := range c.SKUs {
		if _, ok := s.products[sku]; !ok {
			return fmt.Errorf("no product %s", sku)
		}
	}
	s.codes[c.Name] = c
	return nil
}

// applies says whether the code is for a line of this SKU. With no SKU, it is for all.
func (c Code) applies(sku string) bool {
	return len(c.SKUs) == 0 || slices.Contains(c.SKUs, sku)
}

// taxLine is the tax of one rate, in cents.
type taxLine struct {
	rate  int
	cents int
}

// priced is a line of an order with its money, in cents: gross is its quantity by its unit price, rounded to
// the cent, off is what the code takes from it, and net is what is left.
type priced struct {
	line  line
	gross int
	off   int
	net   int
}

// tax is what the line pays in tax: its percent of its net, rounded half up to the cent.
func (p priced) tax() int {
	if p.line.tax == 0 {
		return 0
	}
	return mulDiv(p.net, p.line.tax, 100)
}

// bill is what an order comes to, in cents.
type bill struct {
	lines []priced
	code  string    // "" if the order has none
	off   int       // what the code takes in all
	net   int       // the lines, less the code
	taxes []taxLine // a line for each rate that is not 0%, from the lowest
	total int       // the net and the taxes
}

// codeOf is the code of an order: as it is now while the order is a draft, and as it was when the
// order left the draft after that.
func (s *Shop) codeOf(o order) (Code, bool) {
	switch {
	case o.code == "":
		return Code{Name: "", Off: Off{Percent: false, Value: 0}, SKUs: nil}, false
	case o.state == draft:
		return s.codes[o.code], true
	default:
		return o.frozen, true
	}
}

// billOf works out what an order comes to. A line costs its quantity by its unit price, rounded half up to the
// cent. A percent takes its share of each line it is for, rounded half up to the cent. An amount takes from those
// lines in order, as much as each costs, until it is used up. The tax of a line is its percent of its net, rounded
// half up, and the tax of a rate is the sum of those of its lines.
func (s *Shop) billOf(o order) bill {
	code, has := s.codeOf(o)
	b := bill{lines: nil, code: o.code, off: 0, net: 0, taxes: nil, total: 0}
	left := code.Off.Value
	for _, l := range s.view(o) {
		gross := mulDiv(int(l.qty), l.price, 1000)
		off := 0
		if has && code.applies(l.sku) {
			if code.Off.Percent {
				off = mulDiv(gross, code.Off.Value, 100)
			} else {
				off = min(left, gross)
				left -= off
			}
		}
		b.lines = append(b.lines, priced{line: l, gross: gross, off: off, net: gross - off})
		b.off += off
		b.net += gross - off
	}
	taxByRate := map[int]int{}
	for _, p := range b.lines {
		if p.line.tax > 0 {
			taxByRate[p.line.tax] += p.tax()
		}
	}
	b.total = b.net
	for _, rate := range slices.Sorted(maps.Keys(taxByRate)) {
		t := taxLine{rate: rate, cents: taxByRate[rate]}
		b.taxes = append(b.taxes, t)
		b.total += t.cents
	}
	return b
}
