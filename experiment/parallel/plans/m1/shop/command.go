package shop

// Command is a line of the input, already read: its form is right, but what it names may not exist.
type Command interface{ isCommand() }

type (
	SetProduct struct {
		SKU, Name string
		Price     Cents
		Tax       int // 0 if it is left out
		Kilo      bool
	}
	SetBulk struct {
		SKU   string
		From  Qty
		Price Cents
	}
	SetCode struct {
		Code     string
		Discount Discount // its SKUs as they are written
	}
	AddWarehouse struct{ Name string }
	Receive      struct {
		SKU       string
		Qty       Qty
		Warehouse string // Main if it is left out
	}
	Move struct {
		SKU      string
		Qty      Qty
		From, To string
	}
	ListStock struct{}

	NewOrder struct{ Customer string }
	AddLine  struct {
		Order int
		SKU   string
		Qty   Qty
	}
	RemoveLine struct {
		Order int
		SKU   string
	}
	UseCode struct {
		Order int
		Code  string // "" for none
	}
	Place struct{ Order int }
	Ship  struct {
		Order     int
		Warehouse string // "" if it is left out: all of them
	}
	Cancel     struct{ Order int }
	ShowOrder  struct{ Order int }
	ListOrders struct{ State State } // "" for all
	Return     struct {
		Order     int
		SKU       string
		Qty       Qty
		Warehouse string // Main if it is left out
	}

	Pay struct {
		Customer string
		Amount   Cents
	}
	ShowBalance   struct{ Customer string }
	ListCustomers struct{}
	SetLimit      struct {
		Customer string
		Limit    *Cents // nil for none
	}
)

func (SetProduct) isCommand()    {}
func (SetBulk) isCommand()       {}
func (SetCode) isCommand()       {}
func (AddWarehouse) isCommand()  {}
func (Receive) isCommand()       {}
func (Move) isCommand()          {}
func (ListStock) isCommand()     {}
func (NewOrder) isCommand()      {}
func (AddLine) isCommand()       {}
func (RemoveLine) isCommand()    {}
func (UseCode) isCommand()       {}
func (Place) isCommand()         {}
func (Ship) isCommand()          {}
func (Cancel) isCommand()        {}
func (ShowOrder) isCommand()     {}
func (ListOrders) isCommand()    {}
func (Return) isCommand()        {}
func (Pay) isCommand()           {}
func (ShowBalance) isCommand()   {}
func (ListCustomers) isCommand() {}
func (SetLimit) isCommand()      {}
