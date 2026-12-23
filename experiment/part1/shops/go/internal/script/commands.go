package script

import "shop/internal/shop"

// action is a command that is well written: it does its work on a shop, and
// returns the lines that it answers.
type action func(*shop.Shop) ([]string, error)

// commands has, for each command, how to read its arguments. A reader does not
// have to look at whether they are right: parse does it after.
var commands = map[string]func(*args) action{
	"product":   readProduct,
	"bulk":      readBulk,
	"warehouse": readWarehouse,
	"receive":   readReceive,
	"move":      readMove,
	"stock":     readStock,
	"code":      readCode,
	"order":     readOrder,
	"add":       readAdd,
	"remove":    readRemove,
	"use":       readUse,
	"place":     readPlace,
	"ship":      readShip,
	"cancel":    readCancel,
	"return":    readReturn,
	"show":      readShow,
	"orders":    readOrders,
	"pay":       readPay,
	"limit":     readLimit,
	"balance":   readBalance,
	"customers": readCustomers,
}

// parse reads a line that has something.
func parse(line string) (action, error) {
	words, err := split(line)
	if err != nil {
		return nil, err
	}
	a := &args{words: words}
	read, ok := commands[a.plain()]
	if !ok {
		return nil, errBadCommand
	}
	run := read(a)
	if a.bad || a.more() {
		return nil, errBadCommand
	}
	return run, nil
}

// silent is the action of a command that answers nothing if all goes well.
func silent(do func(*shop.Shop) error) action {
	return func(s *shop.Shop) ([]string, error) { return nil, do(s) }
}

func readProduct(a *args) action {
	sku, name, price := a.sku(), a.name(), a.price()
	var tax shop.Percent
	kilo := a.skip("kg")
	if !kilo && a.more() {
		tax = a.percent()
		kilo = a.skip("kg")
	}
	unit := shop.Piece
	if kilo {
		unit = shop.Kilo
	}
	return silent(func(s *shop.Shop) error { return s.SetProduct(sku, name, price, tax, unit) })
}

func readBulk(a *args) action {
	sku, from, price := a.sku(), a.qty(), a.price()
	return silent(func(s *shop.Shop) error { return s.SetBulk(sku, from, price) })
}

func readWarehouse(a *args) action {
	w := a.warehouse()
	return silent(func(s *shop.Shop) error { return s.AddWarehouse(w) })
}

func readReceive(a *args) action {
	sku, qty, w := a.sku(), a.qty(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Receive(sku, qty, w)
		return placedLines(placed), err
	}
}

func readMove(a *args) action {
	sku, qty, from, to := a.sku(), a.qty(), a.warehouse(), a.warehouse()
	return silent(func(s *shop.Shop) error { return s.Move(sku, qty, from, to) })
}

func readStock(*args) action {
	return func(s *shop.Shop) ([]string, error) {
		return stockLines(s.Stock(), s.HasWarehouses()), nil
	}
}

func readCode(a *args) action {
	name, discount := a.code(), a.discount()
	var only []shop.SKU
	for a.more() {
		only = append(only, a.sku())
	}
	return silent(func(s *shop.Shop) error { return s.SetCode(name, discount, only) })
}

func readOrder(a *args) action {
	customer := a.name()
	return func(s *shop.Shop) ([]string, error) {
		return []string{newOrderLine(s.NewOrder(customer))}, nil
	}
}

func readAdd(a *args) action {
	n, sku, qty := a.order(), a.sku(), a.qty()
	return silent(func(s *shop.Shop) error { return s.Add(n, sku, qty) })
}

func readRemove(a *args) action {
	n, sku := a.order(), a.sku()
	return silent(func(s *shop.Shop) error { return s.Remove(n, sku) })
}

func readUse(a *args) action {
	n := a.order()
	if a.skip("none") {
		return silent(func(s *shop.Shop) error { return s.UseNoCode(n) })
	}
	code := a.code()
	return silent(func(s *shop.Shop) error { return s.UseCode(n, code) })
}

func readPlace(a *args) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		waitsFor, err := s.Place(n)
		if err != nil || waitsFor == "" {
			return nil, err
		}
		return []string{waitsLine(n, waitsFor)}, nil
	}
}

func readShip(a *args) action {
	n := a.order()
	if !a.more() {
		return func(s *shop.Shop) ([]string, error) {
			parcels, err := s.Ship(n)
			return parcelLines(parcels), err
		}
	}
	w := a.warehouse()
	return func(s *shop.Shop) ([]string, error) {
		parcel, err := s.ShipFrom(n, w)
		return parcelLines([]shop.Parcel{parcel}), err
	}
}

func readCancel(a *args) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		placed, err := s.Cancel(n)
		return placedLines(placed), err
	}
}

func readReturn(a *args) action {
	n, sku, qty, w := a.order(), a.sku(), a.qty(), a.warehouseOrMain()
	return func(s *shop.Shop) ([]string, error) {
		refund, placed, err := s.Return(n, sku, qty, w)
		return append([]string{refundLine(refund)}, placedLines(placed)...), err
	}
}

func readShow(a *args) action {
	n := a.order()
	return func(s *shop.Shop) ([]string, error) {
		o, err := s.Order(n)
		return orderLines(o), err
	}
}

func readOrders(a *args) action {
	var only shop.State // empty for all
	if a.more() {
		only = a.state()
	}
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, o := range s.Orders() {
			if only == "" || o.State == only {
				lines = append(lines, summaryLine(o))
			}
		}
		return lines, nil
	}
}

func readPay(a *args) action {
	customer, amount := a.name(), a.price()
	return silent(func(s *shop.Shop) error { return s.Pay(customer, amount) })
}

func readLimit(a *args) action {
	customer := a.name()
	var limit *shop.Money
	if !a.skip("none") {
		limit = new(a.amount())
	}
	return silent(func(s *shop.Shop) error { return s.SetLimit(customer, limit) })
}

func readBalance(a *args) action {
	customer := a.name()
	return func(s *shop.Shop) ([]string, error) {
		b, err := s.Balance(customer)
		return []string{balanceLine(b)}, err
	}
}

func readCustomers(*args) action {
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, b := range s.Balances() {
			lines = append(lines, balanceLine(b))
		}
		return lines, nil
	}
}
