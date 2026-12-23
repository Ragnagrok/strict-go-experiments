package script

import (
	"strings"
	"testing"

	"shop/internal/shop"
)

// answers runs a script in a new shop, and gives all that it writes.
func answers(script string) string {
	s := shop.New()
	var out strings.Builder
	for line := range strings.Lines(script) {
		for _, answer := range Run(s, strings.TrimSuffix(line, "\n")) {
			out.WriteString(answer + "\n")
		}
	}
	return out.String()
}

// catalog is what most of the tests begin with.
const catalog = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
`

func TestScripts(t *testing.T) {
	tests := []struct {
		name, script, want string
	}{
		{"blanks and comments", "\n   \n# hello\n  # \"\n", ""},
		{"an order", catalog + `
receive APPLE 10
order "Ana Paz"
order Bo
add 1 APPLE 1
add 1 PEN 1
add 1 APPLE 1
receive PEN 1
place 1
show 1
stock
orders
orders placed
orders shipped`, `order 1
order 2
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
1 Ana Paz placed 5.00
2 Bo draft 0.00
1 Ana Paz placed 5.00
`},
		{"errors of a draft", catalog + `
receive NO 1
order Ana
add 7 NO 1
add 1 NO 1
remove 7 PEN
remove 1 PEN
place 7
place 1
ship 1
add 1 PEN 1
remove 1 PEN
place 1
cancel 1
cancel 1
add 1 PEN 1
remove 1 PEN
place 1
show 7`, `error: no product NO
order 1
error: no order 7
error: no product NO
error: no order 7
error: order 1 has no PEN
error: no order 7
error: order 1 is empty
error: order 1 is draft
error: order 1 is empty
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
error: no order 7
`},
		{"an order keeps what it had when it was placed", catalog + `
receive PEN 1
order Ana
order Bo
add 1 PEN 1
add 2 PEN 1
code HALF 50%
use 1 HALF
use 2 HALF
place 1
cancel 2
product PEN Biro 5.00 10%
code HALF 1%
bulk PEN 1 4.00
order Cy
add 3 PEN 1
use 3 HALF
show 1
show 2
show 3`, `order 1
order 2
order 3
order 1 Ana: placed
  1 x PEN Blue pen 2.00 = 2.00
code HALF -1.00
net 1.00
total 1.00
order 2 Bo: cancelled
  1 x PEN Blue pen 2.00 = 2.00
code HALF -1.00
net 1.00
total 1.00
order 3 Cy: draft
  1 x PEN Biro 4.00 = 4.00
code HALF -0.04
net 3.96
tax 10% 0.40
total 4.36
`},
		{"taxes, bulk prices and a code", `
product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 10 1.30
bulk APPLE 12 1.25
bulk APPLE 20 1.00
code SPRING 10%
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
show 1`, `order 1
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
`},
		{"the tax is rounded in each line", `
product A A 0.05 10%
product B B 0.05 10%
order Ana
add 1 A 1
add 1 B 1
show 1`, `order 1
order 1 Ana: draft
  1 x A A 0.05 = 0.05
  1 x B B 0.05 = 0.05
net 0.10
tax 10% 0.02
total 0.12
`},
		{"a code of an amount, for some products", catalog + `
product CUP Cup 3.00
code NO 1.00 PEN NONE
code FOUR 4.00 PEN CUP
order Ana
add 1 APPLE 1
add 1 CUP 1
add 1 PEN 1
use 1 NO
use 7 NO
use 1 FOUR
show 1
use 1 none
show 1
code FOUR 100.00
use 1 FOUR
show 1`, `error: no product NONE
order 1
error: no code NO
error: no order 7
order 1 Ana: draft
  1 x APPLE Red apple 1.50 = 1.50
  1 x CUP Cup 3.00 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
code FOUR -4.00
net 2.50
total 2.50
order 1 Ana: draft
  1 x APPLE Red apple 1.50 = 1.50
  1 x CUP Cup 3.00 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
order 1 Ana: draft
  1 x APPLE Red apple 1.50 = 1.50
  1 x CUP Cup 3.00 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
code FOUR -6.50
net 0.00
total 0.00
`},
		{"warehouses", catalog + `
