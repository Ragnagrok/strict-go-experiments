package shop

import "errors"

// Every value here is never changed once it is made: whoever wants another one copies the struct, and clones the map or the
// slice in which it changes something (maps.Clone, slices.Clone), at each level down to the change.

type (
	// Money is in cents.
	Money int64
	// Quantity is in thousandths, of a unit or of a kilo: 2.5 is 2500.
	Quantity int64
)

// Main is the warehouse that there is from the start.
const Main = "MAIN"

// Shop is all that there is. newShop gives the first one, in which no map is nil.
type Shop struct {
	Products   map[string]Product // by SKU
	Codes      map[string]Code    // by Code.Name
	Warehouses []string           // in the order in which they were made; the first is Main
	Stock      map[Location]Held  // what is not in it is Held{}
	Orders     []Order            // the order n is Orders[n-1]
	Waiting    []int              // the numbers of the orders in state Waiting, the one that began to wait first at the start
	Accounts   map[string]Account // by customer; what is not in it is Account{}. Who is a customer is in Orders, not here
}

type Product struct {
	Name  string
	Price Money // of a unit, or of a kilo
	Tax   int   // a percent
	Kilo  bool  // it is sold by the kilo
	Bulk  []Bulk
}

// Bulk is the price from a quantity on. Those of a product are from the smallest From to the largest, with no From twice.
type Bulk struct {
	From  Quantity
	Price Money
}

// Code is a discount: Percent, or Amount if Percent is 0. Code{} is none.
type Code struct {
	Name    string
	Percent int
	Amount  Money
	SKUs    []string // those that it is for; empty is all
}

type Location struct{ SKU, Warehouse string }

// Held is what there is in a location. What is free is There - Reserved.
type Held struct{ There, Reserved Quantity }

type Account struct {
	Paid    Money
	Limited bool
	Limit   Money // if Limited
}

// State is written as it is.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting"
	Placed    State = "placed"
	Sending   State = "sending"
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

// Order has, while it is a Draft, only the Name of its Code, and in its lines no Name, Price nor Tax: priced fills all that in with
// what it is today. In any other state they are there, and stay.
type Order struct {
	Customer string
	State    State
	Code     Code
	Lines    []Line // in the order they were added, with no SKU twice
	Parcels  []Parcel
}

type Line struct {
	SKU      string
	Quantity Quantity
	Kilo     bool // that of the product, which never changes: it is there in a Draft too

	Name  string
	Price Money // the one used, of the product or of bulk
	Tax   int

	Reserved map[string]Quantity // by warehouse, with none of 0; nil when nothing is reserved
	Sent     Quantity
	Returned Quantity
	Refunded Money // what was given back for all of Returned
}

// Parcel is one that left. The parcel n of an order is Parcels[n-1].
type Parcel struct {
	Warehouse string
	Items     []Item // in the order of the lines
}

type Item struct {
	SKU      string
	Quantity Quantity
	Kilo     bool
}

// Bill is what an order costs.
type Bill struct {
	Lines    []LineBill // one for each line of the order, in the same order
	Discount Money      // all that the code takes, 0 or more
	Net      Money
	Taxes    []Tax // one for each rate that a line has and is not 0, from the lowest, even if its Amount is 0
	Total    Money
}

type LineBill struct {
	Cost Money // before the discount
	Net  Money
	Tax  Money
}

type Tax struct {
	Rate   int
	Amount Money
}

// Command is a line of the input, already read.
type Command interface{ isCommand() }

