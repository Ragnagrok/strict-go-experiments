package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// Each script has its commands after "> ", and what each writes below it.
func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, script string }{
		{"lines", `
>
>    # nothing
> product  APPLE   "Red apple" 1.50  
> stock
APPLE 0
> stock now
error: bad command
> Stock
error: bad command
> "stock"
error: bad command
> product "APPLE" Red 1.50
error: bad command
> product APPLE "" 1.50
error: bad command
> product APPLE "Red"x 1.50
error: bad command
> product APPLE Re"d 1.50
error: bad command
> product APPLE "Red 1.50
error: bad command
> product APPLE Red 0.00
error: bad command
> product APPLE Red 01.50
error: bad command
> product APPLE Red 1.5
error: bad command
> product APPLE Red 12345678.00
error: bad command
> product aPPLE Red 1.50
error: bad command
> product APPLE Red 1.50 05%
error: bad command
> product APPLE Red 1.50 101%
error: bad command
> product APPLE Red 1.50 kg 5%
error: bad command
> code C 0%
error: bad command
> code C 0.00
error: bad command
> code none 5%
error: bad command
> receive APPLE 0
error: bad command
> receive APPLE 0.000
error: bad command
> receive APPLE 1.
error: bad command
> receive APPLE 1.2345
error: bad command
> receive APPLE 1000000
error: bad command
> show 0
error: bad command
> orders lost
error: bad command
> order Ana Paz
error: bad command
> order "Ana"
order 1
> balance Ana
Ana owes nothing
`},
		{"orders", `
> product APPLE "Red apple" 1.50
> product PEN "Blue pen" 2.00
> receive APPLE 10
> receive PEN 1
> order "Ana Paz"
order 1
> add 1 APPLE 1
> add 1 PEN 1
> add 1 APPLE 1
> place 1
> show 1
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
> stock
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
> order Bo
order 2
> orders
1 Ana Paz placed 5.00
2 Bo draft 0.00
> orders placed
1 Ana Paz placed 5.00
> place 2
error: order 2 is empty
> place 3
error: no order 3
> add 3 NONE 1
error: no order 3
> add 1 NONE 1
error: no product NONE
> add 1 PEN 1
error: order 1 is placed
> remove 1 NONE
error: order 1 is placed
> remove 2 PEN
error: order 2 has no PEN
> ship 2
error: order 2 is draft
> add 2 PEN 1
> product PEN Pen 3.00
> cancel 2
> product PEN Biro 4.00
> show 2
order 2 Bo: cancelled
  1 x PEN Pen 3.00 = 3.00
total 3.00
> cancel 2
error: order 2 is cancelled
> ship 1
parcel 1 from MAIN: 2 APPLE, 1 PEN
> cancel 1
error: order 1 is shipped
> stock
APPLE 8
PEN 0
`},
		{"taxes and discounts", `
> product APPLE "Red apple" 1.50 10%
> product PEN "Blue pen" 2.00 21%
> bulk APPLE 20 1.00
> bulk APPLE 10 1.30
> bulk APPLE 10 1.25
> bulk NONE 1.5 1.00
error: no product NONE
> bulk PEN 1.5 1.00
error: PEN is sold by the unit
> code SPRING 10%
> code SPRING 10% PEN NONE NADA
error: no product NONE
> receive APPLE 50
> receive PEN 50
> order "Ana Paz"
order 1
> use 1 WINTER
error: no code WINTER
> use 1 SPRING
> show 1
order 1 Ana Paz: draft
code SPRING -0.00
net 0.00
total 0.00
> add 1 APPLE 12
> add 1 PEN 1
> place 1
> code SPRING 50%
> bulk APPLE 10 0.01
> show 1
order 1 Ana Paz: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
> use 1 none
error: order 1 is placed
> order Bo
order 2
> add 2 PEN 2
> add 2 APPLE 2
> code OFF 5.00
> use 2 OFF
> show 2
order 2 Bo: draft
  2 x PEN Blue pen 2.00 = 4.00
  2 x APPLE Red apple 1.50 = 3.00
code OFF -5.00
net 2.00
tax 10% 0.20
tax 21% 0.00
total 2.20
> code OFF 5.00 APPLE
> product APPLE "Red apple" 1.50
> show 2
order 2 Bo: draft
  2 x PEN Blue pen 2.00 = 4.00
  2 x APPLE Red apple 1.50 = 3.00
code OFF -3.00
net 4.00
tax 21% 0.84
total 4.84
> use 2 none
> orders draft
2 Bo draft 7.84
`},
		{"the tax is that of each line", `
> product A A 0.05 10%
> product B B 0.05 10%
> order Ana
order 1
> add 1 A 1
> add 1 B 1
> show 1
order 1 Ana: draft
  1 x A A 0.05 = 0.05
  1 x B B 0.05 = 0.05
net 0.10
tax 10% 0.02
total 0.12
`},
		{"warehouses", `
> product APPLE Apple 1.00
> product PEN Pen 2.00
> warehouse SOUTH
> warehouse MAIN
error: warehouse MAIN exists
> receive APPLE 6
> receive APPLE 4 SOUTH
> receive APPLE 4 NORTH
error: no warehouse NORTH
> receive PEN 1
> receive PEN 5 SOUTH
> move APPLE 1 NORTH WEST
error: no warehouse NORTH
> move APPLE 5 SOUTH MAIN
error: not enough APPLE in SOUTH
> order Ana
order 1
> add 1 PEN 2
> add 1 APPLE 8
> place 1
> stock
APPLE 10 (8 reserved)
  MAIN 6 (6 reserved)
  SOUTH 4 (2 reserved)
PEN 6 (2 reserved)
  MAIN 1
  SOUTH 5 (2 reserved)
> move APPLE 3 SOUTH MAIN
error: not enough APPLE in SOUTH
> ship 1 NORTH
error: no warehouse NORTH
> ship 1 SOUTH
parcel 1 from SOUTH: 2 PEN, 2 APPLE
> ship 1 SOUTH
error: order 1 has nothing in SOUTH
> orders sending
1 Ana sending 12.00
> ship 1
parcel 2 from MAIN: 6 APPLE
> show 1
order 1 Ana: shipped
  2 x PEN Pen 2.00 = 4.00
  8 x APPLE Apple 1.00 = 8.00
total 12.00
parcel 1 from SOUTH: 2 PEN, 2 APPLE
parcel 2 from MAIN: 6 APPLE
> stock
APPLE 2
  SOUTH 2
PEN 4
  MAIN 1
  SOUTH 3
`},
		{"cancelling what is being sent", `
> product APPLE Apple 1.00 10%
> product PEN Pen 2.00
> bulk APPLE 8 0.50
> code TWO 2.00
> warehouse SOUTH
> receive APPLE 6
> receive APPLE 4 SOUTH
> receive PEN 5
> order Ana
order 1
> add 1 PEN 2
> add 1 APPLE 8
> use 1 TWO
> place 1
> balance Ana
Ana owes 6.40
> ship 1 SOUTH
parcel 1 from SOUTH: 2 APPLE
> cancel 1
> show 1
order 1 Ana: shipped
  2 x APPLE Apple 0.50 = 1.00
code TWO -1.00
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from SOUTH: 2 APPLE
> stock
APPLE 8
  MAIN 6
  SOUTH 2
PEN 5
  MAIN 5
`},
		{"returns and accounts", `
> product APPLE Apple 1.00
> product PEN Pen 1.00
> bulk APPLE 3 0.33
> code CENT 0.01
> warehouse SOUTH
> receive APPLE 3
> receive PEN 3 SOUTH
> balance Ana
error: no customer Ana
> pay Ana 1.00
error: no customer Ana
> limit Ana 0.00
error: no customer Ana
> order Ana
order 1
> add 1 APPLE 3
> add 1 PEN 1
> use 1 CENT
> limit Ana 1.97
> place 1
error: Ana would owe 1.98, over 1.97
> limit Ana none
> return 1 APPLE 1 NORTH
error: no warehouse NORTH
> return 1 APPLE 1
error: order 1 is draft
> place 1
> ship 1 MAIN
parcel 1 from MAIN: 3 APPLE
> return 1 NONE 1.5
error: order 1 has no NONE
> return 1 PEN 1.5
error: PEN is sold by the unit
> return 1 PEN 1
error: not enough PEN was sent
> return 1 APPLE 2 SOUTH
refund 0.65
> cancel 1
error: order 1 has returns
> return 1 APPLE 2
error: not enough APPLE was sent
> return 1 APPLE 1
refund 0.33
> show 1
order 1 Ana: sending
  3 x APPLE Apple 0.33 = 0.99
  1 x PEN Pen 1.00 = 1.00
code CENT -0.01
net 1.98
total 1.98
parcel 1 from MAIN: 3 APPLE
returned 3 APPLE 0.98
> balance Ana
Ana owes 1.00
> pay Ana 1.00
> pay Ana 0.00
error: bad command
> order "A b"
order 2
> customers
A b owes nothing
Ana owes nothing
> pay Ana 2.00
> balance Ana
Ana is owed 2.00
`},
		{"by the kilo", `
> product APPLE "Red apple" 1.50 kg
> product PEN "Blue pen" 2.00
> product APPLE "Red apple" 1.50 5%
error: APPLE is sold by the kilo
> product PEN "Blue pen" 2.00 0% kg
error: PEN is sold by the unit
> stock
APPLE 0 kg
PEN 0
> receive APPLE 7.250
> receive PEN 2.0
> receive PEN 2.5 NORTH
error: no warehouse NORTH
> receive PEN 2.5
error: PEN is sold by the unit
> warehouse SOUTH
> receive APPLE 2.75 SOUTH
> order "Ana Paz"
order 1
> add 1 APPLE 1.25
> add 1 PEN 2
> place 1
> add 1 PEN 0.5
error: PEN is sold by the unit
> order Bo
order 2
> add 2 APPLE 2
> place 2
> stock
APPLE 10 kg (3.25 kg reserved)
  MAIN 7.25 kg (3.25 kg reserved)
  SOUTH 2.75 kg
PEN 2 (2 reserved)
  MAIN 2 (2 reserved)
> ship 1
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
> return 1 APPLE 0.5
refund 0.75
> show 1
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
`},
		{"waiting", `
> product APPLE Apple 1.00
> product PEN Pen 1.00
> order Ana
order 1
> add 1 APPLE 5
> add 1 PEN 1
> limit Ana 4.00
> place 1
error: Ana would owe 6.00, over 4.00
> limit Ana 6.00
> place 1
order 1 waits for APPLE
> place 1
error: order 1 is waiting
> ship 1
error: order 1 is waiting
> balance Ana
Ana owes 6.00
> product APPLE Fruit 9.00
> order Bo
order 2
> add 2 APPLE 3
> place 2
order 2 waits for APPLE
> order Cy
order 3
> add 3 APPLE 1
> place 3
order 3 waits for APPLE
> orders waiting
1 Ana waiting 6.00
2 Bo waiting 27.00
3 Cy waiting 9.00
> receive APPLE 4
order 2 placed
order 3 placed
> receive PEN 1
> receive APPLE 3
> ship 3
parcel 1 from MAIN: 1 APPLE
> cancel 2
order 1 placed
> show 1
order 1 Ana: placed
  5 x APPLE Apple 1.00 = 5.00
  1 x PEN Pen 1.00 = 1.00
total 6.00
> order Di
order 4
> add 4 APPLE 2
> place 4
order 4 waits for APPLE
> return 3 APPLE 1
refund 9.00
order 4 placed
> order Ed
order 5
> add 5 PEN 1
> place 5
order 5 waits for PEN
> cancel 5
> receive PEN 1
> orders cancelled
2 Bo cancelled 27.00
5 Ed cancelled 1.00
`},
		{"large numbers", `
> product GOLD Gold 9999999.99 100% kg
> receive GOLD 999999.999
> order Ana
order 1
> add 1 GOLD 999999.999
> place 1
> ship 1
parcel 1 from MAIN: 999999.999 kg GOLD
> return 1 GOLD 999999.999
refund 19999999960000.00
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			var input strings.Builder
			for l := range strings.Lines(c.script) {
				if command, ok := strings.CutPrefix(l, ">"); ok {
					input.WriteString(strings.TrimPrefix(command, " "))
				}
			}
			s := New()
			var got strings.Builder
			got.WriteString("\n")
			for l := range strings.Lines(c.script) {
				if command, ok := strings.CutPrefix(l, ">"); ok {
					got.WriteString(l + s.Answer(strings.TrimSuffix(command, "\n")))
				}
			}
			if got.String() != c.script {
				t.Errorf("got:%s\nwant:%s", got.String(), c.script)
			}
			if all := answers(t, input.String()); strings.Count(all, "\n") != strings.Count(c.script, "\n")-strings.Count(input.String(), "\n")-1 {
				t.Errorf("Run says something else:\n%s", all)
			}
		})
	}
}

func everything(s *Shop) string {
	out := s.Answer("stock") + s.Answer("customers")
	for _, o := range s.orders {
		out += s.Answer(fmt.Sprintf("show %d", o.number))
	}
	return out
}

func randomCommand() string {
	pick := func(from ...string) string { return from[rand.Intn(len(from))] }
	order := 1 + rand.Intn(8)
	sku, w, who := pick("A", "B", "K"), pick("MAIN", "SOUTH", "NORTH"), pick("Ana", "Bo")
	qty := pick("1", "2", "3", "5", "0.5", "1.125")
	price := pick("0.01", "0.33", "1.05", "7.77")
	switch rand.Intn(22) {
	case 0:
		return "product " + pick("A x "+price+" 7%", "B y "+price, "K z "+price+" 21% kg", "K z "+price)
	case 1:
		return fmt.Sprintf("bulk %s %s %s", sku, qty, price)
	case 2:
		return "code " + pick("C 15%", "C 0.50", "D 33% A", "D 9.99 K B")
	case 3:
		return "warehouse " + w
	case 4, 5, 6:
		return fmt.Sprintf("receive %s %s %s", sku, qty, w)
	case 7:
		return fmt.Sprintf("move %s %s %s MAIN", sku, qty, w)
	case 8:
		return "order " + who
	case 9, 10, 11:
		return fmt.Sprintf("add %d %s %s", order, sku, qty)
	case 12:
		return fmt.Sprintf("remove %d %s", order, sku)
	case 13:
		return fmt.Sprintf("use %d %s", order, pick("C", "D", "none"))
	case 14, 15:
		return fmt.Sprintf("place %d", order)
	case 16:
		return fmt.Sprintf("ship %d", order)
	case 17:
		return fmt.Sprintf("ship %d %s", order, w)
	case 18:
		return fmt.Sprintf("cancel %d", order)
	case 19:
		return fmt.Sprintf("return %d %s %s %s", order, sku, qty, w)
	case 20:
		return fmt.Sprintf("pay %s %s", who, price)
	default:
		return fmt.Sprintf("limit %s %s", who, pick("20.00", "none"))
	}
}

// What has to be true after any command.
func check(s *Shop) error {
	reserved := map[*product]Qty{}
	for _, o := range s.orders {
		total := Money(0)
		for i, l := range o.lines {
			paid := o.bill().lines[i].paid()
			total += paid
			held := Qty(0)
			for _, q := range l.reserved {
				held += q
			}
			reserved[l.product] += held
			open := o.state == placed || o.state == sending || o.state == shipped
			switch {
			case open && held+l.sent != l.qty, !open && held+l.sent != 0:
				return fmt.Errorf("order %d, %s: %s with %v held and %v sent of %v", o.number, l.product.sku, o.state, held, l.sent, l.qty)
			case l.returned > l.sent || l.refunded > paid || l.returned == l.qty && l.refunded != paid:
				return fmt.Errorf("order %d, %s: %v refunded of %v", o.number, l.product.sku, l.refunded, paid)
			}
		}
		if total != o.bill().total {
			return fmt.Errorf("order %d: its lines are %v", o.number, total)
		}
		if (o.state == waiting) != strings.Contains(fmt.Sprint(s.waiting), fmt.Sprintf("%p", o)) {
			return fmt.Errorf("order %d: %s, and the queue says another thing", o.number, o.state)
		}
		if o.state == waiting && o.lacks() == nil {
			return fmt.Errorf("order %d waits for nothing", o.number)
		}
	}
	for _, p := range s.products {
		if p.all().reserved != reserved[p] {
			return fmt.Errorf("%s: %v reserved, and %v in orders", p.sku, p.all().reserved, reserved[p])
		}
		for w, h := range p.stock {
			if h.reserved < 0 || h.free() < 0 {
				return fmt.Errorf("%s in %s: %v", p.sku, w, h)
			}
		}
	}
	return nil
}

func TestRandomCommands(t *testing.T) {
	seen := map[state]bool{}
	for range 300 {
		s := New()
		var script strings.Builder
		for _, l := range []string{"product A x 1.00", "product B y 2.00 10%", "product K z 3.00 kg", "warehouse SOUTH"} {
			s.Answer(l)
			script.WriteString(l + "\n")
		}
		for range 150 {
			l, before := randomCommand(), everything(s)
			script.WriteString(l + "\n")
			answer := s.Answer(l)
			if strings.HasPrefix(answer, "error") && everything(s) != before {
				t.Fatalf("%q changes something:\n%s", answer, script.String())
			}
			if answer == failure(errCommand) {
				t.Fatalf("%q is a bad command", l)
			}
			if err := check(s); err != nil {
				t.Fatalf("%v:\n%s", err, script.String())
			}
		}
		for _, o := range s.orders {
			seen[o.state] = true
		}
	}
	if len(seen) != 6 {
		t.Errorf("only these states: %v", seen)
	}
}
