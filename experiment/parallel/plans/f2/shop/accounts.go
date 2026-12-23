package shop

// owes is the total of the customer's orders that are waiting, placed, sending or shipped, less what was refunded of them, less what
// the customer paid. It is negative if they are owed. Without such orders nor payments it is 0.
func (s Shop) owes(customer string) Money { panic("part 2") }

// do adds to what they paid. It writes nothing. Error: "no customer Ana".
func (c Pay) do(s Shop) (Shop, string, error) { panic("part 2") }

// do writes "Ana Paz owes 12.30", "Ana Paz owes nothing" or "Ana Paz is owed 2.00". Error: "no customer Ana".
func (c Balance) do(s Shop) (Shop, string, error) { panic("part 2") }

// do writes the line of Balance for each customer, by name. No errors.
func (c ListCustomers) do(s Shop) (Shop, string, error) { panic("part 2") }

// do sets or takes away their limit. It writes nothing. Error: "no customer Ana".
func (c SetLimit) do(s Shop) (Shop, string, error) { panic("part 2") }
