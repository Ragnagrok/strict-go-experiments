package shop

// pay writes nothing. Error: `no customer Ana`.
func (s *Shop) pay(c Pay) (string, error) { panic("part 2") }

// balance writes the line of a customer: `Ana owes 12.30`, `Ana owes nothing` or `Ana is owed 2.00`.
// Error: `no customer Ana`.
func (s *Shop) balance(c Balance) (string, error) { panic("part 2") }

// listCustomers writes the line of balance for each customer, by name. It has no errors.
func (s *Shop) listCustomers() (string, error) { panic("part 2") }

// setLimit writes nothing. Error: `no customer Ana`.
func (s *Shop) setLimit(c SetLimit) (string, error) { panic("part 2") }

// owes is the total of the orders of a customer that are waiting, placed, sending or shipped, less what was refunded and
// what they paid. It is negative if they are owed. The customer has to be there.
func (s *Shop) owes(name string) Money { panic("part 2") }
