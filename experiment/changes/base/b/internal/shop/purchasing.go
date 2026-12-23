package shop

import "shop/internal/amount"

// AddSupplier makes a supplier.
func (s *Shop) AddSupplier(name string) error {
	if s.suppliers[name] {
		return errSupplierExists(name)
	}
	s.suppliers[name] = true
	return nil
}

func (s *Shop) purchase(n PurchaseNumber) (*purchase, error) {
	if n < 1 || int(n) > len(s.purchases) {
		return nil, errNoPurchase(n)
	}
	return s.purchases[n-1], nil
}

// Buy asks a supplier for this many of a product, at what each costs, to come to a warehouse.
func (s *Shop) Buy(supplier string, sku SKU, q amount.Quantity, cost amount.Money, w Warehouse) (PurchaseNumber, error) {
	if !s.suppliers[supplier] {
		return 0, errNoSupplier(supplier)
	}
	p, err := s.product(sku)
	if err != nil {
		return 0, err
	}
	if err := s.warehouse(w); err != nil {
		return 0, err
	}
	if err := p.accepts(q); err != nil {
		return 0, err
	}
	n := PurchaseNumber(len(s.purchases) + 1)
	s.purchases = append(s.purchases, &purchase{
		number:    n,
		supplier:  supplier,
		product:   p,
		warehouse: w,
		cost:      cost,
		quantity:  q,
		arrived:   0,
		dropped:   false,
	})
	return n, nil
}

// Arrive puts in its warehouse this many of a purchase. It gives the orders that waited and are now placed.
func (s *Shop) Arrive(n PurchaseNumber, q amount.Quantity) ([]OrderNumber, error) {
	p, err := s.purchase(n)
	if err != nil {
		return nil, err
	}
	if err := p.product.accepts(q); err != nil {
		return nil, err
	}
	if err := p.onItsWay(); err != nil {
		return nil, err
	}
	if left := p.coming(); left < q {
		return nil, errOnlyLeft(n, left, p.product.Measure)
	}
	return s.arrive(p, q), nil
}

// ArriveAll is Arrive with all that is on its way.
func (s *Shop) ArriveAll(n PurchaseNumber) ([]OrderNumber, error) {
	p, err := s.purchase(n)
	if err != nil {
		return nil, err
	}
	if err := p.onItsWay(); err != nil {
		return nil, err
	}
	return s.arrive(p, p.coming()), nil
}

func (s *Shop) arrive(p *purchase, q amount.Quantity) []OrderNumber {
	p.arrived += q
	p.product.cost = Cost{Known: true, Each: p.cost}
	s.inventory.change(place{sku: p.product.SKU, warehouse: p.warehouse}, q, Arrived{Purchase: p.number})
	return s.placeWaiting()
}

// Drop ends a purchase with what has arrived of it.
func (s *Shop) Drop(n PurchaseNumber) error {
	p, err := s.purchase(n)
	if err != nil {
		return err
	}
	if err := p.onItsWay(); err != nil {
		return err
	}
	if p.arrived == 0 {
		p.dropped = true
	} else {
		p.quantity = p.arrived
	}
	return nil
}

// PurchaseView is a purchase as it is seen now.
type PurchaseView struct {
	Number   PurchaseNumber
	Supplier string
	State    PurchaseState
	SKU      SKU
	Measure  Measure
	Quantity amount.Quantity
	Arrived  amount.Quantity
	Cost     amount.Money // of each
}

// Purchases are all the purchases, by number.
func (s *Shop) Purchases() []PurchaseView {
	views := make([]PurchaseView, 0, len(s.purchases))
	for _, p := range s.purchases {
		views = append(views, PurchaseView{
			Number:   p.number,
			Supplier: p.supplier,
			State:    p.state(),
			SKU:      p.product.SKU,
			Measure:  p.product.Measure,
			Quantity: p.quantity,
			Arrived:  p.arrived,
			Cost:     p.cost,
		})
	}
	return views
}
