package shop

// Command is a line of the input, already read. A QTY is in thousandths of a unit, so 2.5 is 2500.
type Command interface{ isCommand() }

type (
	// Product is a new product, or another name, price and tax for the one there is.
	Product struct {
		SKU, Name string
		Price     int  // cents, without the tax
		Tax       int  // percent
		Kilo      bool // sold by the kilo: its QTY may have decimals, and it is written with kg
	}
	// Bulk is the price of each of a product in an order with Qty of it or more.
	Bulk struct {
		SKU   string
		Qty   int
		Price int // cents
	}
	// Code is a code for a discount: a percent when Percent is above 0, else an amount in cents. It is for the
	// products in SKUs, or for all of them when there are none.
	Code struct {
		Code    string
		Percent int
		Amount  int
		SKUs    []string
	}
	// Use gives an order the discount of a code, or none when Code is "".
	Use struct {
		Order int
		Code  string
	}
	// Warehouse is a new warehouse.
	Warehouse struct{ Name string }
	// Receive is Qty more of a product, in a warehouse.
	Receive struct {
		SKU       string
		Qty       int
		Warehouse string
	}
	// Move is Qty of a product from one warehouse to another.
	Move struct {
		SKU      string
		Qty      int
		From, To string
	}
	// Stock asks for every product.
	Stock struct{}
	// Orders asks for every order, or only those in State when it is not "".
	Orders struct{ State state }
	// NewOrder is a new order of a customer.
	NewOrder struct{ Customer string }
	// Add is Qty more of a SKU in an order.
	Add struct {
		Order int
		SKU   string
		Qty   int
	}
	// Remove takes a SKU out of an order.
	Remove struct {
		Order int
		SKU   string
	}
	Place struct{ Order int }
	// Ship sends what an order has reserved in Warehouse, or in all of them when Warehouse is "".
	Ship struct {
		Order     int
		Warehouse string
	}
	Cancel struct{ Order int }
	Show   struct{ Order int }
	// Return brings Qty of a SKU of an order back, into Warehouse.
	Return struct {
		Order     int
		SKU       string
		Qty       int
		Warehouse string
	}
	// Pay is an amount a customer paid.
	Pay struct {
		Customer string
		Amount   int // cents
	}
	// Balance asks what a customer owes.
	Balance struct{ Customer string }
	// Customers asks what each customer owes.
	Customers struct{}
	// Limit is the most a customer may owe, in cents; None is no limit.
	Limit struct {
		Customer string
		Amount   int // cents
		None     bool
	}
)

func (Product) isCommand()   {}
func (Bulk) isCommand()      {}
func (Code) isCommand()      {}
func (Use) isCommand()       {}
func (Warehouse) isCommand() {}
func (Receive) isCommand()   {}
func (Move) isCommand()      {}
func (Stock) isCommand()     {}
func (Orders) isCommand()    {}
func (NewOrder) isCommand()  {}
func (Add) isCommand()       {}
func (Remove) isCommand()    {}
func (Place) isCommand()     {}
func (Ship) isCommand()      {}
func (Cancel) isCommand()    {}
func (Show) isCommand()      {}
func (Return) isCommand()    {}
func (Pay) isCommand()       {}
func (Balance) isCommand()   {}
func (Customers) isCommand() {}
func (Limit) isCommand()     {}

