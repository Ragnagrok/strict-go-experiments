package shop

import (
	"reflect"
	"testing"
)

func TestNothing(t *testing.T) {
	for _, line := range []string{"", "   ", "# a comment", "   # indented", "#stock"} {
		if cmd, err := Parse(line); cmd != nil || err != nil {
			t.Errorf("Parse(%q) = %v, %v; want nothing", line, cmd, err)
		}
	}
}

func TestCommands(t *testing.T) {
	for _, c := range []struct {
		line string
		want Command
	}{
		{`product APPLE "Red apple" 1.50`, Product{SKU: "APPLE", Name: "Red apple", Price: 150}},
		{`product T-SHIRT2 Shirt 12.00`, Product{SKU: "T-SHIRT2", Name: "Shirt", Price: 1200}},
		{`product Q " " 0.01`, Product{SKU: "Q", Name: " ", Price: 1}},
		{`product PEN "Blue pen" 2.00 21%`, Product{SKU: "PEN", Name: "Blue pen", Price: 200, Tax: 21}},
		{`product TEE Tee 5.00 0%`, Product{SKU: "TEE", Name: "Tee", Price: 500}},
		{`product TEE Tee 5.00 100%`, Product{SKU: "TEE", Name: "Tee", Price: 500, Tax: 100}},
		{`product APPLE "Red apple" 1.50 kg`, Product{SKU: "APPLE", Name: "Red apple", Price: 150, Kilo: true}},
		{`product PEN Pen 2.00 10% kg`, Product{SKU: "PEN", Name: "Pen", Price: 200, Tax: 10, Kilo: true}},
		{`product KG kg 1.00 kg`, Product{SKU: "KG", Name: "kg", Price: 100, Kilo: true}},
		{`  receive   APPLE 3 `, Receive{"APPLE", 3000, "MAIN"}},
		{`receive APPLE 3 SOUTH`, Receive{"APPLE", 3000, "SOUTH"}},
		{`receive APPLE 2.5`, Receive{"APPLE", 2500, "MAIN"}},
		{`receive APPLE 0.125 SOUTH`, Receive{"APPLE", 125, "SOUTH"}},
		{`receive APPLE 1.50`, Receive{"APPLE", 1500, "MAIN"}},
		{`warehouse SOUTH`, Warehouse{"SOUTH"}},
		{`move APPLE 2 MAIN SOUTH`, Move{"APPLE", 2000, "MAIN", "SOUTH"}},
		{`move APPLE 0.5 MAIN SOUTH`, Move{"APPLE", 500, "MAIN", "SOUTH"}},
		{`orders sending`, Orders{"sending"}},
		{`orders waiting`, Orders{"waiting"}},
		{`ship 2 SOUTH`, Ship{2, "SOUTH"}},
		{`bulk APPLE 12 1.25`, Bulk{"APPLE", 12000, 125}},
		{`bulk APPLE 2.5 1.25`, Bulk{"APPLE", 2500, 125}},
		{`code SPRING 10% APPLE PEN`, Code{Name: "SPRING", Pct: 10, SKUs: []string{"APPLE", "PEN"}}},
		{`code SPRING 1.70`, Code{Name: "SPRING", Amount: 170}},
		{`code ALL 100%`, Code{Name: "ALL", Pct: 100}},
		{`use 1 SPRING`, Use{Order: 1, Code: "SPRING"}},
		{`use 2 none`, Use{Order: 2}},
		{`stock`, Stock{}},
		{`order "Ana Paz"`, NewOrder{"Ana Paz"}},
		{`order Bo`, NewOrder{"Bo"}},
		{`orders`, Orders{}},
		{`orders draft`, Orders{"draft"}},
		{`orders cancelled`, Orders{"cancelled"}},
		{`add 1 T-SHIRT2 6`, Add{1, "T-SHIRT2", 6000}},
		{`add 1 APPLE 0.125`, Add{1, "APPLE", 125}},
		{`remove 999999 PEN`, Remove{999999, "PEN"}},
		{`place 2`, Place{2}},
		{`ship 2`, Ship{Order: 2}},
		{`cancel 2`, Cancel{2}},
		{`show 2`, Show{2}},
		{`return 1 A 2`, Return{Order: 1, SKU: "A", Qty: 2000, Warehouse: "MAIN"}},
		{`return 1 T-SHIRT2 2.25 SOUTH`, Return{Order: 1, SKU: "T-SHIRT2", Qty: 2250, Warehouse: "SOUTH"}},
		{`pay Ana 5.00`, Pay{Customer: "Ana", Amount: 500}},
		{`pay "Bo Li" 0.01`, Pay{Customer: "Bo Li", Amount: 1}},
		{`balance Ana`, Balance{Customer: "Ana"}},
		{`customers`, Customers{}},
		{`limit Ana 0.00`, Limit{Customer: "Ana"}},
		{`limit "Bo Li" none`, Limit{Customer: "Bo Li", None: true}},
	} {
		got, err := Parse(c.line)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("Parse(%q) = %#v, %v; want %#v", c.line, got, err, c.want)
		}
	}
}

