package shop

// ship writes the text of each parcel that it sends. Errors: `no order 7`, `no warehouse SOUTH`, `order 7 is draft` (if it is
// neither placed nor sending), `order 7 has nothing in SOUTH`.
func (s *Shop) ship(c Ship) (string, error) { panic("part 4") }

// text is the line of a parcel, with its "\n": `parcel 1 from MAIN: 2 APPLE, 1.25 kg PEAR`.
func (p parcel) text(number int) string { panic("part 4") }
