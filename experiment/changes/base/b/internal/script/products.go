package script

import "shop/internal/shop"

func readProduct(a *arguments) action {
	p := shop.Product{SKU: a.sku(), Name: a.name(), Price: a.moneyAboveZero(), Tax: a.tax(), Measure: a.measure()}
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.SetProduct(p)
	}
}

func readBulk(a *arguments) action {
	sku, from, price := a.sku(), a.quantity(), a.moneyAboveZero()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.SetBulk(sku, from, price)
	}
}

func readList(a *arguments) action {
	list, sku, price := shop.ListName(a.code()), a.sku(), a.moneyAboveZero()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.SetListPrice(list, sku, price)
	}
}

func readAssign(a *arguments) action {
	customer, list := a.name(), shop.NoList
	if !a.none() {
		list = shop.ListName(a.code())
	}
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Assign(customer, list)
	}
}

func readCode(a *arguments) action {
	code := shop.Code{Name: shop.CodeName(a.code()), Discount: a.discount(), SKUs: a.skus()}
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.SetCode(code)
	}
}
