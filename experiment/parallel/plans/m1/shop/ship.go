package shop

// ship writes the parcels that it sends: `parcel 1 from MAIN: 2 APPLE, 1.25 kg PEAR`. The order is then Sending, or Shipped if
// nothing is left to send. Errors: `no order 7`, `no warehouse SOUTH`, `order 7 is draft` (if it is neither Placed nor Sending),
// `order 7 has nothing in SOUTH`.
func (s *Shop) ship(c Ship) (string, error) { panic("part 4") }

// cancel writes nothing, and does not look at the orders that wait. A draft gets its terms fixed; one that was Waiting leaves
// s.Waiting; what was reserved no longer is. The order is then Cancelled; but one that was Sending is Shipped, and its lines are
// only what was sent, with the terms they had. Errors: `no order 7`, `order 7 is shipped` (or cancelled), `order 7 has returns`.
func (s *Shop) cancel(c Cancel) (string, error) { panic("part 4") }
