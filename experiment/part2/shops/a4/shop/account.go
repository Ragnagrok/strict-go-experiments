package shop

import "fmt"

// account is what the shop knows of a customer, who is anyone that has an order.
type account struct {
	name   string
	orders []*order // all of theirs, whatever their state
	paid   money
	limit  *money // the most that they may owe, or nil for no limit
}

func (s *Shop) account(customer string) (*account, error) {
	a, ok := s.accounts[customer]
	if !ok {
		return nil, fmt.Errorf("no customer %s", customer)
	}
	return a, nil
}

// refunded is what has been given back for what was returned of an order.
func (s *Shop) refunded(o *order) money {
	var sum money
	for i, l := range s.bill(o).lines {
		sum += l.refund(o.lines[i].returned)
	}
	return sum
}

// owed is what a customer owes, negative if it is the shop that owes them.
func (s *Shop) owed(a *account) money {
	sum := -a.paid
	for _, o := range a.orders {
		if o.isSold() {
			sum += s.bill(o).total - s.refunded(o)
		}
	}
	return sum
}

// checkLimit says if the customer may have one more order, that comes to that total.
func (s *Shop) checkLimit(a *account, total money) error {
	if a.limit == nil {
		return nil
	}
	if owed := s.owed(a) + total; owed > *a.limit {
		return fmt.Errorf("%s would owe %s, over %s", a.name, owed, *a.limit)
	}
	return nil
}

// balance is the line that balance and customers write.
func (s *Shop) balance(a *account) string {
	switch owed := s.owed(a); {
	case owed > 0:
		return fmt.Sprintf("%s owes %s\n", a.name, owed)
	case owed < 0:
		return fmt.Sprintf("%s is owed %s\n", a.name, -owed)
	default:
		return fmt.Sprintf("%s owes nothing\n", a.name)
	}
}
