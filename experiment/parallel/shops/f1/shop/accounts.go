package shop

import (
	"fmt"
	"maps"
	"slices"
)

// checkLimit gives the error OverLimit if the customer owes, with all that is in the shop, more than their limit, and nil if not or if
// they have none. Whoever places an order calls it with the shop in which it is already Placed or Waiting.
func checkLimit(s Shop, customer string) error {
	a := s.Accounts[customer]
	if !a.Limited {
		return nil
	}
	if owes := accountOwes(s, customer); owes > a.Limit {
		return OverLimit{Customer: customer, Owes: owes, Limit: a.Limit}
	}
	return nil
}

// accountOwes gives what the customer owes, less than 0 when it is the shop that owes.
func accountOwes(s Shop, customer string) Money {
	owes := -s.Accounts[customer].Paid
	for _, o := range s.Orders {
		if o.Customer == customer {
			owes += accountOfOrder(o)
		}
	}
	return owes
}

// accountOfOrder gives what is owed for the order, less what was given back.
func accountOfOrder(o Order) Money {
	switch o.State {
	case Waiting, Placed, Sending, Shipped:
	default:
		return 0
	}
	owes := bill(o).Total
	for _, l := range o.Lines {
		owes -= l.Refunded
	}
	return owes
}

// accountCheck gives the error noCustomer if the customer has no order, and nil if they have one.
func accountCheck(s Shop, customer string) error {
	if slices.ContainsFunc(s.Orders, func(o Order) bool { return o.Customer == customer }) {
		return nil
	}
	return fmt.Errorf(noCustomer, customer)
}

// accountPay adds what they paid. Error: noCustomer.
func accountPay(s Shop, c Pay) (Shop, error) {
	if err := accountCheck(s, c.Customer); err != nil {
		return s, err
	}
	a := s.Accounts[c.Customer]
	a.Paid += c.Amount
	return accountWith(s, c.Customer, a), nil
}

// accountLimit sets the limit, or takes it away. Error: noCustomer.
func accountLimit(s Shop, c SetLimit) (Shop, error) {
	if err := accountCheck(s, c.Customer); err != nil {
		return s, err
	}
	a := s.Accounts[c.Customer]
	a.Limited, a.Limit = c.Limited, c.Limit
	return accountWith(s, c.Customer, a), nil
}

func accountWith(s Shop, customer string, a Account) Shop {
	s.Accounts = maps.Clone(s.Accounts)
	s.Accounts[customer] = a
	return s
}

type accountBalance struct {
	Customer string
	Owes     Money
}

// accountBalances gives what each customer owes, in the order of their names.
func accountBalances(s Shop) []accountBalance {
	owes := map[string]Money{}
	for _, o := range s.Orders {
		owes[o.Customer] += accountOfOrder(o)
	}
	var balances []accountBalance
	for _, customer := range slices.Sorted(maps.Keys(owes)) {
		balances = append(balances, accountBalance{customer, owes[customer] - s.Accounts[customer].Paid})
	}
	return balances
}
