package shop

// Command is a line of the input that has the form of a command.
//
// do gives the shop after it and all that it writes: whole lines, each with its "\n", or "". With an error it gives the shop as it
// was and "", and the error says what goes after "error: ".
type Command interface {
	do(s Shop) (Shop, string, error)
}

// What the line leaves out is already filled in here, as each field says.
type (
	SetProduct struct { // product SKU NAME PRICE [TAX] [kg]
		SKU, Name string
		Price     Money
		Tax       int // 0 if left out
		Kilo      bool
	}
	SetBulk struct { // bulk SKU QTY PRICE
		SKU   string
		From  Qty
		Price Money
	}
	SetCode      struct{ Code Code }   // code CODE DISCOUNT SKU...
	NewWarehouse struct{ Name string } // warehouse W
	Receive      struct {              // receive SKU QTY [W]
		SKU       string
		Qty       Qty
		Warehouse string // mainWarehouse if left out
	}
	Move struct { // move SKU QTY FROM TO
		SKU      string
		Qty      Qty
		From, To string
	}
	ListStock struct{} // stock

	Pay struct { // pay CUSTOMER AMOUNT
		Customer string
		Amount   Money
	}
	Balance       struct{ Customer string } // balance CUSTOMER
	ListCustomers struct{}                  // customers
	SetLimit      struct {                  // limit CUSTOMER AMOUNT|none
		Customer string
		Limited  bool // false is none
		Limit    Money
	}

	NewOrder struct{ Customer string } // order CUSTOMER
	Add      struct {                  // add ORDER SKU QTY
		Order int
		SKU   string
		Qty   Qty
	}
	Remove struct { // remove ORDER SKU
		Order int
		SKU   string
	}
	Use struct { // use ORDER CODE|none
		Order int
		Code  string // "" is none
	}
	Show       struct{ Order int }   // show ORDER
	ListOrders struct{ State State } // orders [STATE]; "" is all

	PlaceOrder struct{ Order int } // place ORDER
	Ship       struct {            // ship ORDER [W]
		Order     int
		Warehouse string // "" if left out: all of them
	}
	Cancel struct{ Order int } // cancel ORDER
	Return struct {            // return ORDER SKU QTY [W]
		Order     int
		SKU       string
		Qty       Qty
		Warehouse string // mainWarehouse if left out
	}
)
