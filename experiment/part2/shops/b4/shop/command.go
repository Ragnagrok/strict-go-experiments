package shop

// Command is a line of the input, already read.
type Command interface{ isCommand() }

type (
	SetProduct struct {
		SKU     string
		Terms   Terms
		Measure Measure
	}
	AddWarehouse struct{ Warehouse string }
	Receive      struct {
		SKU       string
		Quantity  Quantity
		Warehouse string
	}
	Move struct {
		SKU      string
		Quantity Quantity
		From, To string // warehouses
	}
	SetBulk struct {
		SKU   string
		From  Quantity // the quantity that a line has to reach
		Price Money
	}
	SetCode struct {
		Code  string
		Offer Offer
	}
	ListStock struct{}
	NewOrder  struct{ Customer string }
	AddLine   struct {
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
		Code  string
	}
	DropCode struct{ Order int }
	Place    struct{ Order int }
	Ship     struct{ Order int }
	ShipFrom struct {
		Order     int
		Warehouse string
	}
	Cancel struct{ Order int }
	Return struct {
		Order     int
		SKU       string
		Quantity  Quantity
		Warehouse string
	}
	ShowOrder  struct{ Order int }
	ListOrders struct{ States []State }
	Pay        struct {
		Customer string
		Amount   Money
	}
	SetLimit struct {
		Customer string
		Limit    Money
	}
	DropLimit     struct{ Customer string }
	ShowBalance   struct{ Customer string }
	ListCustomers struct{}
)

func (SetProduct) isCommand()    {}
func (AddWarehouse) isCommand()  {}
func (Receive) isCommand()       {}
func (Move) isCommand()          {}
func (SetBulk) isCommand()       {}
func (SetCode) isCommand()       {}
func (ListStock) isCommand()     {}
func (NewOrder) isCommand()      {}
func (AddLine) isCommand()       {}
func (RemoveLine) isCommand()    {}
func (UseCode) isCommand()       {}
func (DropCode) isCommand()      {}
func (Place) isCommand()         {}
func (Ship) isCommand()          {}
func (ShipFrom) isCommand()      {}
func (Cancel) isCommand()        {}
func (Return) isCommand()        {}
func (ShowOrder) isCommand()     {}
func (ListOrders) isCommand()    {}
func (Pay) isCommand()           {}
func (SetLimit) isCommand()      {}
func (DropLimit) isCommand()     {}
func (ShowBalance) isCommand()   {}
func (ListCustomers) isCommand() {}

// readCommand says false for a line that is not a command.
func readCommand(line string) (Command, bool) {
	words, ok := split(line)
	if !ok {
		return nil, false
	}
	r := &reader{words: words, ok: true}
	command, ok := r.command()
	if !ok {
		return nil, false
	}
	return command, r.done()
}

// command says false if there is none of that name. Whether its words are right is for done to say.
// The fields of each are written in the order of its words, for that is the order in which they are read.
func (r *reader) command() (Command, bool) {
	switch r.plain() {
	case "product":
		return SetProduct{SKU: r.sku(), Terms: Terms{Name: r.name(), Price: r.price(), Tax: r.tax()}, Measure: r.measure()}, true
	case "bulk":
		return SetBulk{SKU: r.sku(), From: r.quantity(), Price: r.price()}, true
	case "code":
		return SetCode{Code: r.code(), Offer: Offer{Discount: r.discount(), SKUs: r.skus()}}, true
	case "warehouse":
		return AddWarehouse{Warehouse: r.warehouse()}, true
	case "receive":
		return Receive{SKU: r.sku(), Quantity: r.quantity(), Warehouse: r.warehouseOr(mainWarehouse)}, true
	case "move":
		return Move{SKU: r.sku(), Quantity: r.quantity(), From: r.warehouse(), To: r.warehouse()}, true
	case "stock":
		return ListStock{}, true
	case "order":
		return NewOrder{Customer: r.name()}, true
	case "add":
		return AddLine{Order: r.number(), SKU: r.sku(), Quantity: r.quantity()}, true
	case "remove":
		return RemoveLine{Order: r.number(), SKU: r.sku()}, true
	case "use":
		order := r.number()
		if r.skip("none") {
			return DropCode{Order: order}, true
		}
		return UseCode{Order: order, Code: r.code()}, true
	case "place":
		return Place{Order: r.number()}, true
	case "ship":
		order := r.number()
		if len(r.words) == 0 {
			return Ship{Order: order}, true
		}
		return ShipFrom{Order: order, Warehouse: r.warehouse()}, true
	case "cancel":
		return Cancel{Order: r.number()}, true
	case "return":
		return Return{Order: r.number(), SKU: r.sku(), Quantity: r.quantity(), Warehouse: r.warehouseOr(mainWarehouse)}, true
	case "show":
		return ShowOrder{Order: r.number()}, true
	case "orders":
		if len(r.words) == 0 {
			return ListOrders{States: allStates()}, true
		}
		return ListOrders{States: []State{r.state()}}, true
	case "pay":
		return Pay{Customer: r.name(), Amount: r.price()}, true
	case "limit":
		customer := r.name()
		if r.skip("none") {
			return DropLimit{Customer: customer}, true
		}
		return SetLimit{Customer: customer, Limit: r.amount()}, true
	case "balance":
		return ShowBalance{Customer: r.name()}, true
	case "customers":
		return ListCustomers{}, true
	}
	return nil, false
}
