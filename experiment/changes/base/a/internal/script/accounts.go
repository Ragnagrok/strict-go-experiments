package script

import (
	"fmt"

	"shop/internal/shop"
)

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
		account, err := s.Account(customer)
		return []string{balanceLine(account)}, err
	}
}

func readCustomers(*args) action {
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, account := range s.Accounts() {
			lines = append(lines, balanceLine(account))
		}
		return lines, nil
	}
}

func balanceLine(a shop.Account) string { return a.Customer + " " + balance(a.Owes) }

func balance(owes shop.Money) string {
	switch {
	case owes > 0:
		return fmt.Sprintf("owes %s", owes)
	case owes < 0:
		return fmt.Sprintf("is owed %s", -owes)
	}
	return "owes nothing"
}
