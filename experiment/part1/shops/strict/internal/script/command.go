package script

import (
	"shop/internal/amount"
	"shop/internal/shop"
)

// command is a line that was understood.
type command interface {
	// run does it, and gives the lines that it answers. If it gives an error, it changed nothing.
	run(s *shop.Shop) ([]string, error)
}

type setProduct struct{ product shop.Product }

func (c setProduct) run(s *shop.Shop) ([]string, error) {
	return nil, s.SetProduct(c.product)
}

type setBulk struct {
	sku   shop.SKU
	from  amount.Quantity
	price amount.Money
}

func (c setBulk) run(s *shop.Shop) ([]string, error) {
	return nil, s.SetBulk(c.sku, c.from, c.price)
}

type setCode struct{ code shop.Code }

func (c setCode) run(s *shop.Shop) ([]string, error) {
	return nil, s.SetCode(c.code)
}

type addWarehouse struct{ warehouse shop.Warehouse }

func (c addWarehouse) run(s *shop.Shop) ([]string, error) {
	return nil, s.AddWarehouse(c.warehouse)
}

type receive struct {
	sku       shop.SKU
	quantity  amount.Quantity
	warehouse shop.Warehouse
}

func (c receive) run(s *shop.Shop) ([]string, error) {
	placed, err := s.Receive(c.sku, c.quantity, c.warehouse)
	if err != nil {
		return nil, err
	}
	return placedLines(placed), nil
}

type move struct {
	sku      shop.SKU
	quantity amount.Quantity
	from, to shop.Warehouse
}

func (c move) run(s *shop.Shop) ([]string, error) {
	return nil, s.Move(c.sku, c.quantity, c.from, c.to)
}

type stock struct{}

func (c stock) run(s *shop.Shop) ([]string, error) {
	return stockLines(s.Stock()), nil
}

type newOrder struct{ customer string }

func (c newOrder) run(s *shop.Shop) ([]string, error) {
	return []string{newOrderLine(s.NewOrder(c.customer))}, nil
}

type add struct {
	order    shop.OrderNumber
	sku      shop.SKU
	quantity amount.Quantity
}

func (c add) run(s *shop.Shop) ([]string, error) {
	return nil, s.Add(c.order, c.sku, c.quantity)
}

type remove struct {
	order shop.OrderNumber
	sku   shop.SKU
}

func (c remove) run(s *shop.Shop) ([]string, error) {
	return nil, s.Remove(c.order, c.sku)
}

type use struct {
	order shop.OrderNumber
	code  shop.CodeName
}

func (c use) run(s *shop.Shop) ([]string, error) {
	return nil, s.Use(c.order, c.code)
}

type place struct{ order shop.OrderNumber }

func (c place) run(s *shop.Shop) ([]string, error) {
	placement, err := s.Place(c.order)
	if err != nil {
		return nil, err
	}
	if placement.Waits {
		return []string{waitsLine(c.order, placement.WaitsFor)}, nil
	}
	return nil, nil
}

type ship struct{ order shop.OrderNumber }

func (c ship) run(s *shop.Shop) ([]string, error) {
	parcels, err := s.Ship(c.order)
	if err != nil {
		return nil, err
	}
	return parcelLines(parcels), nil
}

type shipFrom struct {
	order     shop.OrderNumber
	warehouse shop.Warehouse
}

func (c shipFrom) run(s *shop.Shop) ([]string, error) {
	parcel, err := s.ShipFrom(c.order, c.warehouse)
	if err != nil {
		return nil, err
	}
	return []string{parcelLine(parcel)}, nil
}

type cancel struct{ order shop.OrderNumber }

func (c cancel) run(s *shop.Shop) ([]string, error) {
	placed, err := s.Cancel(c.order)
	if err != nil {
		return nil, err
	}
	return placedLines(placed), nil
}

type returnGoods struct {
	order     shop.OrderNumber
	sku       shop.SKU
	quantity  amount.Quantity
	warehouse shop.Warehouse
}

func (c returnGoods) run(s *shop.Shop) ([]string, error) {
	refund, err := s.Return(c.order, c.sku, c.quantity, c.warehouse)
	if err != nil {
		return nil, err
	}
	return append([]string{refundLine(refund.Amount)}, placedLines(refund.Placed)...), nil
}

type show struct{ order shop.OrderNumber }

func (c show) run(s *shop.Shop) ([]string, error) {
	order, err := s.Order(c.order)
	if err != nil {
		return nil, err
	}
	return showLines(order), nil
}

type orders struct{}

func (c orders) run(s *shop.Shop) ([]string, error) {
	var lines []string
	for _, order := range s.Orders() {
		lines = append(lines, orderLine(order))
	}
	return lines, nil
}

type ordersIn struct{ state shop.State }

func (c ordersIn) run(s *shop.Shop) ([]string, error) {
	var lines []string
	for _, order := range s.Orders() {
		if order.State == c.state {
			lines = append(lines, orderLine(order))
		}
	}
	return lines, nil
}

type pay struct {
	customer string
	paid     amount.Money
}

func (c pay) run(s *shop.Shop) ([]string, error) {
	return nil, s.Pay(c.customer, c.paid)
}

type balance struct{ customer string }

func (c balance) run(s *shop.Shop) ([]string, error) {
	b, err := s.Balance(c.customer)
	if err != nil {
		return nil, err
	}
	return []string{balanceLine(b)}, nil
}

type customers struct{}

func (c customers) run(s *shop.Shop) ([]string, error) {
	var lines []string
	for _, b := range s.Balances() {
		lines = append(lines, balanceLine(b))
	}
	return lines, nil
}

type limit struct {
	customer string
	limit    amount.Money
}

func (c limit) run(s *shop.Shop) ([]string, error) {
	return nil, s.Limit(c.customer, c.limit)
}

type unlimit struct{ customer string }

func (c unlimit) run(s *shop.Shop) ([]string, error) {
	return nil, s.Unlimit(c.customer)
}
