package shop

import "slices"

type order struct {
	number   int
	customer string
	state    State
	code     Code     // of its discount, or noCode
	offer    *offer   // of its code, kept once it is no longer a draft, or nil if it has none
	lines    []line   // in the order they were added, one for each SKU
	parcels  []parcel // what has left, in the order it did
}

// line has its label and its discount only once the order is no longer a draft: until then they are those of today, and
// Shop.lines gives them.
type line struct {
	sku SKU
	qty Qty
	label
	discount Money   // what the code of the order takes from it
	held     amounts // what is reserved for it and has not left
	returned Qty     // how many of what left came back
	refunded Money   // what was given back for those
}

// cost is without the discount nor the tax.
func (l line) cost() Money { return l.price.times(l.qty) }

func (l line) net() Money { return l.cost() - l.discount }

func (l line) taxAmount() Money { return l.tax.of(l.net()) }

// charged is all that the customer pays for the line.
func (l line) charged() Money { return l.net() + l.taxAmount() }

func (o *order) index(sku SKU) int {
	return slices.IndexFunc(o.lines, func(l line) bool { return l.sku == sku })
}

func (o *order) has(sku SKU) bool { return o.index(sku) >= 0 }

// line has that of a product, to change it.
func (o *order) line(sku SKU) (*line, bool) {
	i := o.index(sku)
	if i < 0 {
		return nil, false
	}
	return &o.lines[i], true
}

// holdsIn is whether it has something reserved in a warehouse.
func (o *order) holdsIn(w Warehouse) bool {
	return slices.ContainsFunc(o.lines, func(l line) bool { return l.held[w] > 0 })
}

// holds is whether it has something reserved in any.
func (o *order) holds() bool {
	return slices.ContainsFunc(o.lines, func(l line) bool { return l.held.total() > 0 })
}

func (o *order) add(sku SKU, qty Qty) {
	if i := o.index(sku); i >= 0 {
		o.lines[i].qty += qty
		return
	}
	o.lines = append(o.lines, line{sku: sku, qty: qty})
}

func (o *order) remove(sku SKU) {
	o.lines = slices.DeleteFunc(o.lines, func(l line) bool { return l.sku == sku })
}
