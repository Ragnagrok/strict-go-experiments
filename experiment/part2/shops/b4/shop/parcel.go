package shop

import (
	"fmt"
	"strings"
)

// parcel is what left of an order from a warehouse at once.
type parcel struct {
	number int // in its order
	from   string
	items  []item // in the order of the lines of the order
}

type item struct {
	sku      string
	quantity Quantity
	measure  Measure
}

func (p parcel) String() string {
	var items []string
	for _, i := range p.items {
		items = append(items, fmt.Sprintf("%s %s", i.measure.write(i.quantity), i.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s", p.number, p.from, strings.Join(items, ", "))
}

func parcelLines(parcels []parcel) []string {
	var lines []string
	for _, p := range parcels {
		lines = append(lines, p.String())
	}
	return lines
}
