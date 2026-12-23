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

// Two products, ten of APPLE and one of PEN, and the order 1 with two of APPLE and one of PEN.
const start = `product PEN "Blue pen" 2.00
product APPLE "Red apple" 1.50
receive APPLE 10
receive PEN 1
order "Ana Paz"
add 1 APPLE 2
add 1 PEN 1
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# x\n  # \"\n", ""},
		{"show and orders", start + "place 1\norder Bo\nshow 1\nshow 2\norders\norders draft\norders shipped\n", `order 1
order 2
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
order 2 Bo: draft
total 0.00
1 Ana Paz placed 5.00
2 Bo draft 0.00
2 Bo draft 0.00
`},
		{"stock through an order", start + "stock\nplace 1\nstock\nship 1\nstock\n",
			"order 1\nAPPLE 10\nPEN 1\nAPPLE 10 (2 reserved)\nPEN 1 (1 reserved)\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nAPPLE 8\nPEN 0\n"},
		{"cancel ends the reservations", start + "place 1\ncancel 1\nstock\n", "order 1\nAPPLE 10\nPEN 1\n"},
		{"a product again keeps its stock", start + "product PEN Pen 3.00\nstock\n", "order 1\nAPPLE 10\nPEN 1\n"},
		{"order of the SKUs", "product B b 1.00\nproduct A1 a 1.00\nproduct A-1 a 1.00\nproduct A a 1.00\nstock\n",
			"A 0\nA-1 0\nA1 0\nB 0\n"},
		{"add to a line, remove and add again", start + "add 1 APPLE 1\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n", `order 1
order 1 Ana Paz: draft
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
order 1 Ana Paz: draft
  1 x PEN Blue pen 2.00 = 2.00
  1 x APPLE Red apple 1.50 = 1.50
