package shop

import "shop/internal/amount"

// Sale is what was sold of a product: what was sent, less what came back.
type Sale struct {
	SKU      SKU
	Measure  Measure
	Quantity amount.Quantity
	Paid     amount.Money // with discounts and taxes
	Net      amount.Money // without the taxes
	Cost     Cost         // of each
}

// Sales are those of each product of which some was ever sent, by SKU.
func (s *Shop) Sales() []Sale {
	sold := map[SKU][]lineSale{}
	for _, o := range s.orders {
		if a, ok := o.stage.(*agreement); ok {
			for _, l := range a.sales() {
				sold[l.sku] = append(sold[l.sku], l)
			}
		}
	}
	var sales []Sale
	for _, p := range s.sortedProducts() {
		if len(sold[p.SKU]) == 0 {
			continue
		}
		sale := Sale{SKU: p.SKU, Measure: p.Measure, Quantity: 0, Paid: 0, Net: 0, Cost: p.cost}
		for _, l := range sold[p.SKU] {
			sale.Quantity += l.quantity
			sale.Paid += l.paid
			sale.Net += l.net
		}
		sales = append(sales, sale)
	}
	return sales
}

// lineSale is what was sold of a line of an order.
type lineSale struct {
	sku      SKU
	quantity amount.Quantity
	paid     amount.Money
	net      amount.Money
}

// sales are those of each line of which something was sent.
func (a *agreement) sales() []lineSale {
	var sales []lineSale
	bill := a.bill()
	for i, l := range a.lines {
		if l.sent == 0 {
			continue
		}
		total, net, all := bill.Lines[i].Total(), bill.Lines[i].Net, l.item.Quantity
		sales = append(sales, lineSale{
			sku:      l.item.SKU,
			quantity: l.sent - l.returned,
			paid:     total.Share(l.sent, all) - l.refunded,
			net:      net.Share(l.sent, all) - net.Share(l.returned, all),
		})
	}
	return sales
}

// Worth is what there is of a product in all the warehouses, and what each cost.
type Worth struct {
	SKU      SKU
	Measure  Measure
	Quantity amount.Quantity
	Cost     Cost
}

// Value is the worth of each product of which there is any, by SKU.
func (s *Shop) Value() []Worth {
	var value []Worth
	for _, p := range s.sortedProducts() {
		if count := s.inventory.total(p.SKU).Count; count > 0 {
			value = append(value, Worth{SKU: p.SKU, Measure: p.Measure, Quantity: count, Cost: p.cost})
		}
	}
	return value
}

// Taxes are the sums of each rate of the orders that are owed, from the lowest.
func (s *Shop) Taxes() []RateTotal {
	var lines []BillLine
	for _, o := range s.orders {
		if a, ok := o.stage.(*agreement); ok && a.owed() {
			lines = append(lines, a.bill().Lines...)
		}
	}
	return totalRates(lines)
}

// Shortage is a product of which there will be less than its minimum.
type Shortage struct {
	SKU     SKU
	Measure Measure
	Free    amount.Quantity
	Coming  amount.Quantity
	Minimum amount.Quantity
}

// Shortages are those of all the products, by SKU.
func (s *Shop) Shortages() []Shortage {
	var shortages []Shortage
	for _, p := range s.sortedProducts() {
		if p.minimum == 0 {
			continue
		}
		free, coming := s.inventory.total(p.SKU).free(), s.coming(p)
		if free+coming < p.minimum {
			shortages = append(shortages,
				Shortage{SKU: p.SKU, Measure: p.Measure, Free: free, Coming: coming, Minimum: p.minimum})
		}
	}
	return shortages
}

// coming is how many of a product are on their way, in all the purchases.
func (s *Shop) coming(p *product) amount.Quantity {
	var coming amount.Quantity
	for _, bought := range s.purchases {
		if bought.product == p {
			coming += bought.coming()
		}
	}
	return coming
}
