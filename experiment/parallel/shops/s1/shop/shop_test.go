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

const (
	twoProducts = "product APPLE \"Red apple\" 1.50\nproduct PEN \"Blue pen\" 2.00\n"
	twoPlaces   = twoProducts + "warehouse SOUTH\nreceive APPLE 6\nreceive APPLE 4 SOUTH\nreceive PEN 1\n"
)

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"lines that are nothing", "\n   \n  # a \"comment\n", ""},
		{"no line end at the end", "order Bo", "order 1\n"},
		{"an order", twoProducts + `receive APPLE 10
order "Ana Paz"
add 1 APPLE 1
add 1 PEN 1
add 1 APPLE 1
receive PEN 1
place 1
order Bo
product APPLE Green 9.00
show 1
orders
orders placed
stock
`, `order 1
order 2
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
1 Ana Paz placed 5.00
2 Bo draft 0.00
1 Ana Paz placed 5.00
APPLE 10 (2 reserved)
PEN 1 (1 reserved)
`},
		{"errors of a draft", twoProducts + `add 1 NONE 1
order Bo
add 1 NONE 1.5
place 1
remove 1 NONE
add 1 PEN 1
use 1 SPRING
cancel 1
add 1 PEN 1.5
add 1 PEN 1
use 1 SPRING
use 1 none
remove 1 NONE
place 1
ship 1
cancel 1
`, `error: no order 1
order 1
error: no product NONE
error: order 1 is empty
error: order 1 has no NONE
error: no code SPRING
error: PEN is sold by the unit
error: order 1 is cancelled
error: no code SPRING
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
error: order 1 is cancelled
`},
		{"taxes and discounts", `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
bulk APPLE 10 1.25
bulk APPLE 20 1.00
code SPRING 10%
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
show 1
code SPRING 16.00 PEN APPLE
show 1
code SPRING 1.00 PEN NONE
`, `order 1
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
code SPRING -16.00
net 1.00
tax 10% 0.00
tax 21% 0.21
total 1.21
error: no product NONE
`},
		{"the tax is of each line", `product A a 0.05 10%
product B b 0.05 10%
order Bo
add 1 A 1
add 1 B 1
show 1
`, `order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
net 0.10
tax 10% 0.02
total 0.12
`},
		{"what is kept of a cancelled draft", twoProducts + `code C 0.50
order Bo
add 1 PEN 2
use 1 C
cancel 1
code C 50%
product PEN Other 3.00 5%
bulk PEN 1 1.00
show 1
`, `order 1
order 1 Bo: cancelled
  2 x PEN Blue pen 2.00 = 4.00
code C -0.50
net 3.50
total 3.50
`},
		{"warehouses", twoPlaces + `warehouse SOUTH
order Ana
add 1 APPLE 8
add 1 PEN 1
place 1
stock
move APPLE 1 MAIN SOUTH
move APPLE 2 SOUTH MAIN
move APPLE 1 EAST WEST
ship 1 EAST
ship 1 SOUTH
ship 1 SOUTH
orders sending
ship 1
show 1
`, `error: warehouse SOUTH exists
order 1
APPLE 10 (8 reserved)
  MAIN 6 (6 reserved)
  SOUTH 4 (2 reserved)
PEN 1 (1 reserved)
  MAIN 1 (1 reserved)
error: not enough APPLE in MAIN
error: no warehouse EAST
error: no warehouse EAST
parcel 1 from SOUTH: 2 APPLE
error: order 1 has nothing in SOUTH
1 Ana sending 14.00
parcel 2 from MAIN: 6 APPLE, 1 PEN
order 1 Ana: shipped
  8 x APPLE Red apple 1.50 = 12.00
  1 x PEN Blue pen 2.00 = 2.00
total 14.00
parcel 1 from SOUTH: 2 APPLE
parcel 2 from MAIN: 6 APPLE, 1 PEN
`},
		{"a line goes whole to the first that has it", twoProducts + `warehouse SOUTH
receive APPLE 2
receive APPLE 4 SOUTH
order Ana
add 1 APPLE 3
place 1
ship 1
`, "order 1\nparcel 1 from SOUTH: 3 APPLE\n"},
		{"cancel what is left to send", twoPlaces + `bulk APPLE 8 1.00
code C 3.00
order Ana
add 1 PEN 1
add 1 APPLE 8
use 1 C
place 1
ship 1 SOUTH
cancel 1
show 1
stock
balance Ana
cancel 1
`, `order 1
parcel 1 from SOUTH: 2 APPLE
order 1 Ana: shipped
  2 x APPLE Red apple 1.00 = 2.00
code C -2.00
net 0.00
total 0.00
parcel 1 from SOUTH: 2 APPLE
APPLE 8
  MAIN 6
  SOUTH 2
PEN 1
  MAIN 1
Ana owes nothing
error: order 1 is shipped
`},
		{"returns", `product A a 0.33 21%
product PEN Pen 1.00
receive A 3
order Ana
add 1 A 3
return 1 A 1 EAST
return 1 A 1
place 1
ship 1
return 1 PEN 0.5
return 1 A 0.5
return 1 A 4
return 1 A 1
return 1 A 1
return 1 A 1
return 1 A 1
show 1
stock
balance Ana
`, `order 1
error: no warehouse EAST
error: order 1 is draft
parcel 1 from MAIN: 3 A
error: order 1 has no PEN
error: A is sold by the unit
error: not enough A was sent
refund 0.40
refund 0.40
refund 0.40
error: not enough A was sent
order 1 Ana: shipped
  3 x A a 0.33 = 0.99
net 0.99
tax 21% 0.21
total 1.20
parcel 1 from MAIN: 3 A
returned 3 A 1.20
A 3
PEN 0
Ana owes nothing
`},
		{"no cancel with returns", twoPlaces + `order Ana
add 1 APPLE 8
place 1
ship 1 MAIN
return 1 APPLE 1 SOUTH
cancel 1
`, "order 1\nparcel 1 from MAIN: 6 APPLE\nrefund 1.50\nerror: order 1 has returns\n"},
		{"accounts", twoProducts + `receive PEN 100
balance Ana
order Bo
order "Ana Paz"
limit "Ana Paz" 20.00
add 2 PEN 10
place 2
order "Ana Paz"
add 3 PEN 5
place 3
pay "Ana Paz" 11.00
place 3
customers
pay "Ana Paz" 19.00
balance "Ana Paz"
pay "Ana Paz" 2.00
balance "Ana Paz"
limit Eva none
`, `error: no customer Ana
order 1
order 2
order 3
error: Ana Paz would owe 30.00, over 20.00
Ana Paz owes 19.00
Bo owes nothing
Ana Paz owes nothing
Ana Paz is owed 2.00
error: no customer Eva
`},
		{"by the kilo", `product APPLE "Red apple" 1.50 kg
product PEN "Blue pen" 2.00 0%
product APPLE Apple 1.50 10%
product PEN Pen 1.00 kg
warehouse SOUTH
receive APPLE 7.250
receive APPLE 2.75 SOUTH
receive PEN 2.0
receive PEN 1.50
receive PEN 1.50 EAST
bulk PEN 1.5 1.00
order "Ana Paz"
add 1 APPLE 1.25
add 1 PEN 2
place 1
ship 1
return 1 APPLE 0.5
order Bo
add 2 APPLE 2
place 2
show 1
stock
`, `error: APPLE is sold by the kilo
error: PEN is sold by the unit
error: PEN is sold by the unit
error: no warehouse EAST
error: PEN is sold by the unit
order 1
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 2
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 0
`},
		{"orders that wait", twoProducts + `receive APPLE 5
order Ana
add 1 APPLE 9
add 1 PEN 1
place 1
order Bo
add 2 APPLE 6
place 2
order Eva
add 3 APPLE 5
place 3
product APPLE Other 7.00
orders waiting
ship 1
place 1
balance Bo
receive APPLE 1
cancel 3
ship 2
receive PEN 1
return 2 APPLE 6
receive APPLE 3
stock
cancel 1
stock
`, `order 1
order 1 waits for APPLE
order 2
order 2 waits for APPLE
order 3
1 Ana waiting 15.50
2 Bo waiting 9.00
error: order 1 is waiting
error: order 1 is waiting
Bo owes 9.00
order 2 placed
parcel 1 from MAIN: 6 APPLE
refund 9.00
order 1 placed
APPLE 9 (9 reserved)
PEN 1 (1 reserved)
APPLE 9
PEN 1
`},
		{"cancel an order that waits", twoProducts + `order Ana
limit Ana 1.00
add 1 PEN 1
place 1
limit Ana none
place 1
cancel 1
receive PEN 1
orders
balance Ana
`, `order 1
error: Ana would owe 2.00, over 1.00
order 1 waits for PEN
1 Ana cancelled 2.00
Ana owes nothing
`},
		{"numbers that do not fit in 64 bits when multiplied", `product GOLD Gold 9999999.99 100% kg
receive GOLD 999999.999
order Ana
add 1 GOLD 999999.999
place 1
ship 1
return 1 GOLD 999999.998
return 1 GOLD 0.001
balance Ana
`, `order 1
parcel 1 from MAIN: 999999.999 kg GOLD
refund 19999999940000.00
refund 20000.00
Ana owes nothing
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestBadCommands(t *testing.T) {
	for _, line := range []string{
		"shelve", "Stock", "stock now", `"stock"`, "\tstock",
		"product", "product apple a 1.00", "product A a 0.00", "product A a 1", "product A a 01.00", "product A a 1.0",
		"product A a 12345678.00", "product A a 1.00 101%", "product A a 1.00 05%", "product A a 1.00 5", "product A a 1.00 kg 5%",
		"product A a 1.00 5% kg kg", `product A "a 1.00`, `product A "" 1.00`, `product A a"b 1.00`, `product A "a"b 1.00`,
		`product "A" a 1.00`, `product A a "1.00"`, "product 1A a 1.00", "product A two words 1.00",
		"receive A 0", "receive A 0.0", "receive A 01", "receive A 1.", "receive A .5", "receive A 1.2345", "receive A 1234567",
		"receive A -1", "receive A 1 main", "receive A 1 MAIN MAIN", "move A 1 MAIN", "bulk A 1", "bulk A 1 0.00",
		"code C", "code C 0%", "code C 0.00", "code C 101%", "code C 5% a", "use 1", "use 1 None", "use 1 C C",
		"order", "order a b", "add 0 A 1", "add 01 A 1", "add 1.0 A 1", "add 1234567 A 1", "add 1 A", "remove 1", "place", "place 1 2",
		"ship 1 MAIN MAIN", "cancel", "show", "show x", "orders paid", "orders placed draft",
		"return 1 A", "return 1 A 1 MAIN x", "pay a 0.00", "pay a", "balance", "customers a", "limit a", "limit a None", `limit a "none"`,
	} {
		if got := New().Do(line); got != "error: bad command\n" {
			t.Errorf("%s: says %q", line, got)
		}
	}
}

// everything is all that the shop shows.
func everything(s *Shop) string {
	out := s.Do("stock") + s.Do("orders") + s.Do("customers")
	for i := range s.orders {
		out += s.Do(fmt.Sprintf("show %d", i+1))
	}
	return out
}

func randomCommand() string {
	pick := func(of ...string) string { return of[rand.Intn(len(of))] }
	n := 1 + rand.Intn(8)
	sku := pick("A", "B", "K", "K", "Z")
	qty := pick("1", "2", "3", "7", "0.5", "1.125")
	w := pick("", " MAIN", " SOUTH", " EAST")
	price := fmt.Sprintf("%d.%02d", rand.Intn(4), 1+rand.Intn(99))
	tax := pick("", " 10%", " 21%")
	who := pick("Ana", "Bo")
	return pick(
		"product A a "+price+tax, "product B b "+price+tax, "product K k "+price+tax+" kg",
		"bulk "+sku+" "+qty+" "+price, "code C "+pick("15%", price)+pick("", " A", " K B"), "use "+fmt.Sprint(n)+pick(" C", " none"),
		"warehouse SOUTH", "warehouse EAST", "receive "+sku+" "+qty+w, "move "+sku+" "+qty+" MAIN SOUTH", "move "+sku+" "+qty+" SOUTH EAST",
		"order "+who, fmt.Sprintf("add %d %s %s", n, sku, qty), fmt.Sprintf("add %d %s %s", n, sku, qty), fmt.Sprintf("remove %d %s", n, sku),
		fmt.Sprintf("place %d", n), fmt.Sprintf("place %d", n), fmt.Sprintf("ship %d%s", n, w), fmt.Sprintf("cancel %d", n),
		fmt.Sprintf("return %d %s %s%s", n, sku, qty, w), fmt.Sprintf("return %d %s %s%s", n, sku, qty, w),
		"pay "+who+" "+price, "limit "+who+" "+pick("none", "5.00", "30.00"),
	)
}

func TestRandomCommandsKeepTheShopRight(t *testing.T) {
	for range 300 {
		s, script := New(), ""
		for range 120 {
			before, line := everything(s), randomCommand()
			script += line + "\n"
			answer := s.Do(line)
			if strings.HasPrefix(answer, "error") && everything(s) != before {
				t.Fatalf("an error changes something:\n%s", script)
			}
			if err := check(s); err != nil {
				t.Fatalf("%v:\n%s", err, script)
			}
		}
	}
}

// check is an error if something that is always so is not.
func check(s *Shop) error {
	reserved := map[[2]string]Quantity{}
	for _, o := range s.orders {
		b := s.bill(o)
		var total Money
		for i, l := range o.lines {
			total += b.lines[i].total
			held := Quantity(0)
			for w, q := range l.reserved {
				reserved[[2]string{l.sku, w}] += q
				held += q
			}
			live := o.state == placed || o.state == sending || o.state == shipped
			if live && held+l.sent != l.qty || !live && held+l.sent != 0 {
				return fmt.Errorf("order %d has %d of %s, %d held and %d sent", o.number, l.qty, l.sku, held, l.sent)
			}
			if l.returned > l.sent || l.refunded > b.lines[i].total || l.returned == l.qty && l.refunded != b.lines[i].total {
				return fmt.Errorf("order %d gives back %v of %v", o.number, l.refunded, b.lines[i].total)
			}
		}
		if total != b.total {
			return fmt.Errorf("the lines of order %d are %v, not %v", o.number, total, b.total)
		}
	}
	for sku, p := range s.products {
		for w, h := range p.shelves {
			if h.free() < 0 || h.reserved != reserved[[2]string{sku, w}] {
				return fmt.Errorf("%s in %s: %+v", sku, w, h)
			}
		}
	}
	for _, o := range s.waiting {
		if o.state != waiting || s.short(o) == nil {
			return fmt.Errorf("order %d should not wait", o.number)
		}
	}
	return nil
}