total 3.50
`},
		{"errors of receive", "receive APPLE 1\n", "error: no product APPLE\n"},
		{"errors of add", start + "add 7 NO 1\nplace 1\nadd 1 NO 1\nadd 1 PEN 1\n",
			"order 1\nerror: no order 7\nerror: no product NO\nerror: order 1 is placed\n"},
		{"errors of remove", start + "remove 7 PEN\nremove 1 NO\nplace 1\nremove 1 NO\n",
			"order 1\nerror: no order 7\nerror: order 1 has no NO\nerror: order 1 is placed\n"},
		{"errors of place", start + "place 7\norder Bo\nplace 2\nplace 1\nship 1\nplace 1\n",
			"order 1\nerror: no order 7\norder 2\nerror: order 2 is empty\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nerror: order 1 is shipped\n"},
		{"not enough reserves nothing", start + "add 1 PEN 1\nadd 1 APPLE 9\nplace 1\nstock\norders\n",
			"order 1\norder 1 waits for APPLE\nAPPLE 10\nPEN 1\n1 Ana Paz waiting 20.50\n"},
		{"what is reserved is not free", start + "place 1\norder Bo\nadd 2 PEN 1\nplace 2\n",
			"order 1\norder 2\norder 2 waits for PEN\n"},
		{"errors of ship", start + "ship 7\nship 1\nplace 1\nship 1\nship 1\n",
			"order 1\nerror: no order 7\nerror: order 1 is draft\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nerror: order 1 is shipped\n"},
		{"errors of cancel", start + "cancel 7\nplace 1\nship 1\ncancel 1\norder Bo\ncancel 2\ncancel 2\n",
			"order 1\nerror: no order 7\nparcel 1 from MAIN: 2 APPLE, 1 PEN\nerror: order 1 is shipped\norder 2\nerror: order 2 is cancelled\n"},
		{"errors of show", "show 1\n", "error: no order 1\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// The names and prices follow the product only while the order is a draft.
func TestNamesAndPricesOfAnOrder(t *testing.T) {
	const change = "product PEN Pen 3.00\n"
	for _, c := range []struct{ commands, want string }{
		{change, "Pen 3.00"},
		{"place 1\n" + change, "Blue pen 2.00"},
		{change + "place 1\n", "Pen 3.00"},
		{"cancel 1\n" + change, "Blue pen 2.00"},
		{"place 1\n" + change + "cancel 1\n", "Blue pen 2.00"},
		{"place 1\n" + change + "ship 1\n", "Blue pen 2.00"},
	} {
		if got := answers(t, start+c.commands+"show 1\n"); !strings.Contains(got, "1 x PEN "+c.want+" = ") {
			t.Errorf("after %q, want %q:\n%s", c.commands, c.want, got)
		}
	}
}

func TestReadsCommands(t *testing.T) {
	for _, c := range []struct {
		line string
		ok   bool
	}{
		{"stock", true},
		{"  stock  ", true},
		{"stock x", false},
		{"product A x 1.50 0%", true},
		{"product A x 1.50 9%", true},
		{"product A x 1.50 100%", true},
		{"product A x 1.50 101%", false},
		{"product A x 1.50 00%", false},
		{"product A x 1.50 05%", false},
		{"product A x 1.50 10", false},
		{"product A x 1.50 1.5%", false},
		{"product A x 1.50 %", false},
		{"product A x 1.50 -1%", false},
		{`product A x 1.50 "10%"`, false},
		{"product A x 1.50 10% 10%", false},
		{"product A x 10%", false},
		{"product A x 1.50 kg", true},
		{"product A x 1.50 10% kg", true},
		{"product A x 1.50 kg 10%", false},
		{"product A x 1.50 kg kg", false},
		{"product A x 1.50 KG", false},
		{`product A x 1.50 "kg"`, false},
		{`product A x 1.50 10% "kg"`, false},
		{"product A x kg", false},
		{"product A kg 1.50", true},
		{"receive A 2.5", true},
		{"receive A 0.125", true},
		{"receive A 1.50", true},
		{"receive A 999999.999", true},
		{"receive A 0.0", false},
		{"receive A 0.000", false},
		{"receive A 00.5", false},
		{"receive A 01.5", false},
		{"receive A .5", false},
		{"receive A 1.", false},
		{"receive A 1.2345", false},
		{"receive A 1.5.5", false},
		{"receive A 1,5", false},
		{"receive A 1000000.5", false},
		{`receive A "1.5"`, false},
		{"bulk A 0.5 1.25", true},
		{"move A 0.5 MAIN SOUTH", true},
		{"add 1 A 0.5", true},
		{"add 1.0 A 1", false},
		{"return 1 A 0.5 SOUTH", true},
		{"orders waiting", true},
		{"bulk A 10 1.25", true},
		{"bulk A 0 1.25", false},
		{"bulk A 10 0.00", false},
		{"bulk A 10 10%", false},
		{"bulk A 10", false},
		{"bulk A 10 1.25 1", false},
		{"code C 1%", true},
		{"code C-1 100% A B", true},
		{"code C 0.01 A", true},
		{"code C 0%", false},
		{"code C 101%", false},
		{"code C 0.00", false},
		{"code C 5", false},
		{`code C "5%"`, false},
		{"code C", false},
		{"code c 5%", false},
		{"code none 5%", false},
		{"code C 5% a", false},
		{"code C 5% A none", false},
		{"use 1 C", true},
		{"use 1 none", true},
		{"use 1 NONE", true},
		{`use 1 "none"`, false},
		{"use 1 none C", false},
		{"use 1 c", false},
		{"use 0 none", false},
		{"use 1", false},
		{"Stock", false},
		{`"stock"`, false},
		{"sell 1", false},
		{"product T-SHIRT2 x 0.05", true},
		{"product A   \"x  y\"   9999999.99", true},
		{"product A x 10000000.00", false},
		{"product A x 0.00", false},
		{"product A x 01.00", false},
		{"product A x 00.05", false},
		{"product A x .50", false},
		{"product A x 1", false},
		{"product A x 1.5", false},
		{"product A x 1.500", false},
		{"product A x -1.50", false},
		{`product A x "1.50"`, false},
		{"product A 1.50", false},
		{"product A x y 1.50", false},
		{"product a x 1.50", false},
		{"product 1A x 1.50", false},
		{"product -A x 1.50", false},
		{`product "A" x 1.50`, false},
		{`product A x"y 1.50`, false},
		{`product A "x"1.50`, false},
		{"receive A 999999", true},
		{"receive A 1000000", false},
		{"receive A 0", false},
		{"receive A 01", false},
		{"receive A +1", false},
		{"receive A", false},
		{"order Ana", true},
		{"order Ana Paz", false},
		{`order "Ana Paz"`, true},
		{`order " "`, true},
		{`order #1`, true},
		{`order ""`, false},
		{`order "Ana`, false},
		{`order Ana"`, false},
		{`order "Ana""Paz"`, false},
		{"order", false},
		{"add 1 A 1", true},
		{"add 0 A 1", false},
		{"add 1 A 1 1", false},
		{"remove 1 A", true},
		{"remove 1", false},
		{"place 1", true},
		{"place x", false},
		{"ship 1", true},
		{"ship 1 MAIN", true},
		{"ship 1 main", false},
		{"ship 1 MAIN MAIN", false},
		{"ship MAIN", false},
		{"warehouse SOUTH-2", true},
		{"warehouse", false},
		{"warehouse south", false},
		{`warehouse "SOUTH"`, false},
		{"warehouse SOUTH NORTH", false},
		{"receive A 1 SOUTH", true},
		{"receive A 1 south", false},
		{"receive A 1 SOUTH 1", false},
		{"receive A SOUTH", false},
		{"move A 1 MAIN SOUTH", true},
		{"move A 1 MAIN", false},
		{"move A 0 MAIN SOUTH", false},
		{"move A 1 MAIN SOUTH NORTH", false},
		{"orders sending", true},
		{"cancel 1", true},
		{"return 1 A 1", true},
		{"return 1 A 1 SOUTH", true},
		{"return 1 A 1 south", false},
		{"return 1 A 1 SOUTH 1", false},
		{"return 1 A 0", false},
		{"return 1 A", false},
		{"return A 1", false},
		{"pay Ana 0.01", true},
		{`pay "Ana Paz" 1.00`, true},
		{"pay Ana Paz 1.00", false},
		{"pay Ana 0.00", false},
		{"pay Ana -1.00", false},
		{"pay Ana none", false},
		{"pay 1.00", false},
		{"balance Ana", true},
		{`balance "Ana Paz"`, true},
		{"balance", false},
		{"balance Ana Paz", false},
		{"customers", true},
		{"customers Ana", false},
		{"limit Ana 0.00", true},
		{"limit Ana none", true},
		{"limit none none", true},
		{`limit Ana "none"`, false},
		{"limit Ana none 1.00", false},
		{"limit Ana 5", false},
		{"limit Ana", false},
		{"show 1", true},
		{"show", false},
		{"orders", true},
		{"orders cancelled", true},
		{"orders Placed", false},
		{"orders sold", false},
		{`orders "placed"`, false},
		{"orders placed draft", false},
	} {
		if _, ok := readCommand(c.line); ok != c.ok {
			t.Errorf("%q: %v, want %v", c.line, ok, c.ok)
		}
	}
}

