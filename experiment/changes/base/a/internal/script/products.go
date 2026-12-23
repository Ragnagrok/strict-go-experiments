package script

import "shop/internal/shop"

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

func readList(a *args) action {
	list, sku, price := a.list(), a.sku(), a.price()
	return silent(func(s *shop.Shop) error { return s.SetListPrice(list, sku, price) })
}

func readAssign(a *args) action {
	customer := a.name()
	if a.skip("none") {
		return silent(func(s *shop.Shop) error { return s.AssignNoList(customer) })
	}
	list := a.list()
	return silent(func(s *shop.Shop) error { return s.AssignList(customer, list) })
}

func readCode(a *args) action {
	name, discount := a.code(), a.discount()
	var only []shop.SKU
	for a.more() {
		only = append(only, a.sku())
	}
	return silent(func(s *shop.Shop) error { return s.SetCode(name, discount, only) })
}
