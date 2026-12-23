package shop

import (
	"fmt"
	"strings"
)

// parcel is what an order sends, or has still to send, from a warehouse.
type parcel struct {
	from  Warehouse
	lines []line // in the order of those of the order
}

// written is the line for the parcel with this number in its order.
func (p parcel) written(number int) string {
	var items []string
	for _, l := range p.lines {
		items = append(items, fmt.Sprintf("%s %s", l.howMany(), l.sku))
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", number, p.from, strings.Join(items, ", "))
}
