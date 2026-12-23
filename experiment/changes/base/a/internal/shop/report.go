package shop

// Sales is what was sent of the products, less what came back.
type Sales struct {
	Products []ProductSales // those of which some was ever sent, by SKU
	Total    Money          // the sum of what was paid
}

// ProductSales is what was sold of a product in all the orders.
type ProductSales struct {
	Goods
	Paid Money  // with discounts and taxes
	Net  Money  // without the taxes
	Cost *Money // what the shop pays for as much today; nil if it is not known
}

// Sales counts what was sold.
func (s *Shop) Sales() Sales {
	sold := map[*product]ProductSales{}
	for _, o := range s.orders {
		if !o.state.hasSent() {
			continue
		}
		bill := s.bill(o)
		for i, l := range o.lines {
			if l.sent == 0 {
				continue
			}
			cost, sum := bill.Lines[i], sold[l.product]
			sum.Qty += l.sent - l.returned
			sum.Paid += cost.paid().share(l.sent, l.qty) - l.refunded
			sum.Net += cost.Net.share(l.sent, l.qty) - cost.Net.share(l.returned, l.qty)
			sold[l.product] = sum
		}
	}

	var sales Sales
	for _, p := range s.productsBySKU() {
		sum, ok := sold[p]
		if !ok {
			continue
		}
		sum.Goods = p.goods(sum.Qty)
		sum.Cost = p.costOf(sum.Qty)
		sales.Products = append(sales.Products, sum)
		sales.Total += sum.Paid
	}
	return sales
}

// Value is what all that is in the warehouses is worth.
type Value struct {
	Products []ProductValue // those of which there is any, by SKU
	Total    Money          // of those whose cost is known
	Unknown  int            // how many are not in the total
}

// ProductValue is what there is of a product, and what it is worth.
type ProductValue struct {
	Goods
	Worth *Money // by its cost; nil if it is not known
}

// Value counts what there is by its cost.
func (s *Shop) Value() Value {
	var value Value
	for _, p := range s.productsBySKU() {
		onHand := p.total().OnHand
		if onHand == 0 {
			continue
		}
		worth := p.costOf(onHand)
		value.Products = append(value.Products, ProductValue{p.goods(onHand), worth})
		if worth == nil {
			value.Unknown++
		} else {
			value.Total += *worth
		}
	}
	return value
}

// Taxes are those of all the orders that are owed, from the lowest rate.
func (s *Shop) Taxes() []Tax {
	sums := taxes{}
	for _, o := range s.orders {
		if !o.state.isOwed() {
			continue
		}
		for _, t := range s.bill(o).Taxes {
			sums.add(t)
		}
	}
	return sums.byRate()
}

// Shortage is a product of which there will be less than its minimum.
type Shortage struct {
	SKU                   SKU
	Unit                  Unit
	Free, Coming, Minimum Qty
}

// Shortages are the products that are short, by SKU.
func (s *Shop) Shortages() []Shortage {
	coming := map[*product]Qty{}
	for _, p := range s.purchases {
		coming[p.product] += p.coming()
	}
	var short []Shortage
	for _, p := range s.productsBySKU() {
		if free := p.total().free(); free+coming[p] < p.minimum {
			short = append(short, Shortage{p.sku, p.unit, free, coming[p], p.minimum})
		}
	}
	return short
}
