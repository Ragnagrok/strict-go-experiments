package shop

import (
	"fmt"
	"slices"
	"strings"
)

// sent is how many of a line have left, with those that came back.
func (l line) sent() Qty { return l.qty - l.held.total() }

// giveBack takes back some of what was sent of a line, and is what is given back for them. It is counted on all that has
// come back by now, so that the cents of each return add up to what the line cost.
func (l *line) giveBack(qty Qty) Money {
	l.returned += qty
	before := l.refunded
	l.refunded = l.charged().share(l.returned, l.qty)
	return l.refunded - before
}

func (o *order) hasReturns() bool {
	return slices.ContainsFunc(o.lines, func(l line) bool { return l.returned > 0 })
}

// writeReturns has a line for each product of an order that has come back.
func (o *order) writeReturns(b *strings.Builder) {
	for _, l := range o.lines {
		if l.returned > 0 {
			fmt.Fprintf(b, "returned %s %s %s\n", l.unit.text(l.returned), l.sku, l.refunded)
		}
	}
}
