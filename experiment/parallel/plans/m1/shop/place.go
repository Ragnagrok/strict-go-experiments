package shop

// place fixes the terms of the order, and reserves what it has, and it is Placed; or, if there is not enough, it is Waiting, the
// last of s.Waiting, and it writes `order 7 waits for APPLE`. Errors, which leave the draft as it was: `no order 7`,
// `order 7 is shipped`, `order 7 is empty`, `Ana Paz would owe 30.00, over 20.00` (also if it was going to wait).
func (s *Shop) place(c Place) (string, error) { panic("part 3") }

// placeWaiting looks once at each order of s.Waiting, from the first. One of which there is enough is reserved and Placed, with
// the terms that it has and without looking at the limit, and leaves s.Waiting. It gives a line `order 7 placed` for each.
func (s *Shop) placeWaiting() string { panic("part 3") }
