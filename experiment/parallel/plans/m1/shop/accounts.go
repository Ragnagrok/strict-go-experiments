package shop

// pay writes nothing. Error: `no customer Ana`.
func (s *Shop) pay(c Pay) (string, error) { panic("part 3") }

// showBalance writes `Ana Paz owes 12.30`, `Ana Paz owes nothing` or `Ana Paz is owed 2.00`. Error: `no customer Ana`.
func (s *Shop) showBalance(c ShowBalance) (string, error) { panic("part 3") }

// listCustomers writes the line of showBalance for each customer, by name. It has no errors.
func (s *Shop) listCustomers(ListCustomers) (string, error) { panic("part 3") }

// setLimit writes nothing. Error: `no customer Ana`.
func (s *Shop) setLimit(c SetLimit) (string, error) { panic("part 3") }
