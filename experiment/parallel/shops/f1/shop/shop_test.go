package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestSaysNothing(t *testing.T) {
	var out strings.Builder
	if err := Run(strings.NewReader(""), &out); err != nil || out.String() != "" {
		t.Errorf("says %q, %v", out.String(), err)
	}
}

// scriptSplit takes a script apart: its lines that start with ">" are commands, and the others what the program answers.
func scriptSplit(script string) (input, want string) {
	var in, out strings.Builder
	for line := range strings.Lines(strings.TrimPrefix(script, "\n")) {
		if command, ok := strings.CutPrefix(line, ">"); ok {
			in.WriteString(strings.TrimPrefix(command, " "))
		} else {
			out.WriteString(line)
		}
	}
	return in.String(), out.String()
}

func scriptAnswers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, script string }{
		{"an order", `
> product APPLE "Red apple" 1.50
> product PEN "Blue pen" 2.00
> receive APPLE 10
> receive PEN 1
> order "Ana Paz"
order 1
> order Bo
order 2
> add 1 APPLE 2
> add 1 PEN 1
> place 1
> show 1
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
> show 2
order 2 Bo: draft
total 0.00
> orders
1 Ana Paz placed 5.00
2 Bo draft 0.00
> orders placed
1 Ana Paz placed 5.00
> orders draft
2 Bo draft 0.00
> orders waiting
> orders sending
> orders shipped
> orders cancelled
> stock
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
> ship 1
parcel 1 from MAIN: 2 APPLE, 1 PEN
> stock
APPLE 8
PEN 0
> orders shipped
1 Ana Paz shipped 5.00
`},
		{"lines", `
>
>     
> # a comment
>    # another "one
>   product    APPLE   Apple    1.50  
> product T-SHIRT2 "a # and  two spaces" 0.05
> stock
APPLE 0
T-SHIRT2 0
> order "Ana"
order 1
> order Ana
order 2
> customers
Ana owes nothing
> add 1 T-SHIRT2 1
> show 1
order 1 Ana: draft
  1 x T-SHIRT2 a # and  two spaces 0.05 = 0.05
total 0.05
`},
		{"the lines of a draft", `
> product APPLE Apple 1.50
> product PEN Pen 2.00
> order Ana
order 1
> add 1 APPLE 1
> add 1 PEN 1
> add 1 APPLE 2
> show 1
order 1 Ana: draft
  3 x APPLE Apple 1.50 = 4.50
  1 x PEN Pen 2.00 = 2.00
total 6.50
> remove 1 APPLE
> add 1 APPLE 1
> show 1
order 1 Ana: draft
  1 x PEN Pen 2.00 = 2.00
  1 x APPLE Apple 1.50 = 1.50
total 3.50
`},
		{"prices of today, and of the moment", `
> product PEN Pen 2.00 10%
> bulk PEN 3 1.00
> code HALF 50%
> receive PEN 10
> order Ana
order 1
> order Bo
order 2
> order Cy
order 3
> add 1 PEN 3
> add 2 PEN 3
> add 3 PEN 3
> use 1 HALF
> use 2 HALF
> use 3 HALF
> place 1
> cancel 2
> product PEN "New pen" 4.00
> bulk PEN 3 3.00
> code HALF 1.00
> show 1
order 1 Ana: placed
  3 x PEN Pen 1.00 = 3.00
code HALF -1.50
net 1.50
tax 10% 0.15
total 1.65
> show 2
order 2 Bo: cancelled
  3 x PEN Pen 1.00 = 3.00
code HALF -1.50
net 1.50
tax 10% 0.15
total 1.65
> show 3
order 3 Cy: draft
  3 x PEN New pen 3.00 = 9.00
code HALF -1.00
net 8.00
total 8.00
> orders
1 Ana placed 1.65
2 Bo cancelled 1.65
3 Cy draft 8.00
`},
		{"taxes, bulk and a code", `
> product APPLE "Red apple" 1.50 10%
> product PEN "Blue pen" 2.00 21%
> bulk APPLE 20 1.00
> bulk APPLE 10 1.25
> code SPRING 10%
> receive APPLE 50
> receive PEN 5
> order "Ana Paz"
order 1
> add 1 APPLE 12
> add 1 PEN 1
> use 1 SPRING
> place 1
> show 1
order 1 Ana Paz: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
> orders
1 Ana Paz placed 17.03
`},
		{"codes of an amount, of some products and none", `
> product APPLE Apple 1.50 10%
> product PEN Pen 2.00 21%
> product TEA Tea 3.00
> code FIVE 5.00
> code PENS 50% PEN
> code LOTS 100.00 PEN APPLE
> order Ana
order 1
> add 1 APPLE 2
> add 1 PEN 2
> use 1 FIVE
> show 1
order 1 Ana: draft
  2 x APPLE Apple 1.50 = 3.00
  2 x PEN Pen 2.00 = 4.00
code FIVE -5.00
net 2.00
tax 10% 0.00
tax 21% 0.42
total 2.42
> use 1 PENS
> show 1
order 1 Ana: draft
  2 x APPLE Apple 1.50 = 3.00
  2 x PEN Pen 2.00 = 4.00
code PENS -2.00
net 5.00
tax 10% 0.30
tax 21% 0.42
total 5.72
> use 1 none
> show 1
order 1 Ana: draft
  2 x APPLE Apple 1.50 = 3.00
  2 x PEN Pen 2.00 = 4.00
net 7.00
tax 10% 0.30
tax 21% 0.84
total 8.14
> order Bo
order 2
> add 2 TEA 1
> use 2 PENS
> show 2
order 2 Bo: draft
  1 x TEA Tea 3.00 = 3.00
code PENS -0.00
net 3.00
total 3.00
> add 2 PEN 1
> use 2 LOTS
> show 2
order 2 Bo: draft
  1 x TEA Tea 3.00 = 3.00
  1 x PEN Pen 2.00 = 2.00
code LOTS -2.00
net 3.00
tax 21% 0.00
total 3.00
`},
		{"the tax is of each line, a half up", `
> product AA Ay 0.05 10%
> product BB Be 0.05 10%
> order Ana
order 1
> add 1 AA 1
> add 1 BB 1
> show 1
order 1 Ana: draft
  1 x AA Ay 0.05 = 0.05
  1 x BB Be 0.05 = 0.05
net 0.10
tax 10% 0.02
total 0.12
`},
		{"warehouses", `
> product APPLE Apple 1.50
> product PEN Pen 2.00
> warehouse SOUTH
> warehouse EAST
> receive APPLE 6
> receive APPLE 4 SOUTH
> order Ana
order 1
> add 1 APPLE 3
> place 1
> stock
APPLE 10 (3 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4
PEN 0
> order Bo
order 2
> add 2 APPLE 4
> place 2
> stock
APPLE 10 (7 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4 (4 reserved)
PEN 0
> move APPLE 4 MAIN EAST
error: not enough APPLE in MAIN
> move APPLE 3 MAIN EAST
> stock
APPLE 10 (7 reserved)
  MAIN 3 (3 reserved)
  SOUTH 4 (4 reserved)
  EAST 3
PEN 0
> ship 2
parcel 1 from SOUTH: 4 APPLE
> move APPLE 3 EAST EAST
> move APPLE 4 EAST EAST
error: not enough APPLE in EAST
> stock
APPLE 6 (3 reserved)
  MAIN 3 (3 reserved)
  EAST 3
PEN 0
`},
		{"parcels", `
> product APPLE Apple 1.50
> product PEN Pen 2.00
> warehouse SOUTH
> warehouse EAST
> receive APPLE 2
> receive APPLE 5 SOUTH
> receive PEN 1
> order Ana
order 1
> add 1 APPLE 6
> add 1 PEN 1
> place 1
> ship 1
parcel 1 from MAIN: 2 APPLE, 1 PEN
parcel 2 from SOUTH: 4 APPLE
> show 1
order 1 Ana: shipped
  6 x APPLE Apple 1.50 = 9.00
  1 x PEN Pen 2.00 = 2.00
total 11.00
parcel 1 from MAIN: 2 APPLE, 1 PEN
parcel 2 from SOUTH: 4 APPLE
> receive APPLE 2
> order Bo
order 2
> add 2 APPLE 3
> place 2
> ship 2 EAST
error: order 2 has nothing in EAST
> ship 2 SOUTH
parcel 1 from SOUTH: 1 APPLE
> ship 2 SOUTH
error: order 2 has nothing in SOUTH
> orders sending
2 Bo sending 4.50
> ship 2
parcel 2 from MAIN: 2 APPLE
> ship 2
error: order 2 is shipped
> orders
1 Ana shipped 11.00
2 Bo shipped 4.50
`},
		{"an order cancelled while sending", `
> product APPLE Apple 1.50 10%
> product PEN Pen 2.00 21%
> bulk APPLE 10 1.25
> code SPRING 10%
> warehouse SOUTH
> receive APPLE 4
> receive APPLE 8 SOUTH
> receive PEN 1 SOUTH
> order Ana
order 1
> add 1 APPLE 12
> add 1 PEN 1
> use 1 SPRING
> place 1
> ship 1 MAIN
parcel 1 from MAIN: 4 APPLE
> product APPLE Other 9.00
> code SPRING 90%
> show 1
order 1 Ana: sending
  12 x APPLE Apple 1.25 = 15.00
  1 x PEN Pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
parcel 1 from MAIN: 4 APPLE
> cancel 1
> show 1
order 1 Ana: shipped
  4 x APPLE Apple 1.25 = 5.00
code SPRING -0.50
net 4.50
tax 10% 0.45
total 4.95
parcel 1 from MAIN: 4 APPLE
> balance Ana
Ana owes 4.95
> stock
APPLE 8
  SOUTH 8
PEN 1
  SOUTH 1
> return 1 PEN 1
error: order 1 has no PEN
> return 1 APPLE 4 SOUTH
refund 4.95
> cancel 1
error: order 1 is shipped
`},
		{"an amount, counted again when it is cancelled while sending", `
> product APPLE Apple 1.00
> product PEN Pen 2.00
> code FIVE 5.00
> warehouse SOUTH
> receive APPLE 3 SOUTH
> receive PEN 4
> order Ana
order 1
> add 1 APPLE 3
> add 1 PEN 4
> use 1 FIVE
> place 1
> orders
1 Ana placed 6.00
> ship 1 MAIN
parcel 1 from MAIN: 4 PEN
> cancel 1
> show 1
order 1 Ana: shipped
  4 x PEN Pen 2.00 = 8.00
code FIVE -5.00
net 3.00
total 3.00
parcel 1 from MAIN: 4 PEN
`},
		{"refunds add up to what was paid", `
> product PEN Pen 4.00 10%
> product TEA Tea 0.01
> code TWO 2.00 PEN
> code CENT 0.01
> receive PEN 3
> receive TEA 2
> order Ana
order 1
> add 1 PEN 3
> use 1 TWO
> place 1
> ship 1
parcel 1 from MAIN: 3 PEN
> balance Ana
Ana owes 11.00
> return 1 PEN 1
refund 3.67
> return 1 PEN 1
refund 3.66
> balance Ana
Ana owes 3.67
> show 1
order 1 Ana: shipped
  3 x PEN Pen 4.00 = 12.00
code TWO -2.00
net 10.00
tax 10% 1.00
total 11.00
parcel 1 from MAIN: 3 PEN
returned 2 PEN 7.33
> return 1 PEN 2
error: not enough PEN was sent
> return 1 PEN 1
refund 3.67
> balance Ana
Ana owes nothing
> orders
1 Ana shipped 11.00
> stock
PEN 3
TEA 2
> order Bo
order 2
> add 2 TEA 2
> use 2 CENT
> place 2
> ship 2
parcel 1 from MAIN: 2 TEA
> return 2 TEA 1
refund 0.01
> return 2 TEA 1
refund 0.00
> show 2
order 2 Bo: shipped
  2 x TEA Tea 0.01 = 0.02
code CENT -0.01
net 0.01
total 0.01
parcel 1 from MAIN: 2 TEA
returned 2 TEA 0.01
`},
		{"returns are written in the order of the lines", `
> product APPLE Apple 1.00
> product PEN Pen 2.00
> warehouse SOUTH
> receive APPLE 1
> receive PEN 1
> order Ana
order 1
> add 1 PEN 1
> add 1 APPLE 1
> place 1
> ship 1
parcel 1 from MAIN: 1 PEN, 1 APPLE
> return 1 APPLE 1 SOUTH
refund 1.00
> return 1 PEN 1
refund 2.00
> show 1
order 1 Ana: shipped
  1 x PEN Pen 2.00 = 2.00
  1 x APPLE Apple 1.00 = 1.00
total 3.00
parcel 1 from MAIN: 1 PEN, 1 APPLE
returned 1 PEN 2.00
returned 1 APPLE 1.00
> stock
APPLE 1
  SOUTH 1
PEN 1
  MAIN 1
`},
		{"accounts", `
> product PEN Pen 2.00
> receive PEN 20
> order bo
order 1
> order Zoe
order 2
> order "Ana Paz"
order 3
> customers
Ana Paz owes nothing
Zoe owes nothing
bo owes nothing
> add 3 PEN 6
> balance "Ana Paz"
Ana Paz owes nothing
> place 3
> balance "Ana Paz"
Ana Paz owes 12.00
> pay "Ana Paz" 5.00
> balance "Ana Paz"
Ana Paz owes 7.00
> pay "Ana Paz" 9.00
> pay Zoe 0.05
> customers
Ana Paz is owed 2.00
Zoe is owed 0.05
bo owes nothing
> cancel 3
> balance "Ana Paz"
Ana Paz is owed 14.00
`},
		{"the limit", `
> product PEN Pen 2.00
> receive PEN 5
> order Ana
order 1
> add 1 PEN 5
> limit Ana 9.99
> place 1
error: Ana would owe 10.00, over 9.99
> orders
1 Ana draft 10.00
> stock
PEN 5
> limit Ana 10.00
> place 1
> order Ana
order 2
> add 2 PEN 1
> place 2
error: Ana would owe 12.00, over 10.00
> orders waiting
> receive PEN 1
> orders
1 Ana placed 10.00
2 Ana draft 2.00
> pay Ana 2.00
> place 2
> limit Ana 0.00
> order Ana
order 3
> add 3 PEN 7
> place 3
error: Ana would owe 24.00, over 0.00
> limit Ana none
> place 3
order 3 waits for PEN
> limit Ana 0.00
> receive PEN 7
order 3 placed
> balance Ana
Ana owes 24.00
`},
		{"orders that wait", `
> product PEN Pen 2.00
> order Ana
order 1
> add 1 PEN 5
> place 1
order 1 waits for PEN
> product PEN "New pen" 3.00
> orders waiting
1 Ana waiting 10.00
> balance Ana
Ana owes 10.00
> place 1
error: order 1 is waiting
> add 1 PEN 1
error: order 1 is waiting
> ship 1
error: order 1 is waiting
> return 1 PEN 1
error: order 1 is waiting
> receive PEN 4
> order Bo
order 2
> add 2 PEN 3
> place 2
> order Cy
order 3
> add 3 PEN 2
> place 3
order 3 waits for PEN
> receive PEN 2
order 3 placed
> stock
PEN 6 (5 reserved)
> cancel 2
> receive PEN 1
order 1 placed
> show 1
order 1 Ana: placed
  5 x PEN Pen 2.00 = 10.00
total 10.00
> stock
PEN 7 (7 reserved)
> orders
1 Ana placed 10.00
2 Bo cancelled 9.00
3 Cy placed 6.00
`},
		{"a cancel and a return place those that wait", `
> product APPLE Apple 1.00
> product PEN Pen 2.00
> receive PEN 2
> receive APPLE 1
> order Ana
order 1
> add 1 PEN 2
> place 1
> order Bo
order 2
> add 2 APPLE 1
> add 2 PEN 1
> place 2
order 2 waits for PEN
> order Cy
order 3
> add 3 PEN 1
> place 3
order 3 waits for PEN
> stock
APPLE 1
PEN 2 (2 reserved)
> cancel 1
order 2 placed
order 3 placed
> order Di
order 4
> add 4 PEN 1
> place 4
order 4 waits for PEN
> order Ed
order 5
> add 5 PEN 1
> place 5
order 5 waits for PEN
> cancel 4
> balance Di
Di owes nothing
> orders waiting
5 Ed waiting 2.00
> ship 3
parcel 1 from MAIN: 1 PEN
> return 3 PEN 1
refund 2.00
order 5 placed
> orders
1 Ana cancelled 4.00
2 Bo placed 3.00
3 Cy shipped 2.00
4 Di cancelled 2.00
5 Ed placed 2.00
`},
		{"by the kilo", `
> product APPLE "Red apple" 1.50 kg
> product PEN "Blue pen" 2.00
> stock
APPLE 0 kg
PEN 0
> warehouse SOUTH
> receive APPLE 6.750
> receive APPLE 2.75 SOUTH
> receive PEN 2.0 SOUTH
> order "Ana Paz"
order 1
> add 1 APPLE 1.25
> add 1 PEN 2
> place 1
> order Bo
order 2
> add 2 APPLE 2
> place 2
> ship 1 MAIN
parcel 1 from MAIN: 1.25 kg APPLE
> return 1 APPLE 0.5
refund 0.75
> show 1
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE
returned 0.5 kg APPLE 0.75
> stock
APPLE 8.75 kg (2 kg reserved)
  MAIN 6 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 2 (2 reserved)
  SOUTH 2 (2 reserved)
> cancel 1
error: order 1 has returns
> return 1 PEN 1
error: not enough PEN was sent
> return 1 APPLE 0.751
error: not enough APPLE was sent
> return 1 APPLE 0.75
refund 1.13
`},
		{"bulk and tax by the kilo", `
> product TEA Tea 10.00 5% kg
> bulk TEA 2.5 8.00
> order Ana
order 1
> add 1 TEA 2.499
> show 1
order 1 Ana: draft
  2.499 kg x TEA Tea 10.00 = 24.99
net 24.99
tax 5% 1.25
total 26.24
> add 1 TEA 0.001
> show 1
order 1 Ana: draft
  2.5 kg x TEA Tea 8.00 = 20.00
net 20.00
tax 5% 1.00
total 21.00
`},
		{"errors on products", `
> product PEN Pen 2.00
> product TEA Tea 3.00 kg
> product PEN Pen 2.00 kg
error: PEN is sold by the unit
> product TEA Tea 3.00 10%
error: TEA is sold by the kilo
> bulk NOPE 1.5 1.00
error: no product NOPE
> bulk PEN 1.5 1.00
error: PEN is sold by the unit
> code SPRING 10% PEN NOPE NADA
error: no product NOPE
> warehouse MAIN
error: warehouse MAIN exists
> warehouse SOUTH
> warehouse SOUTH
error: warehouse SOUTH exists
> receive NOPE 1.5 WEST
error: no product NOPE
> receive PEN 1.5 WEST
error: no warehouse WEST
> receive PEN 1.5
error: PEN is sold by the unit
> move NOPE 1.5 WEST NORTH
error: no product NOPE
> move PEN 1.5 WEST NORTH
error: no warehouse WEST
> move PEN 1.5 MAIN NORTH
error: no warehouse NORTH
> move PEN 1.5 MAIN SOUTH
error: PEN is sold by the unit
> move PEN 1 MAIN SOUTH
error: not enough PEN in MAIN
> stock
PEN 0
TEA 0 kg
`},
		{"errors on orders", `
> product PEN Pen 2.00
> product TEA Tea 3.00
> code SPRING 10%
> warehouse SOUTH
> receive PEN 5
> order Ana
order 1
> add 7 NOPE 1.5
error: no order 7
> add 1 NOPE 1.5
error: no product NOPE
> add 1 PEN 1.5
error: PEN is sold by the unit
> remove 7 PEN
error: no order 7
> remove 1 PEN
error: order 1 has no PEN
> use 7 NOPE
error: no order 7
> use 7 none
error: no order 7
> use 1 NOPE
error: no code NOPE
> place 7
error: no order 7
> place 1
error: order 1 is empty
> show 7
error: no order 7
> add 1 PEN 2
> ship 7 WEST
error: no order 7
> ship 1 WEST
error: no warehouse WEST
> ship 1 MAIN
error: order 1 is draft
> return 7 NOPE 1.5 WEST
error: no order 7
> return 1 NOPE 1.5 WEST
error: no warehouse WEST
> return 1 NOPE 1.5
error: order 1 is draft
> place 1
> place 1
error: order 1 is placed
> add 1 NOPE 1
error: no product NOPE
> add 1 PEN 1.5
error: PEN is sold by the unit
> add 1 PEN 1
error: order 1 is placed
> remove 1 TEA
error: order 1 is placed
> use 1 NOPE
error: no code NOPE
> use 1 SPRING
error: order 1 is placed
> use 1 none
error: order 1 is placed
> return 1 PEN 1
error: order 1 is placed
> ship 1 SOUTH
error: order 1 has nothing in SOUTH
> ship 1
parcel 1 from MAIN: 2 PEN
> return 1 TEA 1.5
error: order 1 has no TEA
> return 1 PEN 9.5
error: PEN is sold by the unit
> return 1 PEN 3
error: not enough PEN was sent
> return 1 PEN 1
refund 2.00
> cancel 7
error: no order 7
> cancel 1
error: order 1 is shipped
> order Bo
order 2
> cancel 2
> cancel 2
error: order 2 is cancelled
> place 2
error: order 2 is cancelled
> show 2
order 2 Bo: cancelled
total 0.00
`},
		{"errors on accounts", `
> pay Ana 1.00
error: no customer Ana
> balance "Ana Paz"
error: no customer Ana Paz
> limit Ana 0.00
error: no customer Ana
> limit Ana none
error: no customer Ana
> customers
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			input, want := scriptSplit(c.script)
			if got := scriptAnswers(t, input); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestScriptBadCommands(t *testing.T) {
	for _, line := range []string{
		"Stock", "stock now", "shelve 1", `"stock"`,
		"product", "product APPLE Apple", "product apple Apple 1.00", "product 2APPLE Apple 1.00", `product "APPLE" Apple 1.00`,
		"product APPLE Apple 0.00", "product APPLE Apple 1", "product APPLE Apple 1.5", "product APPLE Apple 1.500",
		"product APPLE Apple 01.50", "product APPLE Apple .50", "product APPLE Apple -1.50", "product APPLE Apple 12345678.00",
		`product APPLE "" 1.00`, `product APPLE "Apple 1.00`, `product APPLE Ap"ple 1.00`, `product APPLE "Red"apple 1.00`,
		"product APPLE Red apple 1.00", "product APPLE Apple 1.00 5", "product APPLE Apple 1.00 05%", "product APPLE Apple 1.00 101%",
		"product APPLE Apple 1.00 kg 5%", "product APPLE Apple 1.00 5% kg more",
		"bulk PEN 5", "bulk PEN 5 0.00", "bulk PEN 0 1.00",
		"code SPRING", "code SPRING 0%", "code SPRING 101%", "code SPRING 0.00", "code spring 10%", "code SPRING 10% pen",
		"warehouse", "warehouse south", "warehouse SOUTH EAST",
		"receive PEN", "receive PEN 0", "receive PEN 0.000", "receive PEN 01", "receive PEN 1000000", "receive PEN 1.", "receive PEN .5",
		"receive PEN 1.2345", "receive PEN +1", "receive PEN 1 main", "receive PEN 1 MAIN MAIN",
		"move PEN 1 MAIN", "move PEN 1 MAIN MAIN MAIN",
		"order", "order Ana Paz", `order ""`, `order "Ana`,
		"add 1 PEN", "add 0 PEN 1", "add 01 PEN 1", "add 1.0 PEN 1", "add 1000000 PEN 1", "add 1 PEN 1 1",
		"remove 1", "place", "place one", "place 1 1", "ship", "ship 1 main", "cancel", "show", "show 1 1",
		"use 1", "use 1 spring", "use 1 NONE more", "orders lost", "orders placed draft", "orders Placed",
		"return 1 PEN", "return 1 PEN 1 MAIN MAIN", "return 1 PEN 0",
		"pay Ana", "pay Ana 0.00", "pay Ana 1", "balance", "balance Ana Paz", "customers all", "limit Ana", "limit Ana None", "limit Ana 1",
	} {
		if got := scriptAnswers(t, "product PEN Pen 2.00\norder Ana\n"+line+"\nstock\norders\n"); got !=
			"order 1\nerror: bad command\nPEN 0\n1 Ana draft 0.00\n" {
			t.Errorf("%s\nsays:\n%s", line, got)
		}
	}
}

