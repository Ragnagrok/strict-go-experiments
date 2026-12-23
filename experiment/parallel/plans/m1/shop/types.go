package shop

// Cents is money, in cents.
type Cents int64

// Qty is a quantity, in thousandths of a unit or of a kilo: 1000 is one.
type Qty int64

// State is what an order is, written as it is shown.
type State string

const (
	Draft     State = "draft"
	Waiting   State = "waiting"
	Placed    State = "placed"
	Sending   State = "sending"
	Shipped   State = "shipped"
	Cancelled State = "cancelled"
)

// Main is the warehouse that there is from the start.
const Main = "MAIN"

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	Products   map[string]*Product  // by SKU
	Codes      map[string]Discount  // by CODE
	Warehouses []*Warehouse         // in the order they were made: Main is the first
	Orders     []*Order             // the order n is at n-1
	Waiting    []*Order             // those in the state Waiting, from the one that began first
	Customers  map[string]*Customer // by name: those who have an order, whatever its state
}

type Product struct {
	SKU   string
	Name  string
	Price Cents // of a unit, or of a kilo
	Tax   int   // percent
	Kilo  bool  // sold by the kilo, and not by the unit; it never changes
	Bulk  []Bulk
}

// Bulk is the price of each in a line with this many or more. A product has one at most for each From, from the smallest.
type Bulk struct {
	From  Qty
	Price Cents
}

// Discount is what a code takes: a percent if Percent is not 0, and if it is, an Amount.
type Discount struct {
	Percent int
	Amount  Cents
	SKUs    []string // the products that it is for; with none, it is for all
}

type Warehouse struct {
	Name    string
	Shelves map[string]Shelf // by SKU; what is not in it has nothing
}

// Shelf is what a warehouse has of a product. What is free is There - Reserved.
type Shelf struct {
	There    Qty // with what is reserved
	Reserved Qty
}

type Customer struct {
	Name  string
	Paid  Cents
	Limit *Cents // nil if there is none
}

type Order struct {
	Number   int
	Customer string
	State    State
	Lines    []*Line // in the order they were added, one at most for each SKU
	Code     string  // that of its discount, or "" with none
	Discount Discount
	Parcels  []Parcel // the parcel n is at n-1
}

// Line is a line of an order. Its Terms, and the Discount of the order, mean nothing while the order is a draft, which is
// counted with those of today: fixTerms sets them when it stops being one, and then they do not change.
type Line struct {
	SKU      string
	Qty      Qty
	Terms    Terms
	Reserved map[*Warehouse]Qty // what is reserved for it and has not left; may be nil
	Sent     Qty                // what has left, in all the parcels, also what came back
	Returned Qty                // what came back
	Refunded Cents              // what was given back for it
}

// Terms are what a line is counted with.
type Terms struct {
	Name  string
	Price Cents // the one used, of the product or of its Bulk
	Tax   int
}

type Parcel struct {
	Warehouse string
	Items     []Item // in the order of the lines of the order, none with 0
}

type Item struct {
	SKU string
	Qty Qty
}

// Bill is what an order costs.
type Bill struct {
	Lines    []BillLine // one for each line of the order, in the same order
	Discount Cents      // all that the code takes, 0 or more
	Net      Cents      // of all the lines
	Taxes    []TaxSum   // one for each rate that a line has and is not 0, from the lowest, also if its sum is 0
	Total    Cents      // the net and the taxes
}

type BillLine struct {
	Terms Terms // those of today, if the order is a draft
	Cost  Cents // before the discount
	Net   Cents // after it
	Tax   Cents // so that what is paid for the line is Net + Tax
}

type TaxSum struct {
	Rate int
	Sum  Cents
}
