package shop

import (
	"fmt"
	"slices"
	"strings"
)

// mainWarehouse is there from the start, and is where products arrive if no other is said.
const mainWarehouse SKU = "MAIN"

// shelf is what there is of a product, in a warehouse or in all of them together.
type shelf struct {
	stock    Qty
	reserved Qty // of the stock, by the orders that have not left
}

func (h shelf) free() Qty { return h.stock - h.reserved }

// write says it, of a product that is sold by that unit.
func (h shelf) write(u Unit) string {
	if h.reserved > 0 {
		return fmt.Sprintf("%s (%s reserved)", u.write(h.stock), u.write(h.reserved))
	}
	return u.write(h.stock)
}

type warehouse struct {
	name    SKU
	shelves map[SKU]*shelf
}

// shelf is that of a product, which is empty if none has arrived.
func (w *warehouse) shelf(sku SKU) *shelf {
	h := w.shelves[sku]
	if h == nil {
		h = &shelf{}
		w.shelves[sku] = h
	}
	return h
}

// warehouses are in the order in which they were made.
type warehouses []*warehouse

func (ws warehouses) find(name SKU) (*warehouse, bool) {
	i := slices.IndexFunc(ws, func(w *warehouse) bool { return w.name == name })
	if i < 0 {
		return nil, false
	}
	return ws[i], true
}

// chosen has only the one of that name, or all of them if it is "".
func (ws warehouses) chosen(name SKU) (warehouses, bool) {
	if name == "" {
		return ws, true
	}
	w, ok := ws.find(name)
	return warehouses{w}, ok
}

// add is false if there is one of that name.
func (ws *warehouses) add(name SKU) bool {
	if _, exists := ws.find(name); exists {
		return false
	}
	*ws = append(*ws, &warehouse{name: name, shelves: map[SKU]*shelf{}})
	return true
}

// total is what they have of a product together.
func (ws warehouses) total(sku SKU) shelf {
	var all shelf
	for _, w := range ws {
		h := w.shelf(sku)
		all.stock += h.stock
		all.reserved += h.reserved
	}
	return all
}

// reserve takes qty, which they have free together: all from the first that has it, or else what each has until it is enough.
func (ws warehouses) reserve(sku SKU, qty Qty) map[*warehouse]Qty {
	if i := slices.IndexFunc(ws, func(w *warehouse) bool { return w.shelf(sku).free() >= qty }); i >= 0 {
		ws = ws[i : i+1]
	}
	taken := map[*warehouse]Qty{}
	for _, w := range ws {
		h := w.shelf(sku)
		if n := min(qty, h.free()); n > 0 {
			h.reserved += n
			taken[w] = n
			qty -= n
		}
	}
	return taken
}

// report has the line of a product, and one for each warehouse that has any of it, if there are several.
func (ws warehouses) report(p *product) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", p.sku, ws.total(p.sku).write(p.unit))
	if len(ws) > 1 {
		for _, w := range ws {
			if h := w.shelf(p.sku); h.stock > 0 {
				fmt.Fprintf(&b, "  %s %s\n", w.name, h.write(p.unit))
			}
		}
	}
	return b.String()
}