// When all of an order has come back, in any pieces, all that it cost has been given back.
func TestScriptAllComesBack(t *testing.T) {
	for range 200 {
		var in strings.Builder
		if rand.Intn(2) == 0 {
			fmt.Fprintf(&in, "code CODE %d%%\n", 1+rand.Intn(100))
		} else {
			fmt.Fprintf(&in, "code CODE %d.%02d\n", 1+rand.Intn(30), rand.Intn(100))
		}
		in.WriteString("order Ana\nuse 1 CODE\n")
		quantities := make([]int, 1+rand.Intn(4))
		for i := range quantities {
			quantities[i] = 1 + rand.Intn(12)
			fmt.Fprintf(&in, "product P%d Name %d.%02d %d%%\nreceive P%d 12\nadd 1 P%d %d\n",
				i, rand.Intn(5), 1+rand.Intn(99), rand.Intn(101), i, i, quantities[i])
		}
		in.WriteString("place 1\nship 1\n")
		for i, left := range quantities {
			for left > 0 {
				n := 1 + rand.Intn(left)
				fmt.Fprintf(&in, "return 1 P%d %d\n", i, n)
				left -= n
			}
		}
		got := scriptAnswers(t, in.String()+"balance Ana\n")
		if !strings.HasSuffix(got, "\nAna owes nothing\n") || strings.Contains(got, "error") || strings.Contains(got, "-") {
			t.Fatalf("%s\nsays:\n%s", in.String(), got)
		}
	}
}
