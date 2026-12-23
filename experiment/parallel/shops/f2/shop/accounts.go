package shop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// owes is the total of the customer's orders that are waiting, placed, sending or shipped, less what was refunded of them, less what
// the customer paid. It is negative if they are owed. Without such orders nor payments it is 0.
func (s Shop) owes(customer string) Money {
	owed := -s.Accounts[customer].Paid
	for _, o := range s.Orders {
		if o.Customer != customer {
			continue
		}
		switch o.State {
		case Waiting, Placed, Sending, Shipped:
			owed += o.bill().Total
			for _, l := range o.Lines {
				owed -= l.Refunded
			}
		}
	}
	return owed
}

// do adds to what they paid. It writes nothing. Error: "no customer Ana".
func (c Pay) do(s Shop) (Shop, string, error) {
	account, err := s.stockAccount(c.Customer)
	if err != nil {
		return s, "", err
	}
	account.Paid += c.Amount
	return s.stockWithAccount(c.Customer, account), "", nil
}

// do writes "Ana Paz owes 12.30", "Ana Paz owes nothing" or "Ana Paz is owed 2.00". Error: "no customer Ana".
func (c Balance) do(s Shop) (Shop, string, error) {
	if _, err := s.stockAccount(c.Customer); err != nil {
		return s, "", err
	}
	return s, s.stockBalance(c.Customer), nil
}

// do writes the line of Balance for each customer, by name. No errors.
func (c ListCustomers) do(s Shop) (Shop, string, error) {
	var text strings.Builder
	for _, customer := range slices.Sorted(maps.Keys(s.Accounts)) {
		text.WriteString(s.stockBalance(customer))
	}
	return s, text.String(), nil
}

// do sets or takes away their limit. It writes nothing. Error: "no customer Ana".
func (c SetLimit) do(s Shop) (Shop, string, error) {
	account, err := s.stockAccount(c.Customer)
	if err != nil {
		return s, "", err
	}
	account.Limited, account.Limit = c.Limited, c.Limit
	return s.stockWithAccount(c.Customer, account), "", nil
}

// stockAccount is the account of that customer. Error: "no customer Ana".
func (s Shop) stockAccount(customer string) (Account, error) {
	account, ok := s.Accounts[customer]
	if !ok {
		return Account{}, fmt.Errorf("no customer %s", customer)
	}
	return account, nil
}

func (s Shop) stockWithAccount(customer string, account Account) Shop {
	s.Accounts = maps.Clone(s.Accounts)
	s.Accounts[customer] = account
	return s
}

// stockBalance is the line of Balance, with its "\n".
func (s Shop) stockBalance(customer string) string {
	switch owed := s.owes(customer); {
	case owed > 0:
		return fmt.Sprintf("%s owes %s\n", customer, owed.String())
	case owed < 0:
		return fmt.Sprintf("%s is owed %s\n", customer, (-owed).String())
	}
	return fmt.Sprintf("%s owes nothing\n", customer)
}
