package shop

import (
	"fmt"
	"slices"
	"strings"
)

// returnable is how much has left and is not back.
func (l *line) returnable() Qty { return l.qty - l.toSend() - l.returned }

// giveBack takes back to a warehouse some of what left, and gives what is refunded for them: what all that is back by now
// cost, less what was refunded before, so that the cents of rounding are not lost.
func (o *order) giveBack(l *line, qty Qty, to *warehouse) Money {
	to.shelf(l.product.sku).stock += qty
	l.returned += qty
	before := l.refunded
	l.refunded = o.bill().charged[l].times(int(l.returned), int(l.qty))
	return l.refunded - before
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l *line) bool { return l.returned > 0 })
}

func (o *order) refunded() Money {
	var all Money
	for _, l := range o.lines {
		all += l.refunded
	}
	return all
}

func (o *order) returnsReport() string {
	var b strings.Builder
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(&b, "returned %s %s %v\n", l.product.unit.write(l.returned), l.product.sku, l.refunded)
		}
	}
	return b.String()
}
