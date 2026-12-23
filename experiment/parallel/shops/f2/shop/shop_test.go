package shop

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// These are the tests of the whole: scripts with what they write, and random commands with what has to hold after each.

func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSaysNothing(t *testing.T) {
	if got := answers(t, ""); got != "" {
		t.Errorf("says %q", got)
	}
}

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"orders", `
# a comment
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
order "Ana Paz"
order Bo
add 1 APPLE 2
add 1 PEN 1
add 1 APPLE 1
place 1
receive PEN 1
stock
show 1
orders
product APPLE Green 9.00
show 1
orders placed
orders draft
ship 1
ship 1
cancel 1
stock
`, `order 1
order 2
order 1 waits for PEN
order 1 placed
APPLE 10 (3 reserved)
PEN 1 (1 reserved)
order 1 Ana Paz: placed
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
1 Ana Paz placed 6.50
2 Bo draft 0.00
order 1 Ana Paz: placed
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
1 Ana Paz placed 6.50
2 Bo draft 0.00
parcel 1 from MAIN: 3 APPLE, 1 PEN
error: order 1 is shipped
error: order 1 is shipped
APPLE 7
PEN 0
`},
		{"errors of orders, in their order", `
add 1 APPLE 1.5
order Ana
add 1 APPLE 1.5
product APPLE A 1.00
add 1 APPLE 1.5
place 1
remove 1 APPLE
use 1 SPRING
add 1 APPLE 1
ship 1 SOUTH
ship 1 MAIN
return 1 PEN 1.5 SOUTH
return 1 PEN 1.5
place 1
add 1 PEN 1
add 1 APPLE 1.5
add 1 APPLE 1
use 1 SPRING
use 1 none
remove 1 PEN
place 1
ship 1
receive APPLE 1
return 1 PEN 1.5
cancel 1
cancel 1
show 2
`, `error: no order 1
order 1
error: no product APPLE
error: APPLE is sold by the unit
error: order 1 is empty
error: order 1 has no APPLE
error: no code SPRING
error: no warehouse SOUTH
error: order 1 is draft
error: no warehouse SOUTH
error: order 1 is draft
order 1 waits for APPLE
error: no product PEN
error: APPLE is sold by the unit
error: order 1 is waiting
error: no code SPRING
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
error: order 1 is waiting
order 1 placed
error: order 1 is placed
error: order 1 is cancelled
error: no order 2
`},
		{"taxes and discounts", `
product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 12 1.25
bulk APPLE 100 1.00
bulk NONE 1 1.00
code SPRING 10%
code OFF 16.00 PEN APPLE
code BAD 1.00 PEN NONE NADA
order "Ana Paz"
use 1 SPRING
show 1
add 1 APPLE 12
add 1 PEN 1
receive APPLE 50
receive PEN 50
show 1
use 1 OFF
show 1
code OFF 0.50 PEN
show 1
place 1
code OFF 1.00
bulk APPLE 12 9.00
product PEN Pen 1.00
orders
order Bo
add 2 PEN 1
show 2
use 2 OFF
cancel 2
product PEN Pen 7.00
show 2
`, `error: no product NONE
error: no product NONE
order 1
order 1 Ana Paz: draft
code SPRING -0.00
net 0.00
total 0.00
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code OFF -16.00
net 1.00
tax 10% 0.00
tax 21% 0.21
total 1.21
order 1 Ana Paz: draft
  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code OFF -0.50
net 16.50
tax 10% 1.50
tax 21% 0.32
total 18.32
1 Ana Paz placed 18.32
order 2
order 2 Bo: draft
  1 x PEN Pen 1.00 = 1.00
total 1.00
order 2 Bo: cancelled
  1 x PEN Pen 1.00 = 1.00
code OFF -1.00
net 0.00
total 0.00
`},
		{"the tax is of each line", `
product A A 0.05 10%
product B B 0.05 10%
order Ana
add 1 A 1
add 1 B 1
show 1
`, `order 1
order 1 Ana: draft
  1 x A A 0.05 = 0.05
  1 x B B 0.05 = 0.05
net 0.10
tax 10% 0.02
total 0.12
`},
		{"warehouses", `
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
warehouse MAIN
warehouse SOUTH
warehouse SOUTH
receive APPLE 6 SOUTH
receive APPLE 4
receive PEN 1 WEST
receive PEN 3
move APPLE 5 MAIN WEST
move APPLE 5 WEST EAST
move APPLE 5 MAIN SOUTH
order Ana
add 1 APPLE 5
add 1 PEN 2
order Bo
add 2 APPLE 5
place 1
place 2
stock
move APPLE 2 SOUTH MAIN
move APPLE 1 MAIN SOUTH
ship 2 SOUTH
ship 2 SOUTH
orders sending
show 2
cancel 2
show 2
ship 1
show 1
stock
`, `error: warehouse MAIN exists
error: warehouse SOUTH exists
error: no warehouse WEST
error: no warehouse WEST
error: no warehouse WEST
error: not enough APPLE in MAIN
order 1
order 2
APPLE 10 (10 reserved)
  MAIN 4 (4 reserved)
  SOUTH 6 (6 reserved)
PEN 3 (2 reserved)
  MAIN 3 (2 reserved)
error: not enough APPLE in SOUTH
error: not enough APPLE in MAIN
parcel 1 from SOUTH: 1 APPLE
error: order 2 has nothing in SOUTH
2 Bo sending 7.50
order 2 Bo: sending
  5 x APPLE Red apple 1.50 = 7.50
total 7.50
parcel 1 from SOUTH: 1 APPLE
order 2 Bo: shipped
  1 x APPLE Red apple 1.50 = 1.50
total 1.50
parcel 1 from SOUTH: 1 APPLE
parcel 1 from MAIN: 2 PEN
parcel 2 from SOUTH: 5 APPLE
order 1 Ana: shipped
  5 x APPLE Red apple 1.50 = 7.50
  2 x PEN Blue pen 2.00 = 4.00
total 11.50
parcel 1 from MAIN: 2 PEN
parcel 2 from SOUTH: 5 APPLE
APPLE 4
  MAIN 4
PEN 1
  MAIN 1
`},
		{"a cancelled part counts the code and the taxes again", `
product A Aa 1.00 10%
product B Bb 2.00
bulk A 5 0.50
code C 3.00
warehouse W
receive A 4
receive A 2 W
receive B 1 W
order Ana
add 1 B 1
add 1 A 6
use 1 C
place 1
show 1
ship 1 MAIN
cancel 1
show 1
balance Ana
stock
`, `order 1
order 1 Ana: placed
  1 x B Bb 2.00 = 2.00
  6 x A Aa 0.50 = 3.00
code C -3.00
net 2.00
tax 10% 0.20
total 2.20
parcel 1 from MAIN: 4 A
order 1 Ana: shipped
  4 x A Aa 0.50 = 2.00
code C -2.00
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from MAIN: 4 A
Ana owes nothing
A 2
  W 2
B 1
  W 1
`},
		{"returns and accounts", `
product APPLE Apple 1.00
product PEN Pen 5.00
bulk APPLE 3 0.33
code TEN 0.01 APPLE
receive APPLE 3
receive PEN 9
balance Ana
pay Ana 1.00
limit Ana none
order Ana
order "Bo B"
balance "Bo B"
add 1 APPLE 3
add 1 PEN 1
use 1 TEN
place 1
return 1 APPLE 1
ship 1
return 1 APPLE 1 SOUTH
return 1 NADA 1
return 1 APPLE 4
return 1 APPLE 1
return 1 APPLE 1
return 1 APPLE 2
return 1 APPLE 1
return 1 PEN 1
show 1
customers
pay Ana 2.00
customers
order Ana
add 3 PEN 1
limit Ana 2.99
place 3
limit Ana 3.00
place 3
limit "Bo B" 0.00
add 2 PEN 90
place 2
limit "Bo B" none
place 2
customers
cancel 2
customers
stock
`, `error: no customer Ana
error: no customer Ana
error: no customer Ana
order 1
order 2
Bo B owes nothing
error: order 1 is placed
parcel 1 from MAIN: 3 APPLE, 1 PEN
error: no warehouse SOUTH
error: order 1 has no NADA
error: not enough APPLE was sent
refund 0.33
refund 0.32
error: not enough APPLE was sent
refund 0.33
refund 5.00
order 1 Ana: shipped
  3 x APPLE Apple 0.33 = 0.99
  1 x PEN Pen 5.00 = 5.00
code TEN -0.01
net 5.98
total 5.98
parcel 1 from MAIN: 3 APPLE, 1 PEN
returned 3 APPLE 0.98
returned 1 PEN 5.00
Ana owes nothing
Bo B owes nothing
Ana is owed 2.00
Bo B owes nothing
order 3
error: Ana would owe 3.00, over 2.99
error: Bo B would owe 450.00, over 0.00
order 2 waits for PEN
Ana owes 3.00
Bo B owes 450.00
Ana owes 3.00
Bo B owes nothing
APPLE 3
PEN 9 (1 reserved)
`},
		{"by the kilo", `
product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00 0%
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00 5% kg
warehouse SOUTH
receive APPLE 7.25
receive APPLE 2.750 SOUTH
receive PEN 1.5 WEST
receive PEN 1.5
receive PEN 1.0
move PEN 0.5 MAIN WEST
move PEN 0.5 MAIN SOUTH
bulk PEN 0.5 1.00
order "Ana Paz"
add 1 APPLE 1.25
add 1 PEN 2
place 1
receive PEN 1 SOUTH
order Bo
add 2 APPLE 2
place 2
ship 1 MAIN
return 1 PEN 0.5
return 1 PEN 2
return 1 APPLE 0.5
cancel 1
show 1
stock
`, `error: APPLE is sold by the kilo
error: PEN is sold by the unit
error: no warehouse WEST
error: PEN is sold by the unit
error: no warehouse WEST
error: PEN is sold by the unit
error: PEN is sold by the unit
order 1
order 1 waits for PEN
order 1 placed
order 2
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
error: PEN is sold by the unit
error: not enough PEN was sent
refund 0.75
error: order 1 has returns
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 1 (1 reserved)
  SOUTH 1 (1 reserved)
`},
		{"orders that wait", `
product A A 1.00
product B B 1.00
receive A 5
order Ana
add 1 A 9
order Bo
add 2 A 5
add 2 B 1
order Cy
add 3 A 2
place 1
place 2
product A New 7.00
place 3
orders waiting
orders placed
show 1
receive B 1
receive A 2
ship 1
place 1
cancel 3
cancel 1
show 1
orders
balance Ana
`, `order 1
order 2
order 3
order 1 waits for A
order 2 waits for B
1 Ana waiting 9.00
2 Bo waiting 6.00
3 Cy placed 14.00
order 1 Ana: waiting
  9 x A A 1.00 = 9.00
total 9.00
order 2 placed
error: order 1 is waiting
error: order 1 is waiting
order 1 Ana: cancelled
  9 x A A 1.00 = 9.00
total 9.00
1 Ana cancelled 9.00
2 Bo placed 6.00
3 Cy cancelled 14.00
Ana owes nothing
`},
		{"the first that waits goes first, and those behind it pass if it cannot", `
product A A 1.00
order Ana
add 1 A 5
order Bo
add 2 A 2
order Cy
add 3 A 2
place 3
place 1
place 2
receive A 1
receive A 2
receive A 5
ship 3
return 3 A 1
order Di
add 4 A 2
place 4
return 3 A 1
cancel 1
`, `order 1
order 2
order 3
order 3 waits for A
order 1 waits for A
order 2 waits for A
order 3 placed
order 1 placed
parcel 1 from MAIN: 2 A
refund 1.00
order 2 placed
order 4
order 4 waits for A
refund 1.00
order 4 placed
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s\n%s", got, c.want, firstDifference(got, c.want))
			}
		})
	}
}

func firstDifference(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			return fmt.Sprintf("line %d: got %q, want %q", i+1, g[i], w[i])
		}
	}
	return fmt.Sprintf("got %d lines, want %d", len(g), len(w))
}

// randomCommand is mostly of things that there are, so that most have an effect.
func randomCommand(r *rand.Rand) string {
	pick := func(words ...string) string { return words[r.Intn(len(words))] }
	sku := func() string { return pick("A", "B", "K", "K-2", "A", "B", "K", "NADA") }
	order := func() int { return 1 + r.Intn(9) }
	qty := func() string { return pick("1", "2", "3", "7", "12", "0.5", "1.125", "2.250") }
	warehouse := func() string { return pick("", "", " MAIN", " SOUTH", " WEST") }
	place := func() string { return pick("MAIN", "SOUTH", "WEST") }
	amount := func() string { return fmt.Sprintf("%d.%02d", r.Intn(20), 1+r.Intn(99)) }
	customer := func() string { return pick("Ana", `"Bo B"`, "Cy") }
	switch r.Intn(24) {
	case 0:
		return fmt.Sprintf("product %s N%d %s%s", pick("A", "B"), r.Intn(9), amount(), pick("", " 0%", " 10%", " 21%"))
	case 1:
		return fmt.Sprintf("product %s \"N %d\" %s%s kg", pick("K", "K-2"), r.Intn(9), amount(), pick("", " 7%", " 100%"))
	case 2:
		return fmt.Sprintf("bulk %s %s %s", sku(), qty(), amount())
	case 3:
		return fmt.Sprintf("code %s %s%s", pick("C", "D"), pick("10%", "33%", "100%", amount()), pick("", " A", " K B"))
	case 4:
		return "warehouse " + pick("SOUTH", "WEST")
	case 5, 6, 7:
		return fmt.Sprintf("receive %s %s%s", sku(), qty(), warehouse())
	case 8:
		return fmt.Sprintf("move %s %s %s %s", sku(), qty(), place(), place())
	case 9:
		return "order " + customer()
	case 10, 11, 12, 13:
		return fmt.Sprintf("add %d %s %s", order(), sku(), qty())
	case 14:
		return fmt.Sprintf("remove %d %s", order(), sku())
	case 15:
		return fmt.Sprintf("use %d %s", order(), pick("C", "D", "none"))
	case 16, 17:
		return fmt.Sprintf("place %d", order())
	case 18, 19:
		return fmt.Sprintf("ship %d%s", order(), warehouse())
	case 20:
		return fmt.Sprintf("cancel %d", order())
	case 21, 22:
		return fmt.Sprintf("return %d %s %s%s", order(), sku(), qty(), warehouse())
	}
	return pick("pay "+customer()+" "+amount(), "limit "+customer()+" "+amount(), "limit "+customer()+" none")
}

func TestRandom(t *testing.T) {
	seen := map[State]int{}
	for seed := range int64(300) {
		r, s, script := rand.New(rand.NewSource(seed)), newShop(), ""
		received := map[string]Qty{}
		start := []string{"product A A 1.05 10%", "product K K 0.99 21% kg", "warehouse SOUTH", "order Ana", "order Cy"}
		for i := range 150 {
			line := randomCommand(r)
			if i < len(start) {
				line = start[i]
			}
			script += line + "\n"
			before := fmt.Sprintf("%+v", s)
			after, answer := readAndDo(s, line)
			if now := fmt.Sprintf("%+v", s); now != before {
				t.Fatalf("seed %d: %q changed what it received:\n%s\n%s", seed, line, before, now)
			}
			if strings.HasPrefix(answer, "error: ") && fmt.Sprintf("%+v", after) != before {
				t.Fatalf("seed %d: %q fails and changes the shop", seed, line)
			}
			if answer == "error: bad command\n" {
				t.Fatalf("seed %d: %q is a bad command", seed, line)
			}
			if c, err := readLine(line); err == nil && !strings.HasPrefix(answer, "error: ") {
				if c, ok := c.(Receive); ok {
					received[c.SKU] += c.Qty
				}
			}
			if wrong := whatIsWrong(after, received); wrong != "" {
				t.Fatalf("seed %d: %s, after\n%s", seed, wrong, script)
			}
			s = after
			for _, o := range s.Orders {
				seen[o.State]++
			}
		}
	}
	for _, state := range []State{Draft, Waiting, Placed, Sending, Shipped, Cancelled} {
		if seen[state] == 0 {
			t.Errorf("no order is ever %s: the commands try too little", state)
		}
	}
}

// whatIsWrong is "" if all that has to hold in any shop does. received is all that arrived of each product.
func whatIsWrong(s Shop, received map[string]Qty) string {
	reserved, there := map[Spot]Qty{}, map[string]Qty{}
	var waiting []int
	owed := map[string]Money{}
	for _, o := range s.Orders {
		o = s.today(o)
		b := o.bill()
		var sum Money
		for i, l := range o.Lines {
			sent := o.deliverySent(l.SKU)
			there[l.SKU] -= sent - l.Returned
			var held Qty
			for _, r := range o.Reserved {
				if r.Spot.SKU == l.SKU {
					held += r.Qty
				}
			}
			line := b.Lines[i]
			sum += line.Net + line.Tax
			switch {
			case l.Returned > sent:
				return fmt.Sprintf("order %d has more %s returned than sent", o.Number, l.SKU)
			case l.Returned == l.Qty && l.Refunded != line.Net+line.Tax:
				return fmt.Sprintf("order %d has all %s back and not all its money", o.Number, l.SKU)
			case line.Discount < 0 || line.Net < 0:
				return fmt.Sprintf("order %d takes too much from %s", o.Number, l.SKU)
			case slices.Contains([]State{Placed, Sending, Shipped}, o.State) && sent+held != l.Qty:
				return fmt.Sprintf("order %d has %d of %s sent and %d reserved, of %d", o.Number, sent, l.SKU, held, l.Qty)
			}
			if o.State != Draft && o.State != Cancelled {
				owed[o.Customer] -= l.Refunded
			}
		}
		if b.Total != sum {
			return fmt.Sprintf("the total of order %d is not that of its lines", o.Number)
		}
		if o.State != Draft && o.State != Cancelled {
			owed[o.Customer] += b.Total
		}
		if (len(o.Reserved) > 0) != (o.State == Placed || o.State == Sending) {
			return fmt.Sprintf("order %d is %s with %d reservations", o.Number, o.State, len(o.Reserved))
		}
		for _, r := range o.Reserved {
			reserved[r.Spot] += r.Qty
		}
		if o.State == Waiting {
			waiting = append(waiting, o.Number)
			if _, _, short := s.Stock.reserve(s.Warehouses, o.Lines); short == "" {
				return fmt.Sprintf("order %d waits and there is enough", o.Number)
			}
		}
	}
	if got := slices.Sorted(slices.Values(s.Waiting)); !slices.Equal(got, waiting) {
		return fmt.Sprintf("%v wait, and the list is %v", waiting, got)
	}
	for customer, account := range s.Accounts {
		if got := s.owes(customer); got != owed[customer]-account.Paid {
			return fmt.Sprintf("%s owes %d, not %d", customer, owed[customer]-account.Paid, got)
		}
	}
	for at, level := range s.Stock {
		there[at.SKU] -= level.There
		if level.Reserved != reserved[at] || level.Reserved < 0 || level.There < level.Reserved {
			return fmt.Sprintf("%v has %+v, and the orders %d", at, level, reserved[at])
		}
	}
	for sku := range s.Products {
		// received - sent + returned - there
		if received[sku]+there[sku] != 0 {
			return fmt.Sprintf("%d of %s are lost", received[sku]+there[sku], sku)
		}
	}
	return ""
}
