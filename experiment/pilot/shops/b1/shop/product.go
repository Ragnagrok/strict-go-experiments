package shop

// Offer is what a product is called, what it costs without the tax, and its tax.
type Offer struct {
	Name  string
	Price Money
	Tax   Percent
}

// product is what is sold. How many there are is for each warehouse to know.
type product struct {
	sku   string
	unit  Unit               // always the same
	offer Offer              // that of today
	bulk  map[Quantity]Money // the prices of today for many, by the quantity from which each is
}

func newProduct(sku string, unit Unit, offer Offer) *product {
	return &product{sku: sku, unit: unit, offer: offer, bulk: map[Quantity]Money{}}
}

// allows says what is wrong if there cannot be this quantity of it.
func (p *product) allows(qty Quantity) error {
	if !p.unit.allows(qty) {
		return errSoldBy(p.sku, p.unit)
	}
	return nil
}

// price is that of each one, or of a kilo, in a line with this many.
func (p *product) price(qty Quantity) Money {
	reached, price := Quantity(0), p.offer.Price
	for from, m := range p.bulk {
		if from <= qty && from > reached {
			reached, price = from, m
		}
	}
	return price
}
