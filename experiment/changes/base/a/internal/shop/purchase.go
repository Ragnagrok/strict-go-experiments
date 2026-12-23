package shop

import "fmt"

// PurchaseState is where a purchase is in its life.
type PurchaseState string

const (
	Asked    PurchaseState = "asked"
	Arriving PurchaseState = "arriving" // a part has arrived
	Arrived  PurchaseState = "arrived"  // all that will come has
	Dropped  PurchaseState = "dropped"  // nothing came, nor will
)

// PurchaseStates are all those of a purchase.
var PurchaseStates = []PurchaseState{Asked, Arriving, Arrived, Dropped}

// supplier is who the shop buys from, of whom it only knows the name.
type supplier struct{}

type purchase struct {
	number   PurchaseNumber
	supplier string
	product  *product
	qty      Qty
	arrived  Qty // part of qty
	cost     Money
	to       WarehouseName
	state    PurchaseState
}

// checkOpen is an error if nothing more will arrive.
func (p *purchase) checkOpen() error {
	if p.state != Asked && p.state != Arriving {
		return fmt.Errorf("purchase %d is %s", p.number, p.state)
	}
	return nil
}

// coming is what has not arrived yet, and will.
func (p *purchase) coming() Qty {
	if p.checkOpen() != nil {
		return 0
	}
	return p.qty - p.arrived
}

// AddSupplier makes a supplier.
func (s *Shop) AddSupplier(name string) error {
	if _, ok := s.suppliers[name]; ok {
		return fmt.Errorf("supplier %s exists", name)
	}
	s.suppliers[name] = supplier{}
	return nil
}

// Buy asks a supplier for some of a product, at a cost for each, to come to a
// warehouse.
func (s *Shop) Buy(supplierName string, sku SKU, qty Qty, cost Money, to WarehouseName) (PurchaseNumber, error) {
	if _, err := find(s.suppliers, "supplier", supplierName); err != nil {
		return 0, err
	}
	p, err := s.product(sku)
	if err != nil {
		return 0, err
	}
	if err := s.checkWarehouse(to); err != nil {
		return 0, err
	}
	if err := p.checkQty(qty); err != nil {
		return 0, err
	}
	n := PurchaseNumber(len(s.purchases) + 1)
	s.purchases = append(s.purchases, &purchase{
		number: n, supplier: supplierName, product: p, qty: qty, cost: cost, to: to, state: Asked,
	})
	return n, nil
}

// Arrive adds a part of a purchase to its warehouse. It returns the orders that
// were waiting and are now placed.
func (s *Shop) Arrive(n PurchaseNumber, qty Qty) ([]OrderNumber, error) {
	p, err := s.purchase(n)
	if err != nil {
		return nil, err
	}
	if err := p.product.checkQty(qty); err != nil {
		return nil, err
	}
	if err := p.checkOpen(); err != nil {
		return nil, err
	}
	if left := p.coming(); qty > left {
		return nil, fmt.Errorf("purchase %d has only %s left", n, p.product.unit.Format(left))
	}
	return s.arrive(p, qty), nil
}

// ArriveAll is [Shop.Arrive] for all that has not arrived yet.
func (s *Shop) ArriveAll(n PurchaseNumber) ([]OrderNumber, error) {
	p, err := s.purchase(n)
	if err != nil {
		return nil, err
	}
	if err := p.checkOpen(); err != nil {
		return nil, err
	}
	return s.arrive(p, p.coming()), nil
}

func (s *Shop) arrive(p *purchase, qty Qty) []OrderNumber {
	p.arrived += qty
	p.state = Arriving
	if p.arrived == p.qty {
		p.state = Arrived
	}
	p.product.cost = &p.cost
	p.product.change(p.to, qty, Cause{"arrive", int(p.number)})
	return s.placeWaiting()
}

// Drop ends a purchase, which is then only for what has arrived.
func (s *Shop) Drop(n PurchaseNumber) error {
	p, err := s.purchase(n)
	if err != nil {
		return err
	}
	if err := p.checkOpen(); err != nil {
		return err
	}
	if p.arrived == 0 {
		p.state = Dropped
		return nil
	}
	p.state = Arrived
	p.qty = p.arrived
	return nil
}

// PurchaseSummary is a purchase in short.
type PurchaseSummary struct {
	Number   PurchaseNumber
	Supplier string
	State    PurchaseState
	Asked    Goods
	Arrived  Goods
	Cost     Money // of each
}

// Purchases are all the purchases, by number.
func (s *Shop) Purchases() []PurchaseSummary {
	all := make([]PurchaseSummary, len(s.purchases))
	for i, p := range s.purchases {
		all[i] = PurchaseSummary{
			Number: p.number, Supplier: p.supplier, State: p.state,
			Asked: p.product.goods(p.qty), Arrived: p.product.goods(p.arrived), Cost: p.cost,
		}
	}
	return all
}
