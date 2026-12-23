package shop

import (
	"fmt"
	"strings"
)

// parcel is a part of an order that has left a warehouse.
type parcel struct {
	number int // in its order
	from   SKU
	items  []item // in the order of the lines of the order
}

type item struct {
	product *product
	qty     Qty
}

func (p parcel) String() string {
	items := make([]string, len(p.items))
	for i, it := range p.items {
		items[i] = fmt.Sprintf("%s %s", it.product.unit.write(it.qty), it.product.sku)
	}
	return fmt.Sprintf("parcel %d from %s: %s\n", p.number, p.from, strings.Join(items, ", "))
}
