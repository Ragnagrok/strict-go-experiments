package shop

import (
	"cmp"
	"maps"
	"slices"

	"shop/internal/amount"
)

// ListName is the name of a price list.
type ListName string

// NoList is what a customer that buys by no list has in its place.
const NoList ListName = ""

func (s *Shop) product(sku SKU) (*product, error) {
	p, ok := s.products[sku]
	if !ok {
		return nil, errNoProduct(sku)
	}
	return p, nil
}

// sortedProducts are all of them, by SKU.
func (s *Shop) sortedProducts() []*product {
	return slices.SortedFunc(maps.Values(s.products), func(a, b *product) int { return cmp.Compare(a.SKU, b.SKU) })
}

// SetProduct makes a product, or changes the one there is, which has to be sold as it was.
func (s *Shop) SetProduct(p Product) error {
	old, ok := s.products[p.SKU]
	if !ok {
		s.products[p.SKU] = newProduct(p)
		return nil
	}
	if old.Measure != p.Measure {
		return errSoldBy(old.SKU, old.Measure)
	}
	old.Product = p
	return nil
}

// SetBulk gives the price that each has in a line of this many or more.
func (s *Shop) SetBulk(sku SKU, from amount.Quantity, price amount.Money) error {
	p, err := s.product(sku)
	if err != nil {
		return err
	}
	if err := p.accepts(from); err != nil {
		return err
	}
	p.bulk[from] = price
	return nil
}

// SetListPrice gives the price of a product in a list, which is new if it is its first.
func (s *Shop) SetListPrice(list ListName, sku SKU, price amount.Money) error {
	if _, err := s.product(sku); err != nil {
		return err
	}
	s.listOrNew(list)[sku] = price
	return nil
}

func (s *Shop) listOrNew(name ListName) map[SKU]amount.Money {
	if list, ok := s.lists[name]; ok {
		return list
	}
	list := map[SKU]amount.Money{}
	s.lists[name] = list
	return list
}

// Assign makes a customer buy by a list, or by none with NoList.
func (s *Shop) Assign(name string, list ListName) error {
	c, err := s.customer(name)
	if err != nil {
		return err
	}
	if _, ok := s.lists[list]; !ok && list != NoList {
		return errNoList(list)
	}
	c.list = list
	return nil
}

// SetCode makes a code, or changes the one there is.
func (s *Shop) SetCode(code Code) error {
	for _, sku := range code.SKUs {
		if _, err := s.product(sku); err != nil {
			return err
		}
	}
	s.codes[code.Name] = code
	return nil
}

// code is what a code is today.
func (s *Shop) code(name CodeName) Code {
	code, ok := s.codes[name]
	if !ok {
		return noCode()
	}
	return code
}

// price is what each of a product costs today in a line of this many, for who buys by a list.
func (s *Shop) price(p *product, q amount.Quantity, list ListName) amount.Money {
	bulk, isBulk := p.bulkPrice(q)
	listed, isListed := s.listPrice(list, p.SKU)
	switch {
	case isBulk && isListed:
		return min(bulk, listed)
	case isBulk:
		return bulk
	case isListed:
		return listed
	default:
		return p.Price
	}
}

func (s *Shop) listPrice(name ListName, sku SKU) (amount.Money, bool) {
	list, ok := s.lists[name]
	if !ok {
		return 0, false
	}
	price, ok := list[sku]
	return price, ok
}
