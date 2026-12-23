package shop

// fixTerms sets the Terms of each line and the Discount of the order to those of today. It is for a draft that is about to
// stop being one, and does not change its state.
func (s *Shop) fixTerms(o *Order) { panic("part 2") }

// bill counts an order, and does not change it: a draft with the terms and the discount of today, and any other with those that
// it has. It counts the Qty of the lines, whatever was sent or returned. With no lines, all is 0.
func (s *Shop) bill(o *Order) Bill { panic("part 2") }
