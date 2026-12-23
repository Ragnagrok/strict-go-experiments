package shop

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestWholeScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"products and orders", `
# a comment
  # another
product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
order "Ana Paz"
add 1 APPLE 1
add 1 PEN 1
add 1 APPLE 2
remove 1 PEN
place 1
stock
order Bo
orders
orders placed
orders lost
product APPLE Pear 9.00
show 1
cancel 1
stock
add 1 APPLE 1
place 1
place 2
place 3
remove 2 APPLE
receive PEAR 1
`, `order 1
APPLE 10 (3 reserved)
PEN 0
order 2
1 Ana Paz placed 4.50
2 Bo draft 0.00
1 Ana Paz placed 4.50
error: bad command
order 1 Ana Paz: placed
  3 x APPLE Red apple 1.50 = 4.50
total 4.50
APPLE 10
PEN 0
error: order 1 is cancelled
error: order 1 is cancelled
error: order 2 is empty
error: no order 3
error: order 2 has no APPLE
error: no product PEAR
`},
		{"taxes and discounts", `
product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 10 1.25
bulk APPLE 20 1.00
code SPRING 10%
receive APPLE 50
receive PEN 50
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
place 1
code SPRING 16.00 PEN APPLE
product APPLE Apple 3.00
show 1
order Bo
add 2 APPLE 2
add 2 PEN 7
use 2 SPRING
show 2
use 2 none
show 2
use 2 SUMMER
use 1 SUMMER
use 1 none
use 3 SUMMER
code X 5% APPLE NO PEAR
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
  2 x APPLE Apple 3.00 = 6.00
  7 x PEN Blue pen 2.00 = 14.00
code SPRING -16.00
net 4.00
tax 21% 0.84
total 4.84
order 2 Bo: draft
  2 x APPLE Apple 3.00 = 6.00
  7 x PEN Blue pen 2.00 = 14.00
net 20.00
tax 21% 2.94
total 22.94
error: no code SUMMER
error: no code SUMMER
error: order 1 is placed
error: no order 3
error: no product NO
`},
		{"the tax is of each line, and nothing is written too", `
product A a 0.05 10%
product B b 0.05 10%
product C c 0.01 5%
code FREE 100% C
order Ana
use 1 FREE
show 1
add 1 A 1
add 1 B 1
add 1 C 1
show 1
`, `order 1
order 1 Ana: draft
code FREE -0.00
net 0.00
total 0.00
order 1 Ana: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.01 = 0.01
code FREE -0.01
net 0.10
tax 5% 0.00
tax 10% 0.02
total 0.12
`},
		{"warehouses", `
product APPLE Apple 1.00
product PEN Pen 2.00
warehouse SOUTH
warehouse SOUTH
warehouse EAST
receive APPLE 6
receive APPLE 4 SOUTH
receive PEN 1
move APPLE 1 NORTH WEST
move APPLE 1 MAIN WEST
order Ana
add 1 APPLE 8
add 1 PEN 1
place 1
stock
move APPLE 1 MAIN EAST
move APPLE 3 SOUTH EAST
ship 1 NORTH
ship 1 EAST
ship 1 MAIN
orders sending
ship 1
show 1
ship 1
order Bo
ship 2
add 2 APPLE 2
place 2
stock
`, `error: warehouse SOUTH exists
error: no warehouse NORTH
error: no warehouse WEST
order 1
APPLE 10 (8 reserved)
  MAIN 6 (6 reserved)
  SOUTH 4 (2 reserved)
PEN 1 (1 reserved)
  MAIN 1 (1 reserved)
error: not enough APPLE in MAIN
error: not enough APPLE in SOUTH
error: no warehouse NORTH
error: order 1 has nothing in EAST
parcel 1 from MAIN: 6 APPLE, 1 PEN
1 Ana sending 10.00
parcel 2 from SOUTH: 2 APPLE
order 1 Ana: shipped
  8 x APPLE Apple 1.00 = 8.00
  1 x PEN Pen 2.00 = 2.00
total 10.00
parcel 1 from MAIN: 6 APPLE, 1 PEN
parcel 2 from SOUTH: 2 APPLE
error: order 1 is shipped
order 2
error: order 2 is draft
APPLE 2 (2 reserved)
  SOUTH 2 (2 reserved)
PEN 0
`},
		{"cancelling what is sending keeps the price and the code", `
product A a 2.00 10%
product B b 1.00
bulk A 10 1.00
code FIVE 5.00
warehouse W
receive A 4
receive A 6 W
receive B 1 W
order Ana
add 1 B 1
add 1 A 10
use 1 FIVE
place 1
ship 1 MAIN
code FIVE 1.00
cancel 1
show 1
balance Ana
stock
cancel 1
`, `order 1
parcel 1 from MAIN: 4 A
order 1 Ana: shipped
  4 x A a 1.00 = 4.00
code FIVE -4.00
net 0.00
tax 10% 0.00
total 0.00
parcel 1 from MAIN: 4 A
Ana owes nothing
A 6
  W 6
B 1
  W 1
error: order 1 is shipped
`},
		{"returns and accounts", `
product APPLE Apple 3.33 21%
receive APPLE 9
warehouse W
order "Ana Paz"
add 1 APPLE 3
return 1 APPLE 1
place 1
ship 1
return 1 APPLE 1 X
return 1 PEN 1
return 1 APPLE 4
return 1 APPLE 1
return 1 APPLE 1 W
return 1 APPLE 1
return 1 APPLE 1
show 1
balance "Ana Paz"
pay "Ana Paz" 2.00
balance "Ana Paz"
pay Bo 1.00
balance Bo
limit Bo none
pay "Ana Paz" 0.00
order Bo
limit Bo 5.00
add 2 APPLE 2
place 2
limit Bo 8.06
place 2
customers
stock
`, `order 1
error: order 1 is draft
parcel 1 from MAIN: 3 APPLE
error: no warehouse X
error: order 1 has no PEN
error: not enough APPLE was sent
refund 4.03
refund 4.03
refund 4.03
error: not enough APPLE was sent
order 1 Ana Paz: shipped
  3 x APPLE Apple 3.33 = 9.99
net 9.99
tax 21% 2.10
total 12.09
parcel 1 from MAIN: 3 APPLE
returned 3 APPLE 12.09
Ana Paz owes nothing
Ana Paz is owed 2.00
error: no customer Bo
error: no customer Bo
error: no customer Bo
error: bad command
order 2
error: Bo would owe 8.06, over 5.00
Ana Paz is owed 2.00
Bo owes 8.06
APPLE 9 (2 reserved)
  MAIN 8 (2 reserved)
  W 1
`},
		{"what is sending with returns is not cancelled", `
product A a 1.00
warehouse W
receive A 1
receive A 1 W
order Ana
add 1 A 2
place 1
ship 1 W
return 1 A 1
cancel 1
return 1 A 1
`, `order 1
parcel 1 from W: 1 A
refund 1.00
error: order 1 has returns
error: not enough A was sent
`},
		{"by the kilo", `
product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00
product APPLE Apple 1.50
product PEN Pen 2.00 5% kg
warehouse SOUTH
receive APPLE 7.25
receive APPLE 2.750 SOUTH
receive PEN 1.5 NORTH
receive PEN 1.5
receive PEN 2.0
order "Ana Paz"
add 1 APPLE 1.25
add 1 PEN 1.5
add 1 PEN 2
place 1
add 1 PEN 0.5
bulk PEN 0.5 1.00
move PEN 0.5 MAIN SOUTH
ship 1
return 1 PEN 0.5
return 1 APPLE 0.5
show 1
stock
`, `error: APPLE is sold by the kilo
error: PEN is sold by the unit
error: no warehouse NORTH
error: PEN is sold by the unit
order 1
error: PEN is sold by the unit
error: PEN is sold by the unit
error: PEN is sold by the unit
error: PEN is sold by the unit
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
error: PEN is sold by the unit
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
		{"orders that wait", `
product A a 1.00
product B b 1.00
receive A 5
order Ana
add 1 A 6
add 1 B 1
limit Ana 6.00
place 1
limit Ana none
place 1
order Bo
add 2 A 7
place 2
order Cy
add 3 A 5
place 3
product A new 9.00
orders waiting
ship 1
place 1
balance Bo
receive B 1
cancel 3
receive A 1
receive A 5
cancel 1
show 2
orders
order Di
add 4 A 5
place 4
cancel 4
add 4 A 1
receive A 9
stock
ship 2
order Ed
add 5 A 10
place 5
return 2 A 1
stock
`, `order 1
error: Ana would owe 7.00, over 6.00
order 1 waits for A
order 2
order 2 waits for A
order 3
1 Ana waiting 7.00
2 Bo waiting 7.00
error: order 1 is waiting
error: order 1 is waiting
Bo owes 7.00
order 1 placed
order 2 placed
order 2 Bo: placed
  7 x A a 1.00 = 7.00
total 7.00
1 Ana cancelled 7.00
2 Bo placed 7.00
3 Cy cancelled 5.00
order 4
order 4 waits for A
error: order 4 is cancelled
A 20 (7 reserved)
B 1
parcel 1 from MAIN: 7 A
order 5
refund 1.00
A 14 (10 reserved)
B 1
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestWholeBigNumbers(t *testing.T) {
	got := answers(t, `product A a 9999999.99 100%
receive A 999999
order Ana
add 1 A 999999
place 1
ship 1
return 1 A 999998
return 1 A 1
balance Ana
`)
	want := "order 1\nparcel 1 from MAIN: 999999 A\nrefund 19999959980000.04\nrefund 19999999.98\nAna owes nothing\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// randomCommand is one of any kind, on few names, so that they meet often.
func randomCommand(r *rand.Rand) string {
	pick := func(from ...string) string { return from[r.Intn(len(from))] }
	sku := func() string { return pick("A", "A", "A", "B", "K", "K", "K", "NO") }
	qty := func() string { return pick("1", "1", "2", "3", "5", "8", "1.5", "0.125", "2.0") }
	w := func() string { return pick("MAIN", "MAIN", "W", "V", "X") }
	price := func() string { return fmt.Sprintf("%d.%02d", r.Intn(4), 1+r.Intn(99)) }
	who := func() string { return pick("Ana", `"Ana"`, `"Bo Li"`, "Cy") }
	order := func() string { return fmt.Sprint(1 + r.Intn(6)) }
	switch r.Intn(30) {
	case 0:
		return fmt.Sprintf("product %s n%d %s %d%%%s", sku(), r.Intn(9), price(), r.Intn(30), pick("", " kg"))
	case 1:
		return "bulk " + sku() + " " + qty() + " " + price()
	case 2:
		return "code " + pick("C", "D") + " " + pick("10%", "33%", "100%", "0.50", "7.77") + pick("", " A", " K B", " NO")
	case 3:
		return "warehouse " + pick("W", "V")
	case 4, 5, 6:
		return "receive " + sku() + " " + qty() + pick("", " "+w())
	case 7:
		return "move " + sku() + " " + qty() + " " + w() + " " + w()
	case 8:
		return "pay " + who() + " " + price()
	case 9:
		return "limit " + who() + " " + pick("none", "none", "none", "20.00", "0.00")
	case 10:
		return "order " + who()
	case 11, 12, 13, 14:
		return "add " + order() + " " + sku() + " " + qty()
	case 15:
		return "remove " + order() + " " + sku()
	case 16:
		return "use " + order() + " " + pick("C", "D", "E", "none")
	case 17, 18, 19:
		return "place " + order()
	case 20, 21:
		return "ship " + order() + pick("", " "+w())
	case 22:
		return pick("cancel ", "show ") + order()
	default:
		return "return " + order() + " " + sku() + " " + qty() + pick("", " "+w())
	}
}

// wholeState is all that a shop can say of itself.
func wholeState(t *testing.T, s *Shop) string {
	t.Helper()
	commands := []string{"stock", "orders", "customers"}
	for _, o := range s.orders {
		commands = append(commands, fmt.Sprintf("show %d", o.number))
	}
	var b strings.Builder
	for _, c := range commands {
		answer, err := s.Do(c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		b.WriteString(answer)
	}
	return b.String()
}

// checkWhole looks at what has to be true of a shop after any command; there is what was received of each product.
func checkWhole(s *Shop, received map[string]Qty) error {
	there, reserved := map[string]Qty{}, map[string]Qty{}
	for sku, q := range received {
		there[sku] = q
	}
	waits, owed := 0, map[string]Money{}
	for _, o := range s.orders {
		b := s.bill(o)
		var net, tax Money
		for i, l := range o.lines {
			var held, parcels Qty
			for w, q := range l.reserved {
				if q <= 0 {
					return fmt.Errorf("order %d reserves %d in %s", o.number, q, w)
				}
				held += q
			}
			for _, p := range o.parcels {
				for _, it := range p.items {
					if it.sku == l.sku {
						parcels += it.qty
					}
				}
			}
			whole := l.sent + held
			active := o.state == placed || o.state == sending || o.state == shipped
			if active && whole != l.qty || !active && whole != 0 || parcels != l.sent || l.returned > l.sent {
				return fmt.Errorf("order %d, %s: %+v", o.number, l.sku, *l)
			}
			if o.state == shipped && held != 0 || o.state == placed && l.sent != 0 {
				return fmt.Errorf("order %d is %s: %+v", o.number, o.state, *l)
			}
			if l.returned == l.qty && l.refunded != b.lines[i].net+b.lines[i].tax {
				return fmt.Errorf("order %d gave back %v of %+v", o.number, l.refunded, b.lines[i])
			}
			there[l.sku] += l.returned - l.sent
			reserved[l.sku] += held
			net += b.lines[i].net
			tax += b.lines[i].tax
			owed[o.customer] -= l.refunded
		}
		if b.net != net || b.total != net+tax {
			return fmt.Errorf("order %d adds up to %v and %v: %+v", o.number, net, tax, b)
		}
		if o.state == waiting {
			waits++
			if _, short := s.placeShort(o); !short {
				return fmt.Errorf("order %d waits for nothing", o.number)
			}
		}
		if o.state != draft && o.state != cancelled {
			owed[o.customer] += b.total
		}
	}
	if waits != len(s.waiting) {
		return fmt.Errorf("%d wait, and %d are in the list", waits, len(s.waiting))
	}
	for name, c := range s.customers {
		if got := s.owes(name); got != owed[name]-c.paid {
			return fmt.Errorf("%s owes %d, not %d", name, got, owed[name]-c.paid)
		}
	}
	for sku := range s.products {
		if got := s.stockOf(sku); got != (stock{has: there[sku], reserved: reserved[sku]}) {
			return fmt.Errorf("%s has %+v, not %d and %d", sku, got, there[sku], reserved[sku])
		}
		for _, w := range s.warehouses {
			if st := w.stock[sku]; st.reserved < 0 || st.free() < 0 {
				return fmt.Errorf("%s in %s: %+v", sku, w.name, st)
			}
		}
	}
	return nil
}

// With random commands, the shop always adds up, and one that fails changes nothing.
func TestWholeRandom(t *testing.T) {
	reached := map[string]int{}
	for seed := range int64(400) {
		r := rand.New(rand.NewSource(seed))
		s, received := New(), map[string]Qty{}
		script := []string{"product A a 1.25 10%", "product B b 0.99", "product K k 2.35 21% kg", "warehouse W", "order Ana", "order Bo", "order Cy"}
		for _, sku := range []string{"A", "B", "K"} {
			script = append(script, "receive "+sku+" 4", "receive "+sku+" 4 W")
			received[sku] = 8 * one
		}
		for _, line := range script {
			if _, err := s.Do(line); err != nil {
				t.Fatal(err)
			}
		}
		before := wholeState(t, s)
		for range 250 {
			line := randomCommand(r)
			script = append(script, line)
			_, err := s.Do(line)
			after := wholeState(t, s)
			if err != nil && after != before {
				t.Fatalf("seed %d: %q changed the shop:\n%s", seed, line, strings.Join(script, "\n"))
			}
			before = after
			if c, ok := readCommand(line); ok && err == nil {
				reached[fmt.Sprintf("%T", c)]++
				if c, ok := c.(Receive); ok {
					received[c.SKU] += c.Qty
				}
			}
			if err := checkWhole(s, received); err != nil {
				t.Fatalf("seed %d: %v, after:\n%s", seed, err, strings.Join(script, "\n"))
			}
		}
		for _, o := range s.orders {
			reached[string(o.state)]++
		}
	}
	for _, what := range []string{"shop.Return", "shop.Cancel", "shop.Ship", "shop.Move", "waiting", "sending", "shipped", "cancelled"} {
		if reached[what] < 20 {
			t.Errorf("%s only %d times: %v", what, reached[what], reached)
		}
	}
}
