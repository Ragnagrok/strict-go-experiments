package shop

import "shop/internal/amount"

// customer is who has an order.
type customer struct {
	name    string
	orders  []*order
	paid    amount.Money
	limited bool
	limit   amount.Money // the most that they may owe, if limited
}

// owes is what they owe, below 0 if it is the shop that owes them.
func (c *customer) owes() amount.Money {
	owed := -c.paid
	for _, o := range c.orders {
		owed += o.stage.due()
	}
	return owed
}

// mayOwe gives an error if, with this much more, they would owe more than their limit.
func (c *customer) mayOwe(more amount.Money) error {
	if !c.limited {
		return nil
	}
	if owed := c.owes() + more; owed > c.limit {
		return errOverLimit(c.name, owed, c.limit)
	}
	return nil
}
