package script

import (
	"errors"

	"shop/internal/shop"
)

var errBadCommand = errors.New("bad command")

// parse reads a command. A line that is not of the form of any is errBadCommand.
func parse(line string) (command, error) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return nil, errBadCommand
	}
	a := &arguments{rest: words[1:], bad: false}
	c, err := parseArguments(words[0].text, a)
	if err != nil {
		return nil, err
	}
	if err := a.end(); err != nil {
		return nil, err
	}
	return c, nil
}

func parseArguments(name string, a *arguments) (command, error) {
	switch name {
	case "product":
		return setProduct{shop.Product{
			SKU: a.sku(), Name: a.name(), Price: a.moneyAboveZero(), Tax: a.tax(), Measure: a.measure(),
		}}, nil
	case "bulk":
		return setBulk{sku: a.sku(), from: a.quantity(), price: a.moneyAboveZero()}, nil
	case "code":
		return setCode{shop.Code{Name: shop.CodeName(a.code()), Discount: a.discount(), SKUs: a.skus()}}, nil
	case "warehouse":
		return addWarehouse{warehouse: a.warehouse()}, nil
	case "receive":
		return receive{sku: a.sku(), quantity: a.quantity(), warehouse: a.warehouseOrMain()}, nil
	case "move":
		return move{sku: a.sku(), quantity: a.quantity(), from: a.warehouse(), to: a.warehouse()}, nil
	case "stock":
		return stock{}, nil
	case "order":
		return newOrder{customer: a.name()}, nil
	case "add":
		return add{order: a.order(), sku: a.sku(), quantity: a.quantity()}, nil
	case "remove":
		return remove{order: a.order(), sku: a.sku()}, nil
	case "use":
		return use{order: a.order(), code: parseCodeOrNone(a)}, nil
	case "place":
		return place{order: a.order()}, nil
	case "ship":
		return parseShip(a), nil
	case "cancel":
		return cancel{order: a.order()}, nil
	case "return":
		return returnGoods{
			order: a.order(), sku: a.sku(), quantity: a.quantity(), warehouse: a.warehouseOrMain(),
		}, nil
	case "show":
		return show{order: a.order()}, nil
	case "orders":
		return parseOrders(a), nil
	case "pay":
		return pay{customer: a.name(), paid: a.moneyAboveZero()}, nil
	case "balance":
		return balance{customer: a.name()}, nil
	case "customers":
		return customers{}, nil
	case "limit":
		return parseLimit(a), nil
	default:
		return nil, errBadCommand
	}
}

func parseCodeOrNone(a *arguments) shop.CodeName {
	if a.take("none") {
		return shop.NoCode
	}
	return shop.CodeName(a.code())
}

func parseShip(a *arguments) command {
	order := a.order()
	if !a.more() {
		return ship{order: order}
	}
	return shipFrom{order: order, warehouse: a.warehouse()}
}

func parseOrders(a *arguments) command {
	if !a.more() {
		return orders{}
	}
	return ordersIn{state: a.state()}
}

func parseLimit(a *arguments) command {
	customer := a.name()
	if a.take("none") {
		return unlimit{customer: customer}
	}
	return limit{customer: customer, limit: a.money()}
}