warehouse SOUTH
warehouse MAIN
warehouse SOUTH
receive APPLE 6
receive APPLE 4 SOUTH
receive APPLE 4 WEST
order Ana
add 1 APPLE 3
place 1
stock
move APPLE 4 MAIN SOUTH
move APPLE 1 WEST EAST
move APPLE 1 MAIN EAST
move NO 1 WEST EAST
move APPLE 3 MAIN SOUTH
stock`, `error: warehouse MAIN exists
error: warehouse SOUTH exists
error: no warehouse WEST
order 1
APPLE 10 (3 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4
PEN 0
error: not enough APPLE in MAIN
error: no warehouse WEST
error: no warehouse EAST
error: no product NO
APPLE 10 (3 reserved)
  MAIN 3 (3 reserved)
  SOUTH 7
PEN 0
`},
		{"parcels", catalog + `
warehouse SOUTH
warehouse WEST
receive APPLE 2
receive PEN 1
receive APPLE 4 SOUTH
receive PEN 1 WEST
order Ana
add 1 APPLE 6
add 1 PEN 1
ship 1 EAST
ship 1 SOUTH
place 1
ship 1 WEST
ship 1 SOUTH
orders sending
ship 1 SOUTH
ship 1
ship 1
show 1
stock`, `order 1
error: no warehouse EAST
error: order 1 is draft
error: order 1 has nothing in WEST
parcel 1 from SOUTH: 4 APPLE
1 Ana sending 11.00
error: order 1 has nothing in SOUTH
parcel 2 from MAIN: 2 APPLE, 1 PEN
error: order 1 is shipped
order 1 Ana: shipped
  6 x APPLE Red apple 1.50 = 9.00
  1 x PEN Blue pen 2.00 = 2.00
total 11.00
parcel 1 from SOUTH: 4 APPLE
parcel 2 from MAIN: 2 APPLE, 1 PEN
APPLE 0
PEN 1
  WEST 1
`},
		{"a line is reserved whole where it can be", catalog + `
warehouse SOUTH
receive APPLE 2
receive APPLE 4 SOUTH
order Ana
add 1 APPLE 4
place 1
stock`, `order 1
APPLE 6 (4 reserved)
  MAIN 2
  SOUTH 4 (4 reserved)
PEN 0
`},
		{"the end of an order that is sending", catalog + `
bulk APPLE 6 1.00
code TWO 2.00
warehouse SOUTH
receive APPLE 2
receive PEN 1
receive APPLE 4 SOUTH
order Ana
add 1 PEN 1
add 1 APPLE 6
use 1 TWO
place 1
ship 1 SOUTH
cancel 1
show 1
stock
return 1 PEN 1
cancel 1`, `order 1
parcel 1 from SOUTH: 4 APPLE
order 1 Ana: shipped
  4 x APPLE Red apple 1.00 = 4.00
code TWO -2.00
net 2.00
total 2.00
parcel 1 from SOUTH: 4 APPLE
APPLE 2
  MAIN 2
PEN 1
  MAIN 1
error: order 1 has no PEN
error: order 1 is shipped
`},
		{"returns", `
product APPLE "Red apple" 0.33 10%
product PEN Pen 1.00
warehouse SOUTH
receive APPLE 3
receive PEN 1 SOUTH
order Ana
add 1 APPLE 3
add 1 PEN 1
return 7 APPLE 1 WEST
return 1 APPLE 1 WEST
return 1 APPLE 1
place 1
return 1 APPLE 1
ship 1 MAIN
return 1 PEN 1
return 1 CUP 1
return 1 APPLE 4
return 1 APPLE 1 SOUTH
return 1 APPLE 1
return 1 APPLE 1
return 1 APPLE 1
cancel 1
show 1
balance Ana
stock`, `order 1
error: no order 7
error: no warehouse WEST
error: order 1 is draft
error: order 1 is placed
parcel 1 from MAIN: 3 APPLE
error: not enough PEN was sent
error: order 1 has no CUP
error: not enough APPLE was sent
refund 0.36
refund 0.37
refund 0.36
error: not enough APPLE was sent
error: order 1 has returns
order 1 Ana: sending
  3 x APPLE Red apple 0.33 = 0.99
  1 x PEN Pen 1.00 = 1.00
net 1.99
tax 10% 0.10
total 2.09
parcel 1 from MAIN: 3 APPLE
returned 3 APPLE 1.09
Ana owes 1.00
APPLE 3
  MAIN 2
  SOUTH 1
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
`},
		{"accounts", catalog + `
receive PEN 100
balance Ana
pay Ana 1.00
limit Ana none
order "Bo Li"
order Ana
add 2 PEN 5
customers
limit Ana 9.99
place 2
orders
limit Ana 10.00
place 2
pay "Bo Li" 2.00
customers
pay Ana 10.00
balance Ana
order Ana
add 3 PEN 1
limit Ana 0.00
place 3
limit Ana none
place 3
balance Ana`, `error: no customer Ana
error: no customer Ana
error: no customer Ana
order 1
order 2
Ana owes nothing
Bo Li owes nothing
error: Ana would owe 10.00, over 9.99
1 Bo Li draft 0.00
2 Ana draft 10.00
Ana owes 10.00
Bo Li is owed 2.00
Ana owes nothing
order 3
error: Ana would owe 2.00, over 0.00
Ana owes 2.00
`},
		{"by the kilo", `
product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
warehouse SOUTH
receive APPLE 7.25
receive APPLE 2.750 SOUTH
receive PEN 2.0
order "Ana Paz"
add 1 APPLE 1.25
add 1 PEN 2
place 1
ship 1
return 1 APPLE 0.5
show 1
stock`, `order 1
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg
  MAIN 6.5 kg
  SOUTH 2.75 kg
PEN 0
`},
		{"sold by the unit", `
product APPLE Apple 1.50 10% kg
product PEN Pen 2.00
product APPLE Apple 1.50
product PEN Pen 2.00 kg
bulk PEN 1.5 1.00
receive PEN 1.5 WEST
receive PEN 1.5
move PEN 1.5 MAIN WEST
move PEN 1.5 MAIN MAIN
receive PEN 1
order Ana
add 1 NO 1.5
add 1 PEN 1.5
add 1 PEN 1
place 1
add 1 PEN 1.5
return 1 PEN 1.5
ship 1
return 1 APPLE 1.5
return 1 PEN 1.5`, `error: APPLE is sold by the kilo
error: PEN is sold by the unit
error: PEN is sold by the unit
error: no warehouse WEST
error: PEN is sold by the unit
error: no warehouse WEST
error: PEN is sold by the unit
order 1
error: no product NO
error: PEN is sold by the unit
error: PEN is sold by the unit
error: order 1 is placed
parcel 1 from MAIN: 1 PEN
error: order 1 has no APPLE
error: PEN is sold by the unit
`},
		{"orders that wait", catalog + `
order Ana
add 1 PEN 5
add 1 APPLE 1
order Bo
add 2 APPLE 2
order Cy
add 3 APPLE 1
limit Ana 1.00
place 1
limit Ana none
receive PEN 5
place 1
place 2
place 3
ship 1
add 1 PEN 1
orders waiting
balance Ana
stock
product APPLE Pear 9.00
receive APPLE 1
receive APPLE 1
cancel 1
ship 2
return 2 APPLE 1
cancel 2
show 2`, `order 1
order 2
order 3
error: Ana would owe 11.50, over 1.00
order 1 waits for APPLE
order 2 waits for APPLE
order 3 waits for APPLE
error: order 1 is waiting
error: order 1 is waiting
1 Ana waiting 11.50
2 Bo waiting 3.00
3 Cy waiting 1.50
Ana owes 11.50
APPLE 0
PEN 5
order 1 placed
order 3 placed
error: order 2 is waiting
error: order 2 is waiting
order 2 Bo: cancelled
  2 x APPLE Red apple 1.50 = 3.00
total 3.00
`},
		{"a return and a cancel let others go", catalog + `
receive APPLE 2
order Ana
add 1 APPLE 2
place 1
order Bo
add 2 APPLE 1
place 2
order Cy
add 3 APPLE 1
place 3
ship 1
return 1 APPLE 1
cancel 2`, `order 1
order 2
order 2 waits for APPLE
order 3
order 3 waits for APPLE
parcel 1 from MAIN: 2 APPLE
refund 1.50
order 2 placed
order 3 placed
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := answers(tt.script); got != tt.want {
				t.Errorf("it wrote:\n%s\nand not:\n%s", got, tt.want)
			}
		})
	}
}