func TestBadCommands(t *testing.T) {
	for _, line := range []string{
		"Stock", "stock now", "stocks", `"stock"`,
		"product apple Pen 1.00", "product APPLE Pen 0.00", "product APPLE Pen 1.5", "product APPLE Pen 01.00",
		"product APPLE Pen 1.000", "product APPLE Red apple 1.00", `product APPLE "" 1.00`,
		`product X "Bad"name 1.00`, `product X "Bad name 1.00`, `order "a"b`,
		"receive APPLE 0", "receive APPLE 1000000", "receive APPLE 007", "receive APPLE 0.0", "receive APPLE 0.000",
		"receive APPLE 1.", "receive APPLE .5", "receive APPLE 00.5", "receive APPLE 0.1234", "receive APPLE 1000000.5",
		"receive APPLE 1,5", "receive APPLE 1.5.5", "receive APPLE -1", "add 1 APPLE 0", "add 0 APPLE 1", "remove 1", "cancel",
		"orders Shipped", `orders "placed"`, "orders placed extra",
		"order Ana Paz", "order", `place "1"`, "show 0", "place 1000000",
		"warehouse", "warehouse south", `warehouse "SOUTH"`, "warehouse SOUTH x",
		"receive APPLE 1 south", "receive APPLE 1 SOUTH x", `receive APPLE 1 "SOUTH"`,
		"move APPLE 1 MAIN", "move APPLE 1 MAIN SOUTH x", `move APPLE 1 "MAIN" SOUTH`, "move apple 1 MAIN SOUTH",
		"ship", "ship 1 SOUTH x", `ship 1 "SOUTH"`, "ship 0 SOUTH", "orders Sending x", "orders sending extra",
		"product X Tee kg", "product X Tee 1.00 kg kg", `product X Tee 1.00 "kg"`, "product X Tee 1.00 kg 5%",
		"product X Tee 1.00 101%", "product X Tee 1.00 01%", "product X Tee 1.00 5", "product X Tee 1.00 %",
		"product X Tee 1.00 5%%", `product X Tee 1.00 "5%"`, "product X Tee 0.00 5%", "product X Tee 1.00 5% x",
		"bulk APPLE 0 1.00", "bulk APPLE 1 0.00", "bulk APPLE 1", "bulk apple 1 1.00", "bulk APPLE 1 1.00 extra",
		`bulk "APPLE" 1 1.00`,
		"code SPRING", "code SPRING 0% APPLE", "code SPRING 101% APPLE", "code SPRING 0.00", "code SPRING 5",
		"code SPRING 1.005 APPLE", "code SPRING 1.00 apple", `code SPRING 1.00 "APPLE"`, "code SPRING 1.00 APPLE x",
		"code spring 1.00", `code "SPRING" 1.00`,
		"use 1", "use 1 none extra", `use 1 "none"`, "use 0 A", "use 1 spring", `use 1 "A"`, "use 1 none1",
		"return 1 A", "return 1 A 0", "return 1 A 1 S x", `return 1 A 1 "S"`, "return a 1 A 1", "return 1 a 1",
		`return "1" A 1`, "return 0 A 1", "return 1 A 0.0", "return 1 A 1 extra x",
		"orders Waiting", "orders waits",
		"pay Ana", "pay Ana 0.00", "pay Ana 1", `pay "" 1.00`, "pay Ana 1.00 x", "pay Ana -1.00",
		"balance", "balance Ana Bo", `balance ""`,
		"customers x", "limit Ana", "limit Ana -1.00", "limit Ana none x", "limit Ana NONE", `limit "Ana" 1.00 x`,
	} {
		if cmd, err := Parse(line); err != ErrBadCommand || cmd != nil {
			t.Errorf("Parse(%q) = %v, %v; want bad command", line, cmd, err)
		}
	}
}
