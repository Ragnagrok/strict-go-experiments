package shop

import (
	"fmt"

	"shop/internal/amount"
)

func errNoOrder(n OrderNumber) error {
	return fmt.Errorf("no order %d", n)
}

func errNoProduct(sku SKU) error {
	return fmt.Errorf("no product %s", sku)
}

func errNoWarehouse(w Warehouse) error {
	return fmt.Errorf("no warehouse %s", w)
}

func errNoCode(code CodeName) error {
	return fmt.Errorf("no code %s", code)
}

func errNoCustomer(name string) error {
	return fmt.Errorf("no customer %s", name)
}

func errWarehouseExists(w Warehouse) error {
	return fmt.Errorf("warehouse %s exists", w)
}

func errSoldBy(sku SKU, measure Measure) error {
	return fmt.Errorf("%s is sold by the %s", sku, measure)
}

func errOrderIs(n OrderNumber, state State) error {
	return fmt.Errorf("order %d is %s", n, state)
}

func errOrderEmpty(n OrderNumber) error {
	return fmt.Errorf("order %d is empty", n)
}

func errOrderHasNo(n OrderNumber, sku SKU) error {
	return fmt.Errorf("order %d has no %s", n, sku)
}

func errNothingIn(n OrderNumber, w Warehouse) error {
	return fmt.Errorf("order %d has nothing in %s", n, w)
}

func errHasReturns(n OrderNumber) error {
	return fmt.Errorf("order %d has returns", n)
}

func errNotEnoughIn(sku SKU, w Warehouse) error {
	return fmt.Errorf("not enough %s in %s", sku, w)
}

func errNotEnoughSent(sku SKU) error {
	return fmt.Errorf("not enough %s was sent", sku)
}

func errOverLimit(name string, owed, limit amount.Money) error {
	return fmt.Errorf("%s would owe %s, over %s", name, owed, limit)
}
