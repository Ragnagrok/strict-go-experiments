package shop

// Command is a line of the input, already read: one of the types below. All that can be known to be wrong without looking
// at the shop is a bad command, and never gets to be one of these.
type Command any

type (
	// SetProduct is `product`. Tax is 0 if it was left out.
	SetProduct struct {
		SKU, Name string
		Price     Money
		Tax       int
		Kg        bool
	}
	// SetBulk is `bulk`.
	SetBulk struct {
		SKU   string
		Qty   Qty
		Price Money
	}
	// SetCode is `code`.
	SetCode struct {
		Code     string
		Discount discount
	}
	// AddWarehouse is `warehouse`.
	AddWarehouse struct{ Name string }
	// Receive is `receive`. Warehouse is MAIN if it was left out.
	Receive struct {
		SKU       string
		Qty       Qty
		Warehouse string
	}
	// Move is `move`.
	Move struct {
		SKU      string
		Qty      Qty
		From, To string
	}
	// ListStock is `stock`.
	ListStock struct{}

	// Pay is `pay`.
	Pay struct {
		Customer string
		Amount   Money
	}
	// Balance is `balance`.
	Balance struct{ Customer string }
	// ListCustomers is `customers`.
	ListCustomers struct{}
	// SetLimit is `limit`. Limited is false for `none`.
	SetLimit struct {
		Customer string
		Limited  bool
		Limit    Money
	}

	// AddOrder is `order`.
	AddOrder struct{ Customer string }
	// AddLine is `add`.
	AddLine struct {
		Order int
		SKU   string
		Qty   Qty
	}
	// RemoveLine is `remove`.
	RemoveLine struct {
		Order int
		SKU   string
	}
	// UseCode is `use`. Code is "" for `none`.
	UseCode struct {
		Order int
		Code  string
	}
	// Show is `show`.
	Show struct{ Order int }
	// ListOrders is `orders`. State is "" for all of them.
	ListOrders struct{ State state }

	// Place is `place`.
	Place struct{ Order int }
	// Ship is `ship`. Warehouse is "" if it was left out: all of them.
	Ship struct {
		Order     int
		Warehouse string
	}
	// Cancel is `cancel`.
	Cancel struct{ Order int }
	// Return is `return`. Warehouse is MAIN if it was left out.
	Return struct {
		Order     int
		SKU       string
		Qty       Qty
		Warehouse string
	}
)