func TestBadCommands(t *testing.T) {
	for _, line := range []string{
		"hello", "Stock", `"stock"`, "stock now", "\tstock",
		"product APPLE Apple", "product APPLE Apple 0.00", "product apple Apple 1.00", `product "APPLE" Apple 1.00`,
		`product APPLE "" 1.00`, `product APPLE "Red 1.00`, `product APPLE "Red"apple 1.00`, `product APPLE Re"d 1.00`,
		"product APPLE Apple 1.00 101%", "product APPLE Apple 1.00 kg 10%", "product APPLE Apple 1.00 kg kg",
		`product APPLE Apple 1.00 "kg"`, "product APPLE Apple 1.00 10% kg more",
		"receive APPLE", "receive APPLE 0", "receive APPLE 1000000", "receive APPLE 1 main", "receive APPLE 1 MAIN MAIN",
		"bulk APPLE 1", "bulk APPLE 1 0.00",
		"code SPRING", "code SPRING 0%", "code SPRING 0.00", "code SPRING 10", "code spring 10%", "code SPRING 10% apple",
		"warehouse", "warehouse 1A", "move APPLE 1 MAIN",
		"order", "order Ana Paz", "add 0 APPLE 1", "add 01 APPLE 1", "add 1.0 APPLE 1", "add 1234567 APPLE 1",
		"remove 1", "place", "place one", "ship 1 MAIN 2", "cancel", "use 1", "use 1 no", `use 1 "none"`,
		"return 1 APPLE", "show", "orders draught", `orders "draft"`, "orders draft draft",
		"pay Ana", "pay Ana 0.00", "pay Ana 1", "balance", "customers Ana", "limit Ana", `limit Ana "none"`, "limit Ana 1",
	} {
		if got := answers(line); got != "error: bad command\n" {
			t.Errorf("%q answers %q; want a bad command", line, got)
		}
	}
}

func TestErrorIn(t *testing.T) {
	if text, ok := ErrorIn([]string{"error: no order 7"}); !ok || text != "no order 7" {
		t.Errorf("it gives %q, %t", text, ok)
	}
	for _, answer := range [][]string{nil, {"order 1"}, {"error: a", "error: b"}} {
		if text, ok := ErrorIn(answer); ok {
			t.Errorf("%q is not an error, and it gives %q", answer, text)
		}
	}
}
