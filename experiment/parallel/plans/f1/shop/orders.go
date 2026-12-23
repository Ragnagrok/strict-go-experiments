package shop

// What happens to an order from the time it is placed. Each command gives the shop after it and what it says or, with an error, the
// same shop that it received and nothing. The errors are tried in the order in which they are listed.

// placeOrder prices the order and reserves what it has: it is then Placed, and says nothing. If there is not enough, it is Waiting, at the
// end of s.Waiting, with nothing reserved, and says OrderWaits. Errors: noOrder, orderIs if it is not a Draft, orderIsEmpty, and
// OverLimit, which is also for one that would wait.
func placeOrder(s Shop, c PlaceOrder) (Shop, []Event, error) { panic("part 3") }

// shipOrder sends what is reserved in the warehouse or, with none, in each that has some, in their order. The order is then Shipped if
// nothing is left to send, and Sending if not. It says a ParcelSent for each parcel. Errors: noOrder, noWarehouse, orderIs if it
// is neither Placed nor Sending, orderNothingIn.
func shipOrder(s Shop, c ShipOrder) (Shop, []Event, error) { panic("part 3") }

// cancelOrder ends the reservations. A Draft is priced and Cancelled; a Waiting one is Cancelled, and no longer in s.Waiting; a Placed one is
// Cancelled, with its lines as they were; one that is Sending is Shipped, and its lines are only what was sent, at the price they had.
// Whoever calls it looks then at the orders that wait. Errors: noOrder, orderIs if it is Shipped or Cancelled, orderHasReturns.
func cancelOrder(s Shop, c CancelOrder) (Shop, error) { panic("part 3") }

// returnGoods puts what comes back in the warehouse and says RefundGiven, also of 0. Whoever calls it looks then at the orders that wait.
// Errors: noOrder, noWarehouse, orderIs if it is neither Sending nor Shipped, orderHasNo, soldByUnit, notEnoughSent.
func returnGoods(s Shop, c ReturnGoods) (Shop, []Event, error) { panic("part 3") }

// placeWaiting looks once at each order of s.Waiting, from the first: one of which there is enough of every line is reserved, Placed and no
// longer in s.Waiting, and says OrderPlaced; the others go on waiting. Prices are not looked at again, nor is the limit.
func placeWaiting(s Shop) (Shop, []Event) { panic("part 3") }