func TestReadsALongLine(t *testing.T) {
	name := strings.Repeat("x", 1<<20)
	if got := answers(t, "order "+name+"\norders"); got != "order 1\n1 "+name+" draft 0.00\n" {
		t.Errorf("%d characters", len(got))
	}
}

// With random commands, what is reserved in each warehouse is what the orders have there, there is always
// that much, what there is is what came and did not leave in a parcel, and an error changes nothing.
func TestStockAndOrdersAgree(t *testing.T) {
	skus, warehouses := []string{"A", "B", "C"}, []string{"MAIN", "SOUTH", "NORTH"}
	for range 300 {
		s, input := New(), strings.Builder{}
		received, given, paid := map[string]Quantity{}, map[int]Money{}, map[string]Money{}
		for range 150 {
			sku, n, qty := skus[rand.Intn(3)], 1+rand.Intn(8), 1+rand.Intn(5)
			kg, much, back := "", Quantity(qty)*one, Quantity(1+rand.Intn(3))*one
			if sku == "C" {
				kg, much, back = " kg", Quantity(1+rand.Intn(5000)), Quantity(1+rand.Intn(3000))
			}
			w := warehouses[rand.Intn(3)]
			who := []string{"Ana", "Bo"}[rand.Intn(2)]
			commands := []string{
				fmt.Sprintf("product %s x %d.00%s", sku, qty, kg),
				fmt.Sprintf("receive %s %v", sku, much),
				"order " + who,
				fmt.Sprintf("add %d %s %v", n, sku, much),
				fmt.Sprintf("add %d %s %v", n, sku, much),
				fmt.Sprintf("remove %d %s", n, sku),
				fmt.Sprintf("place %d", n),
				fmt.Sprintf("ship %d", n),
				fmt.Sprintf("cancel %d", n),
				fmt.Sprintf("product %s x 0.%02d %d%%%s", sku, 1+rand.Intn(99), rand.Intn(101), kg),
				fmt.Sprintf("bulk %s %v 0.%02d", sku, much, 1+rand.Intn(99)),
				fmt.Sprintf("code C%d %d%%", qty, 1+rand.Intn(100)),
				fmt.Sprintf("code C%d %d.50 %s", qty, rand.Intn(9), sku),
				fmt.Sprintf("use %d C%d", n, qty),
				fmt.Sprintf("use %d none", n),
				"warehouse " + w,
				fmt.Sprintf("receive %s %v %s", sku, much, w),
				fmt.Sprintf("move %s %v %s %s", sku, much, w, warehouses[rand.Intn(3)]),
				fmt.Sprintf("ship %d %s", n, w),
				fmt.Sprintf("ship %d %s", n, w),
				fmt.Sprintf("place %d", n),
				fmt.Sprintf("return %d %s %v", n, sku, back),
				fmt.Sprintf("return %d %s %v %s", n, sku, back, w),
				fmt.Sprintf("pay %s %d.50", who, qty),
				fmt.Sprintf("limit %s %d.00", who, 10*qty),
				fmt.Sprintf("limit %s none", who),
			}
			command := commands[rand.Intn(len(commands))]
			input.WriteString(command + "\n")
			before, agreed := picture(s), agreedBills(s)
			answer, err := s.Do(command)
			if err != nil && picture(s) != before {
				t.Fatalf("%v, and it changed:\n%s", err, input.String())
			}
			if err == nil && strings.HasPrefix(command, "receive") {
				received[sku] += much
			}
			if err == nil && strings.HasPrefix(command, "return") {
				given[n] += readMoney(t, strings.TrimPrefix(answer, "refund "))
			}
			if err == nil && strings.HasPrefix(command, "pay") {
				paid[who] += Money(qty*100 + 50)
			}
			checkAccounts(t, s, given, paid, input.String())
			if agreedBills(s) != agreed && !strings.HasPrefix(command, "place") && !strings.HasPrefix(command, "cancel") {
				t.Fatalf("%s changed the bill of an order that is not a draft:\n%s", command, input.String())
			}
			checkBills(t, s, input.String())
			checkWaiting(t, s, input.String())
			reserved, left := map[[2]string]Quantity{}, map[string]Quantity{}
			for _, o := range s.orders {
				leftOf := map[string]Quantity{}
				for _, p := range o.parcels {
					for _, i := range p.items {
						left[i.sku] += i.qty
						leftOf[i.sku] += i.qty
					}
				}
				for _, l := range o.lines {
					left[l.product.sku] -= l.returned
				}
				toSend := Quantity(0)
				for i, l := range o.lines {
					toLeave := Quantity(0)
					for w, qty := range l.reserved {
						reserved[[2]string{l.product.sku, w}] += qty
						toLeave += qty
					}
					toSend += toLeave
					if l.returned > leftOf[l.product.sku] {
						t.Fatalf("order %d has more %s back than left:\n%s", o.number, l.product.sku, input.String())
					}
					if o.state != Draft && o.state != Waiting && o.state != Cancelled && l.qty != toLeave+leftOf[l.product.sku] {
						t.Fatalf("order %d has %v of %s, %v to leave:\n%s", o.number, l.qty, l.product.sku, toLeave, input.String())
					}
					if b := o.bill().lines[i]; b.sku != l.product.sku || b.qty != l.qty {
						t.Fatalf("order %d has %v of %s, and its bill %v of %s:\n%s", o.number, l.qty, l.product.sku, b.qty, b.sku, input.String())
					}
				}
				if (toSend > 0) != (o.state == Placed || o.state == Sending) || (len(o.parcels) > 0) != (o.state == Sending || o.state == Shipped) {
					t.Fatalf("order %d is %s, %v to leave:\n%s", o.number, o.state, toSend, input.String())
				}
			}
			for sku, p := range s.products {
				if all := p.inAll(); all.there != received[sku]-left[sku] {
					t.Fatalf("%s has %v:\n%s", sku, all, input.String())
				}
				for w, shelf := range p.shelves {
					if shelf.free() < 0 || shelf.there < 0 || shelf.reserved != reserved[[2]string{sku, w}] {
						t.Fatalf("%s has %v in %s:\n%s", sku, shelf, w, input.String())
					}
				}
			}
		}
	}
}

