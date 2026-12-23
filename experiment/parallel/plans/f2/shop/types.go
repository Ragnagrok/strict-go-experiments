package shop

// Money is in cents.
type Money int64

// Qty is in thousandths of a unit or of a kilo.
type Qty int64

// one is the Qty of a unit, or of a kilo: what is sold by the unit has only multiples of it.
const one Qty = 1000

// mainWarehouse is the one there is from the start.
const mainWarehouse = "MAIN"

// Shop is all that there is. It is a value: nothing changes a Shop, nor a map or slice in it; a change is a new one.
// Its maps are never nil.
type Shop struct {
	Products   map[string]Product // by SKU
	Warehouses []string           // in the order they were made, mainWarehouse first
	Stock      Stock
	Codes      map[string]Code    // by name
	Orders     []Order            // order n is Orders[n-1]
	Waiting    []int              // the numbers of the orders in state Waiting, first the one that began to wait first
	Accounts   map[string]Account // by customer: one for each name that has an order, and no other
}

type Product struct {
	Name  string
	Price Money // of a unit or a kilo, without tax
	Tax   int   // percent
	Kilo  bool  // sold by the kilo; if not, by the unit
	Bulk  []Bulk
}

// Bulk is the price in a line of From or more. In a Product they go from the lowest From, each From once.
type Bulk struct {
	From  Qty
	Price Money
}

// Code is a discount: a Percent or, if that is 0, an Amount.
type Code struct {
	Name    string // "" is no code
	Percent int
	Amount  Money
	SKUs    []string // the products that it is for; none is all
}

// Account is what a customer paid and may owe. What they owe comes from their orders: see Shop.owes.
type Account struct {
	Paid    Money
	Limited bool
	Limit   Money // if Limited
}

// Stock says what there is in each spot. A spot that is not in it has nothing.
type Stock map[Spot]Level

type Spot struct{ SKU, Warehouse string }

// Level counts in There also what is Reserved. What is free is There - Reserved.
type Level struct{ There, Reserved Qty }

type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting"
	Placed    State = "placed"
	Sending   State = "sending"
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

// Order has its terms (Name, Price, Tax and Kilo of each line, and all of Code but its Name) fixed when it stops being a draft.
// Those of a draft mean nothing until Shop.today fills them.
type Order struct {
	Number   int
	Customer string
	State    State
	Lines    []Line // in the order they were added, each SKU once
	Code     Code
	Reserved []Reservation // what is reserved now: only if Placed or Sending
	Parcels  []Parcel      // parcel n is Parcels[n-1]
}

type Line struct {
	SKU string
	Qty Qty

	Name  string
	Price Money // the one used: that of the product, or of its bulk
	Tax   int
	Kilo  bool

	Returned Qty   // all that came back
	Refunded Money // all that was given back for it
}

type Reservation struct {
	Spot Spot
	Qty  Qty
}

type Parcel struct {
	From  string // the warehouse
	Items []Item // in the order of the order's lines
}

type Item struct {
	SKU string
	Qty Qty
}

// Bill is what an order costs.
type Bill struct {
	Lines    []LineBill // one for each line of the order, in the same order
	Discount Money      // all that the code takes
	Net      Money
	Taxes    []RateTax // one for each rate of the lines that is not 0, from the lowest, also when its Tax is 0.00
	Total    Money     // Net and Taxes
}

// LineBill has Net = Cost - Discount. What is paid for the line is Net + Tax.
type LineBill struct{ Cost, Discount, Net, Tax Money }

type RateTax struct {
	Rate int
	Tax  Money
}
