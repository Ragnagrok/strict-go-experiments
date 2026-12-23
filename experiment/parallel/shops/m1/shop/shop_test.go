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

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"an order", `
# a comment
  # another
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 1
order "Ana Paz"
order Bo
add 1 APPLE 1
add 1 PEN 1
  add   1 APPLE   1
place 1
show 1
stock
orders
orders placed
orders shipped
ship 1
show 1
stock
`, `order 1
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
parcel 1 from MAIN: 2 APPLE, 1 PEN
order 1 Ana Paz: shipped
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
parcel 1 from MAIN: 2 APPLE, 1 PEN
APPLE 8
PEN 0
`},
		{"discounts and taxes, fixed when it is placed", `
product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 10 9.00
bulk APPLE 10 1.25
bulk APPLE 13 0.10
code SPRING 10%
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
receive APPLE 20
receive PEN 1
place 1
product APPLE Other 7.00
bulk APPLE 10 6.00
code SPRING 50%
show 1
order Bo
add 2 APPLE 10
use 2 SPRING
show 2
use 2 none
cancel 2
product APPLE Last 8.00 5%
bulk APPLE 10 1.00
show 2
`, `order 1
order 1 Ana Paz: placed
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
order 2
order 2 Bo: draft
  10 x APPLE Other 6.00 = 60.00
code SPRING -30.00
net 30.00
total 30.00
order 2 Bo: cancelled
  10 x APPLE Other 6.00 = 60.00
total 60.00
`},
		{"an amount is taken line by line, and the tax of each line is rounded", `
product A a 0.05 10%
product B b 0.05 10%
product C c 1.00 0%
code X 1.02 C A
code NIL 1.00 C
order Ana
use 1 NIL
show 1
add 1 A 1
add 1 B 1
show 1
use 1 X
add 1 C 1
show 1
`, `order 1
order 1 Ana: draft
code NIL -0.00
net 0.00
total 0.00
order 1 Ana: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
code NIL -0.00
net 0.10
tax 10% 0.02
total 0.12
order 1 Ana: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 1.00 = 1.00
code X -1.02
net 0.08
tax 10% 0.01
total 0.09
`},
		{"warehouses", `
product APPLE a 1.00
product PEN p 1.00
warehouse SOUTH
receive APPLE 10
move APPLE 4 MAIN SOUTH
order Ana
add 1 APPLE 3
place 1
stock
move APPLE 4 MAIN SOUTH
order Bo
add 2 APPLE 4
place 2
order Cy
add 3 APPLE 3
receive APPLE 1 SOUTH
place 3
receive PEN 1 SOUTH
receive PEN 1
order Di
add 4 PEN 2
place 4
stock
ship 4 SOUTH
orders sending
ship 4
show 4
ship 1 SOUTH
`, `order 1
APPLE 10 (3 reserved)
  MAIN 6 (3 reserved)
  SOUTH 4
PEN 0
error: not enough APPLE in MAIN
order 2
order 3
order 4
APPLE 11 (10 reserved)
  MAIN 6 (6 reserved)
  SOUTH 5 (4 reserved)
PEN 2 (2 reserved)
  MAIN 1 (1 reserved)
  SOUTH 1 (1 reserved)
parcel 1 from SOUTH: 1 PEN
4 Di sending 2.00
parcel 2 from MAIN: 1 PEN
order 4 Di: shipped
  2 x PEN p 1.00 = 2.00
total 2.00
parcel 1 from SOUTH: 1 PEN
parcel 2 from MAIN: 1 PEN
error: order 1 has nothing in SOUTH
`},
		{"what is left of an order that was sending keeps its price", `
product A a 1.00 10%
product B b 3.00 5%
bulk A 10 0.80
code X 5.00
warehouse SOUTH
receive A 6
receive A 6 SOUTH
receive B 1
order Ana
add 1 B 1
add 1 A 12
use 1 X
place 1
ship 1 SOUTH
balance Ana
cancel 1
show 1
stock
balance Ana
cancel 1
`, `order 1
parcel 1 from SOUTH: 6 A
Ana owes 8.36
order 1 Ana: shipped
  6 x A a 0.80 = 4.80
code X -4.80
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from SOUTH: 6 A
A 6
  MAIN 6
B 1
  MAIN 1
Ana owes nothing
error: order 1 is shipped
`},
		{"returns and accounts", `
product A a 0.10
code X 0.20
receive A 9
order "Ana Paz"
add 1 A 3
use 1 X
place 1
ship 1
return 1 A 1
return 1 A 1
return 1 A 2
return 1 A 1
show 1
stock
balance "Ana Paz"
pay "Ana Paz" 2.00
order Bo
order Al
add 2 A 5
limit Bo 0.49
place 2
limit Bo 0.50
place 2
customers
limit Al 0.00
add 3 A 1
place 3
limit Al none
place 3
balance Al
`, `order 1
parcel 1 from MAIN: 3 A
refund 0.03
refund 0.04
error: not enough A was sent
refund 0.03
order 1 Ana Paz: shipped
  3 x A a 0.10 = 0.30
code X -0.20
net 0.10
total 0.10
parcel 1 from MAIN: 3 A
returned 3 A 0.10
A 9
Ana Paz owes nothing
order 2
order 3
error: Bo would owe 0.50, over 0.49
Al owes nothing
Ana Paz is owed 2.00
Bo owes 0.50
error: Al would owe 0.10, over 0.00
Al owes 0.10
`},
		{"by the kilo", `
product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00 0%
warehouse SOUTH
receive APPLE 7.25
receive APPLE 2.75 SOUTH
receive PEN 3.0
order "Ana Paz"
add 1 APPLE 1.250
add 1 PEN 2
place 1
order Bo
add 2 APPLE 2.0
place 2
ship 1
return 1 APPLE 0.5
show 1
stock
move APPLE 0.125 SOUTH MAIN
stock
product APPLE Red 1.00
product PEN Pen 1.00 10% kg
add 2 PEN 1.5
receive PEN 0.5
move PEN 0.5 MAIN SOUTH
bulk PEN 0.5 1.00
return 1 PEN 0.5
`, `order 1
order 2
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 1
  MAIN 1
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.625 kg (2 kg reserved)
  SOUTH 2.625 kg
PEN 1
  MAIN 1
error: APPLE is sold by the kilo
error: PEN is sold by the unit
error: PEN is sold by the unit
error: PEN is sold by the unit
error: PEN is sold by the unit
error: PEN is sold by the unit
error: PEN is sold by the unit
`},
		{"orders that wait", `
product A a 1.00
product B b 1.00
order Ana
add 1 B 1
add 1 A 5
place 1
receive B 1
order Bo
add 2 A 2
place 2
order Cy
add 3 A 3
place 3
product A new 9.00
limit Ana 0.00
orders waiting
ship 1
balance Bo
receive A 4
cancel 1
receive A 1
show 3
cancel 2
ship 3
order Di
add 4 A 4
place 4
return 3 A 1
return 3 A 1
orders
limit Bo 1.00
order Bo
add 5 A 1
place 5
order Ed
add 6 A 1
place 6
cancel 4
cancel 6
stock
`, `order 1
order 1 waits for B
order 2
order 2 waits for A
order 3
order 3 waits for A
1 Ana waiting 6.00
2 Bo waiting 2.00
3 Cy waiting 3.00
error: order 1 is waiting
Bo owes 2.00
order 2 placed
order 3 placed
order 3 Cy: placed
  3 x A a 1.00 = 3.00
total 3.00
parcel 1 from MAIN: 3 A
order 4
order 4 waits for A
refund 1.00
refund 1.00
order 4 placed
1 Ana cancelled 6.00
2 Bo cancelled 2.00
3 Cy shipped 3.00
4 Di placed 36.00
order 5
error: Bo would owe 9.00, over 1.00
order 6
order 6 waits for A
order 6 placed
A 4
B 1
`},
		{"the order of the errors", `
product A a 1.00
product K k 1.00 kg
receive Z 1.5 NO
receive A 1.5 NO
move Z 1.5 NO NOT
move A 1.5 NO NOT
move A 1.5 MAIN NOT
move A 1 MAIN MAIN
bulk Z 1.5 1.00
code X 1% A Z Y
warehouse MAIN
order Ana
add 2 Z 1.5
add 1 Z 1.5
remove 2 A
remove 1 A
use 2 NO
use 1 NO
use 2 none
place 2
place 1
add 1 A 1
ship 2 NO
ship 1 NO
ship 1 MAIN
return 2 Z 1.5 NO
return 1 Z 1.5 NO
return 1 Z 1.5
receive A 1
place 1
place 1
add 1 Z 1
add 1 A 1.5
add 1 A 1
remove 1 Z
use 1 NO
use 1 none
return 1 A 1.5
ship 1
ship 1
return 1 Z 1.5
return 1 K 1
return 1 A 1.5
return 1 A 2
cancel 1
cancel 2
show 2
pay Bo 1.00
balance Bo
limit Bo none
`, `error: no product Z
error: no warehouse NO
error: no product Z
error: no warehouse NO
error: no warehouse NOT
error: not enough A in MAIN
error: no product Z
error: no product Z
error: warehouse MAIN exists
order 1
error: no order 2
error: no product Z
error: no order 2
error: order 1 has no A
error: no order 2
error: no code NO
error: no order 2
error: no order 2
error: order 1 is empty
error: no order 2
error: no warehouse NO
error: order 1 is draft
error: no order 2
error: no warehouse NO
error: order 1 is draft
error: order 1 is placed
error: no product Z
error: A is sold by the unit
error: order 1 is placed
error: order 1 is placed
error: no code NO
error: order 1 is placed
error: order 1 is placed
parcel 1 from MAIN: 1 A
error: order 1 is shipped
error: order 1 has no Z
error: order 1 has no K
error: A is sold by the unit
error: not enough A was sent
error: order 1 is shipped
error: no order 2
error: no order 2
error: no customer Bo
error: no customer Bo
error: no customer Bo
`},
		{"an order that is sending and has returns is not cancelled", `
product A a 1.00
warehouse S
receive A 1
receive A 1 S
order Ana
add 1 A 2
place 1
ship 1 MAIN
return 1 A 1 S
cancel 1
stock
balance Ana
`, `order 1
parcel 1 from MAIN: 1 A
refund 1.00
error: order 1 has returns
A 2 (1 reserved)
  S 2 (1 reserved)
Ana owes 1.00
`},
		{"figures that do not fit in 64 bits when multiplied", `
product A a 9999999.99 100% kg
receive A 999999.999
order Ana
add 1 A 999999.999
place 1
ship 1
return 1 A 999999.999
balance Ana
`, "order 1\nparcel 1 from MAIN: 999999.999 kg A\nrefund 19999999960000.00\nAna owes nothing\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// randomCommand is about few things, so that they meet often.
func randomCommand(r *rand.Rand) string {
	one := func(words ...string) string { return words[r.Intn(len(words))] }
	sku := func() string { return one("A", "B", "K", "K", "A", "NO") }
	qty := func() string { return one("1", "2", "3", "5", "8", "0.5", "1.25", "2.0") }
	price := func() string { return one("0.01", "0.07", "1.00", "1.15", "3.33") }
	place := func() string { return one("MAIN", "SOUTH", "EAST") }
	customer := func() string { return one("Ana", `"Bo Paz"`, "Cy") }
	order := func() int { return 1 + r.Intn(8) }
	tax := func() string { return one("", " 0%", " 10%", " 21%") }
	switch r.Intn(24) {
	case 0:
		return fmt.Sprintf("product %s x %s%s", one("A", "B"), price(), tax())
	case 1:
		return fmt.Sprintf("product K x %s%s kg", price(), tax())
	case 2:
		return fmt.Sprintf("bulk %s %s %s", sku(), qty(), price())
	case 3:
		return fmt.Sprintf("code %s %s%s", one("X", "Y"), one("10%", "33%", "100%", "0.50", "4.00"), one("", " A", " K B"))
	case 4:
		return "warehouse " + place()
	case 5, 6:
		return fmt.Sprintf("receive %s %s %s", sku(), qty(), place())
	case 7:
		return fmt.Sprintf("move %s %s %s %s", sku(), qty(), place(), place())
	case 8:
		return "order " + customer()
	case 9, 10, 11, 12:
		return fmt.Sprintf("add %d %s %s", order(), sku(), qty())
	case 13:
		return fmt.Sprintf("remove %d %s", order(), sku())
	case 14:
		return fmt.Sprintf("use %d %s", order(), one("X", "Y", "none"))
	case 15, 16, 17:
		return fmt.Sprintf("place %d", order())
	case 18:
		return fmt.Sprintf("ship %d %s", order(), place())
	case 19:
		return fmt.Sprintf("ship %d", order())
	case 20:
		return fmt.Sprintf("cancel %d", order())
	case 21, 22:
		return fmt.Sprintf("return %d %s %s %s", order(), sku(), qty(), place())
	default:
		return one("pay "+customer()+" "+price(), "limit "+customer()+" "+one("5.00", "none", "none"))
	}
}

// everything is all that the shop can write about itself.
func everything(t *testing.T, s *Shop) string {
	t.Helper()
	var all strings.Builder
	commands := []string{"stock", "orders", "customers"}
	for _, o := range s.Orders {
		commands = append(commands, fmt.Sprintf("show %d", o.Number))
	}
	for _, c := range commands {
		text, err := s.Do(c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		all.WriteString(text)
	}
	return all.String()
}

// checkShop says what does not agree in the shop, or "".
func checkShop(s *Shop) string {
	type shelf struct {
		w   *Warehouse
		sku string
	}
	reserved := map[shelf]Qty{}
	waiting := map[*Order]bool{}
	for _, o := range s.Waiting {
		waiting[o] = true
	}
	for _, o := range s.Orders {
		if waiting[o] != (o.State == Waiting) {
			return fmt.Sprintf("order %d is %s, and in the queue: %v", o.Number, o.State, waiting[o])
		}
		sent := map[string]Qty{}
		for _, p := range o.Parcels {
			for _, i := range p.Items {
				sent[i.SKU] += i.Qty
			}
		}
		b := s.bill(o)
		if sum := b.Net + b.Discount; b.Total < b.Net || len(b.Lines) != len(o.Lines) || sum < 0 {
			return fmt.Sprintf("order %d has the bill %+v", o.Number, b)
		}
		for i, l := range o.Lines {
			var kept Qty
			for w, q := range l.Reserved {
				reserved[shelf{w, l.SKU}] += q
				kept += q
			}
			want := Qty(0)
			if o.State == Placed || o.State == Sending {
				want = l.Qty - l.Sent
			}
			switch paid := b.Lines[i].Net + b.Lines[i].Tax; {
			case kept != want:
				return fmt.Sprintf("order %d, %s, has %d of %s reserved, not %d", o.Number, o.State, kept, l.SKU, want)
			case l.Sent != sent[l.SKU] || l.Returned > l.Sent || o.State == Shipped && l.Sent != l.Qty:
				return fmt.Sprintf("order %d, %s: %+v, and the parcels have %d", o.Number, o.State, l, sent[l.SKU])
			case l.Refunded > paid || l.Returned == l.Qty && l.Refunded != paid:
				return fmt.Sprintf("order %d: %+v, and it cost %v", o.Number, l, paid)
			}
		}
	}
	for _, w := range s.Warehouses {
		for sku, has := range w.Shelves {
			if has.Reserved != reserved[shelf{w, sku}] || has.There < has.Reserved {
				return fmt.Sprintf("%s has %+v of %s, and the orders have %d", w.Name, has, sku, reserved[shelf{w, sku}])
			}
		}
	}
	return ""
}

// With random commands: what the shop keeps agrees after each, one that fails changes nothing, nothing is made or lost, and no
// order waits for what there is.
func TestRandomCommands(t *testing.T) {
	for seed := range int64(300) {
		r := rand.New(rand.NewSource(seed))
		s := New()
		var script []string
		failed := func(why string) {
			t.Helper()
			t.Fatalf("seed %d: %s, after:\n%s", seed, why, strings.Join(script, "\n"))
		}
		in := map[string]Qty{} // what came in, less what was sent
		for range 250 {
			line := randomCommand(r)
			script = append(script, line)
			before := everything(t, s)
			answer, err := s.Do(line)
			if err != nil {
				if err == errBadCommand || answer != "" || everything(t, s) != before {
					failed("a command with the error " + err.Error() + " did something")
				}
				continue
			}
			if why := checkShop(s); why != "" {
				failed(why)
			}
			command, _ := readCommand(line)
			switch c := command.(type) {
			case Receive:
				in[c.SKU] += c.Qty
			case Return:
				in[c.SKU] += c.Qty
			case Ship:
				o := s.Orders[c.Order-1]
				for _, p := range o.Parcels[len(o.Parcels)-strings.Count(answer, "\n"):] {
					for _, i := range p.Items {
						in[i.SKU] -= i.Qty
					}
				}
			}
			switch command.(type) {
			case Receive, Return, Cancel:
				if more := s.placeWaiting(); more != "" {
					failed("there was enough for " + more)
				}
			}
			for sku := range s.Products {
				if there := s.stockTotal(sku).There; there != in[sku] {
					failed(fmt.Sprintf("there is %d of %s, not %d", there, sku, in[sku]))
				}
			}
		}
	}
}