// picture is all that can be seen of the shop.
func picture(s *Shop) string {
	out := s.stock()
	for _, o := range s.orders {
		out += o.show()
	}
	return out + s.listCustomers()
}

// agreedBills are those of the orders that are not drafts.
func agreedBills(s *Shop) string {
	out := ""
	for _, o := range s.orders {
		if o.state != Draft {
			out += fmt.Sprintln(o.number, o.bill())
		}
	}
	return out
}

// checkBills counts each bill in another way.
func checkBills(t *testing.T, s *Shop, input string) {
	t.Helper()
	for _, o := range s.orders {
		b := o.bill()
		costs, taxes := Money(0), Money(0)
		for _, l := range b.lines {
			if l.taken < 0 || l.taken > l.cost() {
				t.Fatalf("%v taken of %v:\n%s", l.taken, l.cost(), input)
			}
			if cost := Money((int(l.qty)*int(l.price)*2 + 1000) / 2000); l.cost() != cost {
				t.Fatalf("%v of %v cost %v, want %v:\n%s", l.qty, l.price, l.cost(), cost, input)
			}
			costs += l.cost()
			taxes += ((l.cost()-l.taken)*Money(l.tax)*2 + 100) / 200
		}
		total := costs - b.taken() + taxes
		if b.net() != costs-b.taken() || b.total() != total {
			t.Fatalf("net %v, total %v, want %v and %v:\n%s", b.net(), b.total(), costs-b.taken(), total, input)
		}
	}
}

