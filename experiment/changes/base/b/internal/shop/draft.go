package shop

import (
	"slices"

	"shop/internal/amount"
)

// draft is an order that is still being written. Its prices are those of today.
type draft struct {
	lines []draftLine
	code  CodeName // NoCode, if it has none
}

type draftLine struct {
	product  *product
	quantity amount.Quantity
}

func (d *draft) state() State { return Draft }

func (d *draft) due() amount.Money { return 0 }

func (d *draft) add(p *product, q amount.Quantity) {
	i := d.index(p.SKU)
	if i < 0 {
		d.lines = append(d.lines, draftLine{product: p, quantity: q})
		return
	}
	d.lines[i].quantity += q
}

func (d *draft) index(sku SKU) int {
	return slices.IndexFunc(d.lines, func(l draftLine) bool { return l.product.SKU == sku })
}

// NewOrder makes an order with no lines, whose customer is new if it is their first.
func (s *Shop) NewOrder(name string) OrderNumber {
	c := s.customerOrNew(name)
	o := &order{
		number:   OrderNumber(len(s.orders) + 1),
		customer: c,
		stage:    &draft{lines: nil, code: NoCode},
	}
	s.orders = append(s.orders, o)
	c.orders = append(c.orders, o)
	return o.number
}

// Add puts this many more of a product in a draft.
func (s *Shop) Add(n OrderNumber, sku SKU, q amount.Quantity) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.accepts(q); err != nil {
		return err
	}
	d, err := o.draft()
	if err != nil {
		return err
	}
	d.add(p, q)
	return nil
}

// Remove takes the line of a product away from a draft.
func (s *Shop) Remove(n OrderNumber, sku SKU) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	d, err := o.draft()
	if err != nil {
		return err
	}
	i := d.index(sku)
	if i < 0 {
		return errOrderHasNo(n, sku)
	}
	d.lines = slices.Delete(d.lines, i, i+1)
	return nil
}

// Use gives a draft the discount of a code, or none with NoCode.
func (s *Shop) Use(n OrderNumber, code CodeName) error {
	o, err := s.order(n)
	if err != nil {
		return err
	}
	if _, ok := s.codes[code]; !ok && code != NoCode {
		return errNoCode(code)
	}
	d, err := o.draft()
	if err != nil {
		return err
	}
	d.code = code
	return nil
}

// items are the lines of a draft, at what they cost its customer today.
func (s *Shop) items(d *draft, c *customer) []Item {
	items := make([]Item, 0, len(d.lines))
	for _, l := range d.lines {
		items = append(items, Item{
			SKU:      l.product.SKU,
			Name:     l.product.Name,
			Measure:  l.product.Measure,
			Price:    s.price(l.product, l.quantity, c.list),
			Tax:      l.product.Tax,
			Quantity: l.quantity,
		})
	}
	return items
}

// agree is what a draft becomes when it ends, with the prices and the code of today.
func (s *Shop) agree(d *draft, c *customer, progress State) *agreement {
	return newAgreement(progress, s.items(d, c), s.code(d.code))
}
