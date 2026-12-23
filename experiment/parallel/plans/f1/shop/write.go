package shop

// What the program writes. Each text has whole lines, with their "\n", and is "" when there is nothing to say.

// String gives it with its two decimals: 1.50, 0.05, -2.00.
func (m Money) String() string { panic("part 1") }

// Error gives "Ana Paz would owe 30.00, over 20.00".
func (e OverLimit) Error() string { panic("part 1") }

// writeEvents gives a line for each event, in their order.
func writeEvents(events []Event) string { panic("part 1") }

// writeStock gives what `stock` writes.
func writeStock(s Shop) string { panic("part 1") }

// writeOrder gives what `show` writes of the order n, which is already priced and whose bill is b: its first line, its lines, code
// (also when it takes 0: "code SPRING -0.00"), net, taxes, total, parcels and returns.
func writeOrder(n int, o Order, b Bill) string { panic("part 1") }

// writeOrderRow gives the line of `orders` for the order n.
func writeOrderRow(n int, o Order, total Money) string { panic("part 1") }

// writeBalance gives the line of `balance`; owes is less than 0 when it is the shop that owes.
func writeBalance(customer string, owes Money) string { panic("part 1") }
