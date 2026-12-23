package script

import (
	"fmt"

	"shop/internal/amount"
	"shop/internal/shop"
)

func readPay(a *arguments) action {
	customer, paid := a.name(), a.moneyAboveZero()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Pay(customer, paid)
	}
}

func readLimit(a *arguments) action {
	customer := a.name()
	if a.none() {
		return func(s *shop.Shop) ([]string, error) {
			return nil, s.Unlimit(customer)
		}
	}
	limit := a.money()
	return func(s *shop.Shop) ([]string, error) {
		return nil, s.Limit(customer, limit)
	}
}

func readBalance(a *arguments) action {
	customer := a.name()
	return func(s *shop.Shop) ([]string, error) {
		account, err := s.Account(customer)
		if err != nil {
			return nil, err
		}
		return []string{balanceLine(account)}, nil
	}
}

func readCustomers(*arguments) action {
	return func(s *shop.Shop) ([]string, error) {
		var lines []string
		for _, account := range s.Accounts() {
			lines = append(lines, balanceLine(account))
		}
		return lines, nil
	}
}

func balanceLine(account shop.Account) string {
	return account.Customer + " " + balanceText(account.Owes)
}

func balanceText(owes amount.Money) string {
	switch {
	case owes > 0:
		return fmt.Sprintf("owes %s", owes)
	case owes < 0:
		return fmt.Sprintf("is owed %s", -owes)
	default:
		return "owes nothing"
	}
}