// checkWaiting is that those that wait are those in that state, and that there is not enough for any.
func checkWaiting(t *testing.T, s *Shop, input string) {
	t.Helper()
	inState := 0
	for _, o := range s.orders {
		if o.state == Waiting {
			inState++
		}
	}
	if inState != len(s.waiting) {
		t.Fatalf("%d are waiting, and %d in the queue:\n%s", inState, len(s.waiting), input)
	}
	for _, o := range s.waiting {
		if _, short := o.lacks(); !short || o.state != Waiting {
			t.Fatalf("order %d is %s in the queue, and lacks something: %v:\n%s", o.number, o.state, short, input)
		}
	}
}

func readMoney(t *testing.T, text string) Money {
	t.Helper()
	var units, cents int
	if _, err := fmt.Sscanf(text, "%d.%02d\n", &units, &cents); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return Money(units*100 + cents)
}

// checkAccounts goes by what each `return` wrote, by order, and what each customer paid.
func checkAccounts(t *testing.T, s *Shop, given map[int]Money, paid map[string]Money, input string) {
	t.Helper()
	owes := map[string]Money{}
	for _, o := range s.orders {
		if o.refunded() != given[o.number] {
			t.Fatalf("order %d shows %v given back, and it was %v:\n%s", o.number, o.refunded(), given[o.number], input)
		}
		for i, l := range o.lines {
			if l.returned == l.qty && o.refundedFor(i) != o.agreed.lines[i].total() {
				t.Fatalf("order %d did not give back all of %s:\n%s", o.number, l.product.sku, input)
			}
		}
		if o.state != Draft && o.state != Cancelled {
			owes[o.customer.name] += o.bill().total() - given[o.number]
		}
	}
	for name, c := range s.customers {
		if c.owes() != owes[name]-paid[name] {
			t.Fatalf("%s owes %v, want %v:\n%s", name, c.owes(), owes[name]-paid[name], input)
		}
	}
}