type (
	Nothing    struct{} // a line of spaces, or a comment
	AddProduct struct {
		SKU, Name string
		Price     Money
		Tax       int // 0 when it is left out
		Kilo      bool
	}
	AddBulk struct {
		SKU   string
		From  Quantity
		Price Money
	}
	AddCode      struct{ Code Code }
	AddWarehouse struct{ Warehouse string }
	Receive      struct {
		SKU       string
		Quantity  Quantity
		Warehouse string // Main when it is left out
	}
	Move struct {
		SKU      string
		Quantity Quantity
		From, To string
	}
	ListStock struct{}

	NewOrder struct{ Customer string }
	AddLine  struct {
		Order    int
		SKU      string
		Quantity Quantity
	}
	RemoveLine struct {
		Order int
		SKU   string
	}
	UseCode struct {
		Order int
		Code  string // "" for none
	}
	PlaceOrder struct{ Order int }
	ShipOrder  struct {
		Order     int
		Warehouse string // "" when it is left out: all that is left to send
	}
	CancelOrder struct{ Order int }
	ReturnGoods struct {
		Order     int
		SKU       string
		Quantity  Quantity
		Warehouse string // Main when it is left out
	}
	ShowOrder  struct{ Order int }
	ListOrders struct{ State State } // "" for all

	Pay struct {
		Customer string
		Amount   Money
	}
	SetLimit struct {
		Customer string
		Limited  bool // false for none
		Limit    Money
	}
	ShowBalance   struct{ Customer string }
	ListCustomers struct{}
)

func (Nothing) isCommand()       {}
func (AddProduct) isCommand()    {}
func (AddBulk) isCommand()       {}
func (AddCode) isCommand()       {}
func (AddWarehouse) isCommand()  {}
func (Receive) isCommand()       {}
func (Move) isCommand()          {}
func (ListStock) isCommand()     {}
func (NewOrder) isCommand()      {}
func (AddLine) isCommand()       {}
func (RemoveLine) isCommand()    {}
func (UseCode) isCommand()       {}
func (PlaceOrder) isCommand()    {}
func (ShipOrder) isCommand()     {}
func (CancelOrder) isCommand()   {}
func (ReturnGoods) isCommand()   {}
func (ShowOrder) isCommand()     {}
func (ListOrders) isCommand()    {}
func (Pay) isCommand()           {}
func (SetLimit) isCommand()      {}
func (ShowBalance) isCommand()   {}
func (ListCustomers) isCommand() {}

// Event is something that a command says when it changes the shop. Each is a line.
type Event interface{ isEvent() }

type (
	OrderMade  struct{ Order int } // order 1
	ParcelSent struct {            // parcel 1 from MAIN: 2 APPLE, 1 PEN
		Number int
		Parcel Parcel
	}
	RefundGiven struct{ Amount Money } // refund 3.21
	OrderWaits  struct {               // order 7 waits for APPLE
		Order int
		SKU   string
	}
	OrderPlaced struct{ Order int } // order 7 placed: only of one that was waiting
)

func (OrderMade) isEvent()   {}
func (ParcelSent) isEvent()  {}
func (RefundGiven) isEvent() {}
func (OrderWaits) isEvent()  {}
func (OrderPlaced) isEvent() {}

// The errors, without the "error: " before them, which Run writes: fmt.Errorf(noOrder, 7).
var errBadCommand = errors.New("bad command")

const (
	noOrder         = "no order %d"
	noProduct       = "no product %s"
	noWarehouse     = "no warehouse %s"
	noCode          = "no code %s"
	noCustomer      = "no customer %s"
	warehouseExists = "warehouse %s exists"
	soldByKilo      = "%s is sold by the kilo"
	soldByUnit      = "%s is sold by the unit"
	notEnoughIn     = "not enough %s in %s"
	notEnoughSent   = "not enough %s was sent"
	orderIs         = "order %d is %s" // its State
	orderIsEmpty    = "order %d is empty"
	orderHasNo      = "order %d has no %s"
	orderNothingIn  = "order %d has nothing in %s"
	orderHasReturns = "order %d has returns"
)

// OverLimit is the error of an order with which the customer would owe more than their limit. Its text is in write.go.
type OverLimit struct {
	Customer    string
	Owes, Limit Money
}
