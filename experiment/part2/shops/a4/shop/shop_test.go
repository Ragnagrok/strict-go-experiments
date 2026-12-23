package shop

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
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

// withoutParcels is for the tests that are not about them.
func withoutParcels(answer string) string {
	var b strings.Builder
	for l := range strings.Lines(answer) {
		if !strings.HasPrefix(l, "parcel ") {
			b.WriteString(l)
		}
	}
	return b.String()
}

// The start of many scripts: 10 apples, 5 pens and the draft 1, of Ana Paz.
const start = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 5
order "Ana Paz"
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# stock x\n  #\"\nstock", ""},
		{"the example", start + "add 1 APPLE 2\nadd 1 PEN 1\nplace 1\nshow 1\norder Bo\norders\norders placed\norders shipped\nstock\n",
			`order 1
order 1 Ana Paz: placed
  2 x APPLE Red apple 1.50 = 3.00
  1 x PEN Blue pen 2.00 = 2.00
total 5.00
order 2
1 Ana Paz placed 5.00
2 Bo draft 0.00
1 Ana Paz placed 5.00
APPLE 10 (2 reserved)
PEN 5 (1 reserved)
`},
		{"stock goes by the code of each character", "product B b 1.00\nproduct A1 a 1.00\nproduct A-B a 1.00\nproduct AA a 1.00\nproduct A a 1.00\nstock\n",
			"A 0\nA-B 0\nA1 0\nAA 0\nB 0\n"},
		{"a product again keeps its stock", start + "product APPLE Apple 3.00\nstock\n", "order 1\nAPPLE 10\nPEN 5\n"},
		{"add again, and remove and add", start + "add 1 APPLE 2\nadd 1 PEN 1\nadd 1 APPLE 3\nshow 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			`order 1
order 1 Ana Paz: draft
  5 x APPLE Red apple 1.50 = 7.50
  1 x PEN Blue pen 2.00 = 2.00
total 9.50
order 1 Ana Paz: draft
  1 x PEN Blue pen 2.00 = 2.00
  1 x APPLE Red apple 1.50 = 1.50
total 3.50
`},
		{"ship", start + "add 1 APPLE 10\nplace 1\nship 1\nstock\norders\n", "order 1\nparcel 1 from MAIN: 10 APPLE\nAPPLE 0\nPEN 5\n1 Ana Paz shipped 15.00\n"},
		{"cancel a placed one", start + "add 1 APPLE 10\nplace 1\ncancel 1\nstock\norders cancelled\n",
			"order 1\nAPPLE 10\nPEN 5\n1 Ana Paz cancelled 15.00\n"},
		{"errors of products", "receive APPLE 1\nadd 1 APPLE 1\n", "error: no product APPLE\nerror: no order 1\n"},
		{"errors of a draft", start + "add 2 NO 1\nadd 1 NO 1\nremove 2 PEN\nremove 1 PEN\nplace 2\nplace 1\nship 2\nship 1\ncancel 2\nshow 2\n",
			`order 1
error: no order 2
error: no product NO
error: no order 2
error: order 1 has no PEN
error: no order 2
error: order 1 is empty
error: no order 2
error: order 1 is draft
error: no order 2
error: no order 2
`},
		{"errors of a placed one", start + "add 1 PEN 1\nplace 1\nadd 1 NO 1\nadd 1 PEN 1\nremove 1 NO\nplace 1\n",
			"order 1\nerror: no product NO\nerror: order 1 is placed\nerror: order 1 is placed\nerror: order 1 is placed\n"},
		{"errors of a shipped one", start + "add 1 PEN 1\nplace 1\nship 1\nship 1\ncancel 1\nplace 1\n",
			"order 1\nparcel 1 from MAIN: 1 PEN\nerror: order 1 is shipped\nerror: order 1 is shipped\nerror: order 1 is shipped\n"},
		{"errors of a cancelled one", start + "cancel 1\ncancel 1\nship 1\n",
			"order 1\nerror: order 1 is cancelled\nerror: order 1 is cancelled\n"},
		{"not enough free, for the first line, and nothing reserved",
			start + "add 1 APPLE 8\nplace 1\norder Bo\nadd 2 PEN 5\nadd 2 APPLE 3\nplace 2\norder Bo\nadd 3 PEN 6\nadd 3 APPLE 3\nplace 3\nstock\n",
			"order 1\norder 2\norder 2 waits for APPLE\norder 3\norder 3 waits for PEN\nAPPLE 10 (8 reserved)\nPEN 5\n"},
		{"large amounts", "product A a 9999999.99\norder Bo\nadd 1 A 999999\nadd 1 A 999999\norders\n",
			"order 1\n1 Bo draft 19999979980000.02\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// An order has the names and the prices of today while it is a draft, and then those of when it was placed or cancelled.
func TestNamesAndPrices(t *testing.T) {
	const older, newer = "  1 x PEN Blue pen 2.00 = 2.00\ntotal 2.00\n", "  1 x PEN Red pen 3.00 = 3.00\ntotal 3.00\n"
	for _, c := range []struct{ name, before, after, want string }{
		{"draft", "", "", ": draft\n" + newer},
		{"placed before", "place 1\n", "", ": placed\n" + older},
		{"placed after", "", "place 1\n", ": placed\n" + newer},
		{"shipped after", "place 1\n", "ship 1\n", ": shipped\n" + older},
		{"a draft cancelled before", "cancel 1\n", "", ": cancelled\n" + older},
		{"a placed one cancelled after", "place 1\n", "cancel 1\n", ": cancelled\n" + older},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := withoutParcels(answers(t, start+"add 1 PEN 1\n"+c.before+"product PEN \"Red pen\" 3.00\n"+c.after+"show 1\n"))
			if want := "order 1\norder 1 Ana Paz" + c.want; got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// The start of the scripts of taxes and discounts: the draft 1 has 12 apples, at the price of 10 or more, and a pen.
const taxed = `product APPLE "Red apple" 1.50 10%
product PEN "Blue pen" 2.00 21%
receive APPLE 100
receive PEN 100
bulk APPLE 10 1.25
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
`

func TestTaxesAndDiscounts(t *testing.T) {
	const lines = "  12 x APPLE Red apple 1.25 = 15.00\n  1 x PEN Blue pen 2.00 = 2.00\n"
	for _, c := range []struct{ name, input, want string }{
		{"the example", taxed + "code SPRING 10%\nuse 1 SPRING\nplace 1\nshow 1\norders\n",
			"order 1\norder 1 Ana Paz: placed\n" + lines + "code SPRING -1.70\nnet 15.30\ntax 10% 1.35\ntax 21% 0.38\ntotal 17.03\n1 Ana Paz placed 17.03\n"},
		{"taxes and no code", taxed + "show 1\n",
			"order 1\norder 1 Ana Paz: draft\n" + lines + "net 17.00\ntax 10% 1.50\ntax 21% 0.42\ntotal 18.92\n"},
		{"a code and no taxes, for one product", start + "add 1 APPLE 1\nadd 1 PEN 1\ncode C 50% PEN\nuse 1 C\nshow 1\n",
			"order 1\norder 1 Ana Paz: draft\n  1 x APPLE Red apple 1.50 = 1.50\n  1 x PEN Blue pen 2.00 = 2.00\ncode C -1.00\nnet 2.50\ntotal 2.50\n"},
		{"an amount goes from line to line, and the tax is of what is left", taxed + "code C 16.00\nuse 1 C\nshow 1\n",
			"order 1\norder 1 Ana Paz: draft\n" + lines + "code C -16.00\nnet 1.00\ntax 10% 0.00\ntax 21% 0.21\ntotal 1.21\n"},
		{"an amount in the order of the lines, not of the code", taxed + "code C 1.00 PEN APPLE\nuse 1 C\nshow 1\n",
			"order 1\norder 1 Ana Paz: draft\n" + lines + "code C -1.00\nnet 16.00\ntax 10% 1.40\ntax 21% 0.42\ntotal 17.82\n"},
		{"an amount takes no more than the lines it is for", taxed + "code C 9.00 PEN\nuse 1 C\nshow 1\n",
			"order 1\norder 1 Ana Paz: draft\n" + lines + "code C -2.00\nnet 15.00\ntax 10% 1.50\ntax 21% 0.00\ntotal 16.50\n"},
		{"a code that takes nothing", taxed + "product CAP Cap 1.00\ncode C 5% CAP\nuse 1 C\nshow 1\norder Bo\nuse 2 C\nshow 2\n",
			"order 1\norder 1 Ana Paz: draft\n" + lines + "code C -0.00\nnet 17.00\ntax 10% 1.50\ntax 21% 0.42\ntotal 18.92\n" +
				"order 2\norder 2 Bo: draft\ncode C -0.00\nnet 0.00\ntotal 0.00\n"},
		{"another code, and none", taxed + "code A 10%\ncode B 20%\nuse 1 A\nuse 1 B\norders\nuse 1 none\norders\n",
			"order 1\n1 Ana Paz draft 15.14\n1 Ana Paz draft 18.92\n"},
		{"half a cent is rounded up, by line in the discount and in the tax",
			"product A a 0.05 10%\nproduct B b 0.05 10%\nproduct C c 0.25 50%\norder Bo\nadd 1 A 1\nadd 1 B 1\nadd 1 C 1\nshow 1\ncode X 10% A B\nuse 1 X\nshow 1\n",
			`order 1
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.25 = 0.25
net 0.35
tax 10% 0.02
tax 50% 0.13
total 0.50
order 1 Bo: draft
  1 x A a 0.05 = 0.05
  1 x B b 0.05 = 0.05
  1 x C c 0.25 = 0.25
code X -0.02
net 0.33
tax 10% 0.00
tax 50% 0.13
total 0.46
`},
		{"bulk prices", start + `bulk PEN 10 1.00
bulk PEN 3 1.80
bulk PEN 5 1.70
bulk PEN 5 1.60
product PEN Pen 2.10
add 1 PEN 2
orders
add 1 PEN 1
orders
add 1 PEN 3
orders
add 1 PEN 4
orders
`, "order 1\n1 Ana Paz draft 4.20\n1 Ana Paz draft 5.40\n1 Ana Paz draft 9.60\n1 Ana Paz draft 10.00\n"},
		{"a tax that is left out is 0%", taxed + "product PEN Pen 2.00\nproduct APPLE Apple 1.50\nshow 1\n",
			"order 1\norder 1 Ana Paz: draft\n  12 x APPLE Apple 1.25 = 15.00\n  1 x PEN Pen 2.00 = 2.00\ntotal 17.00\n"},
		{"errors", taxed + "bulk NO 1 1.00\ncode C 10% APPLE NO NOR\nuse 1 C\nuse 2 C\nuse 2 none\ncode C 10%\nplace 1\nuse 1 D\nuse 1 C\nuse 1 none\n",
			`order 1
error: no product NO
error: no product NO
error: no code C
error: no order 2
error: no order 2
error: no code D
error: order 1 is placed
error: order 1 is placed
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// The taxes, the bulk prices and the codes are of today while the order is a draft, and then of when it was placed or cancelled.
func TestTaxesAndDiscountsOfTheMoment(t *testing.T) {
	const older, newer = "1 Ana Paz %s 17.03\n", "1 Ana Paz %s 14.40\n"
	const change = "product APPLE Apple 1.50 20%\nbulk APPLE 12 1.00\ncode C 2.00 APPLE PEN\nproduct PEN Pen 2.00 20%\n"
	for _, c := range []struct {
		name, before, after, want string
		state                     state
	}{
		{"draft", "", "", newer, draft},
		{"placed before", "place 1\n", "", older, placed},
		{"placed after", "", "place 1\n", newer, placed},
		{"shipped after", "place 1\n", "ship 1\n", older, shipped},
		{"a draft cancelled before", "cancel 1\n", "", older, cancelled},
		{"a placed one cancelled after", "place 1\n", "cancel 1\n", older, cancelled},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := withoutParcels(answers(t, taxed+"code C 10%\nuse 1 C\n"+c.before+change+c.after+"orders\n"))
			if want := "order 1\n" + fmt.Sprintf(c.want, c.state); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestForms(t *testing.T) {
	for _, line := range []string{
		`product A a 0.01`, `product A-1 "a  b" 9999999.99`, `  product   A   'x'   1.00  `, `product A " " 1.00`, `product A # 1.00`,
		`receive A 999999`, `stock`, `order "Bo"`, `add 1 A 1`, `remove 1 A`, `place 1`, `ship 1`, `cancel 1`, `show 1`,
		`product A a 1.00 0%`, `product A a 1.00 9%`, `product A a 1.00 100%`, `bulk A 1 0.01`,
		`code A 1%`, `code A-1 100% A`, `code A 0.01 A B A`, `use 1 A`, `use 1 none`,
		`product A a 1.00 kg`, `product A a 1.00 0% kg`, `product A kg 1.00 kg`, `receive A 0.5`, `receive A 0.001`, `receive A 999999.999`,
		`receive A 1.00`, `bulk A 2.5 1.00`, `add 1 A 1.50`, `move A 0.125 B C`, `return 1 A 2.5 B`, `orders waiting`,
		`warehouse A`, `warehouse T-2`, `receive A 1 MAIN`, `move A 1 MAIN B`, `ship 1 MAIN`, `orders sending`,
		`return 1 A 1`, `return 1 A 1 B`, `pay Ana 0.01`, `pay "Ana Paz" 1.00`, `balance Ana`, `balance "Ana Paz"`, `customers`,
		`limit Ana 0.00`, `limit "Ana Paz" 1.00`, `limit Ana none`, `limit none none`,
		`orders`, `orders draft`, `orders placed`, `orders shipped`, `orders cancelled`,
	} {
		if _, ok := readCommand(line); !ok {
			t.Errorf("does not read %q", line)
		}
	}
	for _, line := range []string{
		`buy`, `Stock`, `stock 1`, `"stock"`, "stock\t", `product A a`, `product A a 1.00 x`, `product A a b 1.00`,
		`product a a 1.00`, `product 1A a 1.00`, `product -A a 1.00`, `product A_B a 1.00`, `product "A" a 1.00`,
		`product A a 0.00`, `product A a 1`, `product A a 1.0`, `product A a 1.000`, `product A a .50`, `product A a 01.00`,
		`product A a 00.05`, `product A a 10000000.00`, `product A a -1.00`, `product A a +1.00`, `product A a "1.00"`,
		`product A "" 1.00`, `product A "a 1.00`, `product A a" 1.00`, `product A a"b 1.00`, `product A "a"b 1.00`,
		`product A "a""b" 1.00`, `product A "a"1.00`,
		`product A a 1.00 10`, `product A a 1.00 101%`, `product A a 1.00 05%`, `product A a 1.00 00%`, `product A a 1.00 -1%`,
		`product A a 1.00 1.5%`, `product A a 1.00 %`, `product A a 1.00 "10%"`, `product A a 1.00 10 %`, `product A a 1.00 10% 1`,
		`product A a 0.00 10%`, `product A a 10%`,
		`bulk A 1`, `bulk A 0 1.00`, `bulk A 1 0.00`, `bulk A 1 10%`, `bulk a 1 1.00`, `bulk A 1 1.00 1`, `bulk`,
		`code A`, `code`, `code a 1%`, `code none 1%`, `code A 0%`, `code A 101%`, `code A 01%`, `code A 0.00`, `code A 1`, `code A A`,
		`code A "1%"`, `code A "1.00"`, `code "A" 1%`, `code A 1% a`, `code A 1% "A"`, `code A 1% A 1%`,
		`use 1`, `use A`, `use 1 a`, `use 1 None`, `use 1 "none"`, `use 1 "A"`, `use 0 A`, `use 1 A B`, `use 1 none none`,
		`warehouse`, `warehouse a`, `warehouse "A"`, `warehouse A B`, `receive A 1 a`, `receive A 1 "B"`, `receive A 1 B C`,
		`move A 1 B`, `move A 1`, `move A 0 B C`, `move A 1 B c`, `move A 1 B C D`, `move A B C`, `ship 1 a`, `ship 1 "A"`, `ship 1 A B`, `ship A`,
		`return 1 A`, `return 1 A 0`, `return A 1`, `return 1 A 1 b`, `return 1 A 1 "B"`, `return 1 A 1 B C`,
		`pay Ana`, `pay Ana 0.00`, `pay Ana 1`, `pay Ana Paz 1.00`, `pay Ana 1.00 1.00`, `pay Ana none`, `balance`, `balance Ana Paz`,
		`customers Ana`, `limit Ana`, `limit Ana 1`, `limit Ana "none"`, `limit Ana None`, `limit Ana none none`, `limit Ana 1.00 1.00`,
		`receive A 0`, `receive A 01`, `receive A 1000000`, `receive A +1`, `receive A -1`, `receive A`,
		`receive A 0.0`, `receive A 0.000`, `receive A 1.`, `receive A .5`, `receive A 00.5`, `receive A 01.5`, `receive A 1.0000`, `receive A 1000000.5`,
		`receive A 1.5.5`, `receive A 1,5`, `receive A 1kg`, `receive A 1 kg`, `receive A "1.5"`, `add 1.0 A 1`, `place 1.0`, `return 1.5 A 1`,
		`product A a 1.00 KG`, `product A a 1.00 "kg"`, `product A a 1.00 10% "kg"`, `product A a 1.00 kg 10%`, `product A a 1.00 kg kg`,
		`product A a kg`, `product A a 1.00 10%kg`,
		`order`, `order Ana Paz`, `add 1 A`, `add A 1 1`, `add 0 A 1`, `add 1 A "1"`, `remove 1`, `place`, `place x`, `place 1 1`,
		`ship`, `cancel`, `show`, `show 1 "`, `orders open`, `orders Draft`, `orders "draft"`, `orders draft placed`,
	} {
		if c, ok := readCommand(line); ok {
			t.Errorf("reads %q as %#v", line, c)
		}
	}
}

// With random commands, what is reserved in each warehouse is what the orders have, no order waits if there is enough for it, there is always enough for it, what arrived is there
// or has left in a parcel and not come back, what customers owe is as pay, place and return say, an error changes nothing, and nothing changes the bill of an order that is not a draft but to cancel one that is
// sending.
func TestRandomCommands(t *testing.T) {
	for range 200 {
		s := New()
		all := func() string {
			var b strings.Builder
			b.WriteString(s.Do("stock") + s.Do("orders") + s.Do("customers"))
			for n := range s.orders {
				b.WriteString(s.Do(fmt.Sprintf("show %d", n+1)))
			}
			return b.String()
		}
		var script strings.Builder
		arrived := map[string]quantity{} // by SKU
		for range 100 {
			order, sku, qty := 1+rand.Intn(5), string(rune('A'+rand.Intn(4))), 1+rand.Intn(9)
			amount, decimals, sold := quantity(qty)*one, "", ""
			if sku >= "C" {
				sold = " kg"
			}
			if rand.Intn(4) == 0 {
				amount, decimals = amount+125, ".125"
			}
			warehouses := []string{"MAIN", "W1", "W2"}
			w, other := warehouses[rand.Intn(3)], warehouses[rand.Intn(3)]
			lines := []string{
				fmt.Sprintf("product %s n%d %d.00%s", sku, qty, qty, sold),
				fmt.Sprintf("product %s n%d %d.37 %d%%%s", sku, qty, qty, qty*11, sold),
				fmt.Sprintf("bulk %s %d%s 0.%d5", sku, qty, decimals, qty),
				fmt.Sprintf("code %s %d%%", sku, qty*11),
				fmt.Sprintf("code %s %d.00 %s", sku, qty*qty, sku),
				fmt.Sprintf("use %d %s", order, sku),
				fmt.Sprintf("use %d none", order),
				fmt.Sprintf("receive %s %d%s", sku, qty, decimals),
				fmt.Sprintf("receive %s %d%s %s", sku, qty, decimals, w),
				fmt.Sprintf("warehouse %s", w),
				fmt.Sprintf("move %s %d%s %s %s", sku, qty, decimals, w, other),
				fmt.Sprintf("ship %d %s", order, w),
				fmt.Sprintf("ship %d %s", order, w),
				fmt.Sprintf("order c%d", qty%3),
				fmt.Sprintf("return %d %s %d%s", order, sku, qty/3, decimals),
				fmt.Sprintf("return %d %s %d%s %s", order, sku, 1+qty/3, decimals, w),
				fmt.Sprintf("pay c%d %d.50", qty%3, qty),
				fmt.Sprintf("limit c%d %d.00", qty%3, qty*10),
				fmt.Sprintf("limit c%d none", qty%3),
				fmt.Sprintf("add %d %s %d%s", order, sku, qty, decimals),
				fmt.Sprintf("add %d %s %d%s", order, sku, qty, decimals),
				fmt.Sprintf("remove %d %s", order, sku),
				fmt.Sprintf("place %d", order),
				fmt.Sprintf("place %d", order),
				fmt.Sprintf("ship %d", order),
				fmt.Sprintf("cancel %d", order),
			}
			line, before := lines[rand.Intn(len(lines))], all()
			script.WriteString(line + "\n")
			closed := map[int]bill{} // by number
			for _, o := range s.orders {
				if o.state != draft && !(o.state == sending && line == fmt.Sprintf("cancel %d", o.number)) {
					closed[o.number] = s.bill(o)
				}
			}
			owed := map[string]money{}
			for name, a := range s.accounts {
				owed[name] = s.owed(a)
			}
			answer := s.Do(line)
			failed := strings.HasPrefix(answer, "error")
			for name, was := range owed {
				a, change := s.accounts[name], money(0)
				words := strings.Fields(line)
				switch o, _ := s.order(order); {
				case failed:
				case words[0] == "pay" && words[1] == name:
					change = -money(qty*100 + 50)
				case words[0] == "place" && o.customer == name:
					change = s.bill(o).total
					if a.limit != nil && was+change > *a.limit {
						t.Fatalf("%q goes over the limit, after:\n%s", line, script.String())
					}
				case words[0] == "return" && o.customer == name:
					for _, l := range o.lines {
						if l.returned > l.sent() {
							t.Fatalf("%s %s came back, of %s, after:\n%s", l.returned, l.sku, l.sent(), script.String())
						}
					}
					var units, cents money
					if _, err := fmt.Sscanf(answer, "refund %d.%d\n", &units, &cents); err != nil {
						t.Fatalf("%q answers %q: %v", line, answer, err)
					}
					change = -(units*100 + cents)
				case words[0] == "cancel" && o.customer == name:
					continue // it goes back to what it was, or to what has left
				}
				if now := s.owed(a); now != was+change {
					t.Fatalf("%q takes what %s owes from %d to %d, after:\n%s", line, name, was, now, script.String())
				}
			}
			if failed && all() != before {
				t.Fatalf("%q fails, and changes something, after:\n%s", line, script.String())
			}
			if !failed && strings.HasPrefix(line, "receive") {
				arrived[sku] += amount
			}
			for n, was := range closed {
				if now := s.bill(s.orders[n-1]); !reflect.DeepEqual(now, was) {
					t.Fatalf("%q changes the bill of the order %d from %v to %v, after:\n%s", line, n, was, now, script.String())
				}
			}
			for _, o := range s.orders {
				b := s.bill(o)
				var costs, taxes money
				for _, l := range b.lines {
					costs += l.cost
				}
				for _, t := range b.taxes {
					taxes += t.amount
				}
				if b.off < 0 || b.net < 0 || b.off+b.net != costs || b.net+taxes != b.total {
					t.Fatalf("the bill of the order %d does not add up: %v, after:\n%s", o.number, b, script.String())
				}
			}
			type place struct{ sku, warehouse string }
			reserved, left := map[place]quantity{}, map[string]quantity{}
			for _, o := range s.orders {
				inParcels := map[string]quantity{}
				for _, p := range o.parcels {
					for _, it := range p.items {
						inParcels[it.sku] += it.qty
						left[it.sku] += it.qty
					}
				}
				for _, l := range o.lines {
					left[l.sku] -= l.returned
					still := quantity(0)
					for w, n := range l.reserved {
						reserved[place{l.sku, w}] += n
						still += n
					}
					if o.hasReserved() && still+inParcels[l.sku] != l.qty {
						t.Fatalf("the order %d has %s %s, %s reserved and %s sent, after:\n%s", o.number, l.qty, l.sku, still, inParcels[l.sku], script.String())
					}
				}
				if (o.state == waiting) != slices.Contains(s.queue, o) || o.state == waiting && s.missing(o) == "" {
					t.Fatalf("the order %d is %s, with %v, after:\n%s", o.number, o.state, o.lines, script.String())
				}
				if o.hasReserved() != (o.state == placed || o.state == sending) || len(o.parcels) > 0 != (o.state == sending || o.state == shipped) {
					t.Fatalf("the order %d is %s, with %v and %v, after:\n%s", o.number, o.state, o.lines, o.parcels, script.String())
				}
			}
			for sku, p := range s.products {
				for _, w := range s.warehouses {
					if h := p.shelves[w]; h.reserved != reserved[place{sku, w}] || h.free() < 0 {
						t.Fatalf("%s has %v of %s, and orders have %s, after:\n%s", w, h, sku, reserved[place{sku, w}], script.String())
					}
				}
				if there := p.everywhere().stock; there+left[sku] != arrived[sku] {
					t.Fatalf("there are %s %s and %s left, of %s, after:\n%s", there, sku, left[sku], arrived[sku], script.String())
				}
			}
		}
	}
}