// parse reads a line that is a command of the page. ok is false for a bad command.
func parse(line string) (Command, bool) {
	ws, ok := words(line)
	if !ok || len(ws) == 0 || ws[0].quoted {
		return nil, false
	}
	name, args := ws[0].text, ws[1:]
	switch name {
	case "product":
		rest, kilo := args, false
		if n := len(args); n > 0 && !args[n-1].quoted && args[n-1].text == "kg" {
			rest, kilo = args[:n-1], true
		}
		if len(rest) == 3 || len(rest) == 4 {
			s, ok1 := sku(rest[0])
			price, ok2 := amount(rest[2])
			tax, ok3 := 0, true
			if len(rest) == 4 {
				tax, ok3 = taxPercent(rest[3])
			}
			if ok1 && ok2 && ok3 && price > 0 {
				return Product{SKU: s, Name: rest[1].text, Price: price, Tax: tax, Kilo: kilo}, true
			}
		}
	case "bulk":
		if len(args) == 3 {
			s, ok1 := sku(args[0])
			qty, ok2 := quantity(args[1])
			price, ok3 := amount(args[2])
			if ok1 && ok2 && ok3 && price > 0 {
				return Bulk{SKU: s, Qty: qty, Price: price}, true
			}
		}
	case "code":
		if len(args) >= 2 {
			c, ok1 := sku(args[0])
			pct, amt, ok2 := discountOf(args[1])
			var skus []string
			ok3 := true
			for _, w := range args[2:] {
				s, ok := sku(w)
				if !ok {
					ok3 = false
					break
				}
				skus = append(skus, s)
			}
			if ok1 && ok2 && ok3 {
				return Code{Code: c, Percent: pct, Amount: amt, SKUs: skus}, true
			}
		}
	case "use":
		if len(args) == 2 {
			if n, ok := number(args[0]); ok {
				if w := args[1]; !w.quoted && w.text == "none" {
					return Use{Order: n}, true
				}
				if c, ok := sku(args[1]); ok {
					return Use{Order: n, Code: c}, true
				}
			}
		}
	case "warehouse":
		if len(args) == 1 {
			if w, ok := sku(args[0]); ok {
				return Warehouse{Name: w}, true
			}
		}
	case "receive":
		if len(args) == 2 || len(args) == 3 {
			s, ok1 := sku(args[0])
			qty, ok2 := quantity(args[1])
			wh, ok3 := mainWarehouse, true
			if len(args) == 3 {
				wh, ok3 = sku(args[2])
			}
			if ok1 && ok2 && ok3 {
				return Receive{SKU: s, Qty: qty, Warehouse: wh}, true
			}
		}
	case "move":
		if len(args) == 4 {
			s, ok1 := sku(args[0])
			qty, ok2 := quantity(args[1])
			from, ok3 := sku(args[2])
			to, ok4 := sku(args[3])
			if ok1 && ok2 && ok3 && ok4 {
				return Move{SKU: s, Qty: qty, From: from, To: to}, true
			}
		}
	case "stock":
		if len(args) == 0 {
			return Stock{}, true
		}
	case "orders":
		switch {
		case len(args) == 0:
			return Orders{}, true
		case len(args) == 1 && !args[0].quoted && isState(args[0].text):
			return Orders{State: state(args[0].text)}, true
		}
	case "order":
		if len(args) == 1 {
			return NewOrder{Customer: args[0].text}, true
		}
	case "add":
		if len(args) == 3 {
			n, ok1 := number(args[0])
			s, ok2 := sku(args[1])
			qty, ok3 := quantity(args[2])
			if ok1 && ok2 && ok3 {
				return Add{Order: n, SKU: s, Qty: qty}, true
			}
		}
	case "remove":
		if len(args) == 2 {
			n, ok1 := number(args[0])
			s, ok2 := sku(args[1])
			if ok1 && ok2 {
				return Remove{Order: n, SKU: s}, true
			}
		}
	case "place", "cancel", "show":
		if len(args) == 1 {
			if n, ok := number(args[0]); ok {
				switch name {
				case "place":
					return Place{n}, true
				case "cancel":
					return Cancel{n}, true
				}
				return Show{n}, true
			}
		}
	case "return":
		if len(args) == 3 || len(args) == 4 {
			n, ok1 := number(args[0])
			s, ok2 := sku(args[1])
			qty, ok3 := quantity(args[2])
			wh, ok4 := mainWarehouse, true
			if len(args) == 4 {
				wh, ok4 = sku(args[3])
			}
			if ok1 && ok2 && ok3 && ok4 {
				return Return{Order: n, SKU: s, Qty: qty, Warehouse: wh}, true
			}
		}
	case "pay":
		if len(args) == 2 {
			if a, ok := amount(args[1]); ok && a > 0 {
				return Pay{Customer: args[0].text, Amount: a}, true
			}
		}
	case "balance":
		if len(args) == 1 {
			return Balance{Customer: args[0].text}, true
		}
	case "customers":
		if len(args) == 0 {
			return Customers{}, true
		}
	case "limit":
		if len(args) == 2 {
			if w := args[1]; !w.quoted && w.text == "none" {
				return Limit{Customer: args[0].text, None: true}, true
			}
			if a, ok := amount(args[1]); ok {
				return Limit{Customer: args[0].text, Amount: a}, true
			}
		}
	case "ship":
		if len(args) == 1 || len(args) == 2 {
			n, ok1 := number(args[0])
			wh, ok2 := "", true
			if len(args) == 2 {
				wh, ok2 = sku(args[1])
			}
			if ok1 && ok2 {
				return Ship{Order: n, Warehouse: wh}, true
			}
		}
	}
	return nil, false
}
