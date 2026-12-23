package shop

// Money is in cents.
type Money int64

// Qty is in thousandths, of a unit or of a kilo.
type Qty int64

const one Qty = 1000

// Shop changes with each command, and one that fails leaves it as it was.
type Shop struct {
	products   map[string]*product  // by SKU
	warehouses []*warehouse         // in the order they were made: the first is MAIN
	codes      map[string]discount  // by CODE
	orders     []*order             // order n is at n-1
	waiting    []*order             // those in the state waiting, from the one that began first
	customers  map[string]*customer // by name: whoever has an order
}

const mainWarehouse = "MAIN"

type product struct {
	sku   string
	name  string
	price Money
	tax   int // percent
	kg    bool
	bulk  map[Qty]Money // the price from each quantity; it is never nil
}

type warehouse struct {
	name  string
	stock map[string]stock // by SKU; one that is not there is the zero stock
}

// stock is what a warehouse has of a product: reserved is a part of has.
type stock struct{ has, reserved Qty }

// discount is a percent, or an amount if percent is 0.
type discount struct {
	percent int
	amount  Money
	skus    []string // what it is for: everything, if there are none
}

type customer struct {
	orders  []*order // all of theirs, by number
	paid    Money
	limited bool
	limit   Money // if limited
}

type state string

const (
	draft     state = "draft"
	waiting   state = "waiting"
	placed    state = "placed"
	sending   state = "sending"
	shipped   state = "shipped"
	cancelled state = "cancelled"
)

type order struct {
	number   int
	customer string
	state    state
	lines    []*line  // in the order they were added, one for each SKU
	code     string   // "" for none
	discount discount // that of the code when the order stopped being a draft: see freeze
	parcels  []parcel // parcel n is at n-1
}

type line struct {
	sku      string
	qty      Qty
	terms    terms          // those of when the order stopped being a draft: see freeze
	reserved map[string]Qty // by the name of the warehouse, only those with some; it may be nil
	sent     Qty            // in all the parcels, also what came back later
	returned Qty
	refunded Money // for all that was returned
}

// terms is how a line is sold.
type terms struct {
	name  string
	price Money // the one used: of the product, or of its bulk
	tax   int   // percent
	kg    bool
}

type parcel struct {
	warehouse string
	items     []item // in the order of the lines of the order
}

type item struct {
	sku string
	qty Qty
	kg  bool
}

// bill is what an order costs.
type bill struct {
	lines []billLine // one for each line of the order, in its order
	taken Money      // by the code, from all the lines
	net   Money
	taxes []rateTax // of each rate that a line has, but 0%, from the lowest; also those that come to 0.00
	total Money     // net and taxes
}

type billLine struct {
	terms terms
	cost  Money // quantity by price
	net   Money // cost less what the code takes
	tax   Money
}

type rateTax struct {
	percent int
	tax     Money
}
