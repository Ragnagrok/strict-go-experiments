package shop

import (
	"fmt"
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

const twoProducts = `product APPLE "Red apple" 1.50
product PEN "Blue pen" 2.00
receive APPLE 10
receive PEN 1
`

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"nothing", "", ""},
		{"blank lines and comments", "\n   \n# stock 1\n  #x \"\n", ""},
		{"a sale", twoProducts + `order "Ana Paz"
order Bo
add 1 APPLE 1
add 1 PEN 1
add 1 APPLE 2
place 1
stock
show 1
orders
orders placed
orders shipped
ship 1
stock
orders shipped
`, `order 1
order 2
APPLE 10 (3 reserved)
PEN 1 (1 reserved)
order 1 Ana Paz: placed
  3 x APPLE Red apple 1.50 = 4.50
  1 x PEN Blue pen 2.00 = 2.00
total 6.50
1 Ana Paz placed 6.50
2 Bo draft 0.00
1 Ana Paz placed 6.50
parcel 1 from MAIN: 3 APPLE, 1 PEN
APPLE 7
PEN 0
1 Ana Paz shipped 6.50
`},
		{"stock is sorted by character", "product B x 1.00\nproduct A1 x 1.00\nproduct A-B x 1.00\nproduct A x 1.00\nproduct AB x 1.00\nstock\n",
			"A 0\nA-B 0\nA1 0\nAB 0\nB 0\n"},
		{"a new price keeps the stock", twoProducts + "product PEN Pen 3.00\nstock\n", "APPLE 10\nPEN 1\n"},
		{"a line removed and added goes last", twoProducts + "order Bo\nadd 1 APPLE 1\nadd 1 PEN 1\nremove 1 APPLE\nadd 1 APPLE 1\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  1 x PEN Blue pen 2.00 = 2.00\n  1 x APPLE Red apple 1.50 = 1.50\ntotal 3.50\n"},
		{"cancelling frees what is reserved", twoProducts + "order Bo\nadd 1 PEN 1\nplace 1\norder Al\nadd 2 PEN 1\nplace 2\ncancel 1\nplace 2\nstock\n",
			"order 1\norder 2\norder 2 waits for PEN\norder 2 placed\nerror: order 2 is placed\nAPPLE 10\nPEN 1 (1 reserved)\n"},
		{"the errors of receive and add", twoProducts + "receive X 1\norder Bo\nadd 2 X 1\nadd 1 X 1\nadd 1 PEN 1\nplace 1\nadd 1 X 1\nadd 1 PEN 1\n",
			"error: no product X\norder 1\nerror: no order 2\nerror: no product X\nerror: no product X\nerror: order 1 is placed\n"},
		{"the errors of remove", twoProducts + "remove 1 PEN\norder Bo\nremove 1 X\nadd 1 PEN 1\nplace 1\nremove 1 X\n",
			"error: no order 1\norder 1\nerror: order 1 has no X\nerror: order 1 is placed\n"},
		{"the errors of place", twoProducts + "place 1\norder Bo\nplace 1\nadd 1 PEN 2\nadd 1 APPLE 11\nplace 1\nstock\nreceive PEN 1\nplace 1\nreceive APPLE 1\nplace 1\nship 1\nplace 1\n",
			"error: no order 1\norder 1\nerror: order 1 is empty\norder 1 waits for PEN\nAPPLE 10\nPEN 1\nerror: order 1 is waiting\norder 1 placed\nerror: order 1 is placed\nparcel 1 from MAIN: 2 PEN, 11 APPLE\nerror: order 1 is shipped\n"},
		{"the errors of ship, cancel and show", twoProducts + "ship 1\ncancel 1\nshow 1\norder Bo\nship 1\nadd 1 PEN 1\nplace 1\nship 1\nship 1\ncancel 1\norder Al\ncancel 2\ncancel 2\nshow 2\n",
			"error: no order 1\nerror: no order 1\nerror: no order 1\norder 1\nerror: order 1 is draft\nparcel 1 from MAIN: 1 PEN\nerror: order 1 is shipped\nerror: order 1 is shipped\norder 2\nerror: order 2 is cancelled\norder 2 Al: cancelled\ntotal 0.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// An order has the names and prices of today only while it is a draft.
func TestWhenPricesAreFixed(t *testing.T) {
	for _, c := range []struct{ name, before, after, want string }{
		{"draft", "", "", "9.00"},
		{"placed", "place 1\n", "", "2.00"},
		{"shipped", "place 1\n", "ship 1\n", "2.00"},
		{"cancelled as a draft", "cancel 1\n", "", "2.00"},
		{"cancelled when placed", "place 1\n", "cancel 1\n", "2.00"},
		{"placed after the change", "", "place 1\n", "9.00"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := answers(t, twoProducts+"order Bo\nadd 1 PEN 1\n"+c.before+"product PEN New 9.00\n"+c.after+"show 1\n")
			name := map[string]string{"2.00": "Blue pen", "9.00": "New"}[c.want]
			if want := fmt.Sprintf("  1 x PEN %s %s = %s\ntotal %s\n", name, c.want, c.want, c.want); !strings.Contains(got, want) {
				t.Errorf("got:\n%s\nwant in it:\n%s", got, want)
			}
		})
	}
}

func TestForms(t *testing.T) {
	for _, line := range []string{
		`stock`, `  stock  `, `product   A  b   0.01 `, `product T-SHIRT2 "a  b" 1200.00`, `product A- #x 9999999.99`,
		`receive A 999999`, `order " "`, `order "Ana"`, `order placed`, `orders`, `orders draft`, `orders placed`, `orders shipped`,
		`product A b 1.00 kg`, `product A b 1.00 7% kg`, `product A kg 1.00 kg`, `receive A 2.5`, `receive A 0.125 S`, `add 1 A 1.50`, `bulk A 0.5 1.00`,
		`move A 1.5 S T`, `return 1 A 0.5`, `return 1 A 0.5 S`, `orders waiting`,
		`product A b 1.00 0%`, `product A b 1.00 7%`, `product A b 1.00 100%`, `bulk A 1 0.01`, `code A 1%`, `code A-1 100% A`,
		`code A 0.01 A B A`, `use 1 A`, `use 1 none`,
		`warehouse S-1`, `receive A 1 S`, `move A 1 S MAIN`, `move A 1 S S`, `ship 1 S`, `orders sending`,
		`return 1 A 1`, `return 1 A 1 S`, `pay "Ana Paz" 0.01`, `pay none 1.00`, `balance Ana`, `balance "Ana Paz"`, `customers`,
		`limit Ana 0.00`, `limit "Ana Paz" 20.00`, `limit Ana none`, `limit none none`,
		`orders cancelled`, `add 1 A 1`, `remove 1 A`, `place 1`, `ship 1`, `cancel 1`, `show 999999`,
	} {
		if _, ok := readCommand(line); !ok {
			t.Errorf("refuses %s", line)
		}
	}
	for _, line := range []string{
		`Stock`, `"stock"`, `stock 1`, `sell`, `product A b`, `product A b 1.00 c`, `product a b 1.00`, `product 1A b 1.00`,
		`product "A" b 1.00`, `product A b "1.00"`, `product A b 0.00`, `product A b 00.05`, `product A b 01.00`, `product A b 1`,
		`product A b 1.0`, `product A b 1.000`, `product A b .50`, `product A b -1.00`, `product A b 10000000.00`, `product A_B b 1.00`,
		`receive A 0`, `receive A 01`, `receive A 1000000`, `receive A +1`, `receive A "1"`, `receive A`, `order`, `order Ana Paz`,
		`order ""`, `order "Ana`, `order Ana"`, `order A"n"a`, `order "Ana"Paz`, `order "Ana""Paz"`, `order "Ana" "Paz"`,
		`orders open`, `orders "placed"`, `orders Placed`, `orders placed shipped`, `show 0`, `show x`, `show`, `place 1 2`,
		`product A b 1.00 "kg"`, `product A b 1.00 kg 7%`, `product A b 1.00 kg kg`, `product A b 1.00 7% KG`, `product A b 1.00 7% 7% kg`, `product A b kg`,
		`receive A 0.0`, `receive A "1.5"`, `receive A 1.5 kg`, `add 1.0 A 1`, `add 1 A 01.5`, `bulk A 0.0 1.00`, `move A 1. S T`, `return 1 A 1.2345`, `place 1.0`,
		`product A b 1.00 10`, `product A b 1.00 101%`, `product A b 1.00 00%`, `product A b 1.00 07%`, `product A b 1.00 "7%"`,
		`product A b 1.00 7.5%`, `product A b 1.00 -1%`, `product A b 1.00 %`, `product A b 1.00 7 %`, `product A b 1.00 7% 7%`,
		`bulk A 0 1.00`, `bulk A 1 0.00`, `bulk A 1`, `bulk A 1 1.00 1`, `bulk a 1 1.00`, `bulk A 1 "1.00"`, `bulk A 1 5%`,
		`code A`, `code a 1%`, `code A 0%`, `code A 101%`, `code A 0.00`, `code A 1`, `code A "1%"`, `code A "1.00"`, `code "A" 1%`,
		`code A 1% a`, `code A 1% A "B"`, `code none 1%`, `use 1`, `use 1 "none"`, `use 1 a`, `use 1 "A"`, `use 0 A`, `use 0 none`, `use 1 A B`,
		`warehouse`, `warehouse s`, `warehouse "S"`, `warehouse 1S`, `warehouse S T`, `receive A 1 s`, `receive A 1 "S"`, `receive A 1 S T`,
		`receive A S 1`, `move A 1 S`, `move A 0 S T`, `move a 1 S T`, `move A 1 s T`, `move A 1 S "T"`, `move A 1 S T U`, `move A 1`,
		`ship 1 s`, `ship 1 "S"`, `ship 0 S`, `ship 1 S T`, `ship S`, `ship`, `orders sent`,
		`return 1 A`, `return 1 A 0`, `return 0 A 1`, `return 1 a 1`, `return 1 A 1 s`, `return 1 A 1 "S"`, `return 1 A 1 S T`, `return A 1`,
		`pay Ana`, `pay Ana 0.00`, `pay Ana 1`, `pay Ana "1.00"`, `pay Ana none`, `pay Ana Paz 1.00`, `pay "" 1.00`, `balance`, `balance Ana Paz`,
		`customers Ana`, `limit Ana`, `limit Ana "none"`, `limit Ana "1.00"`, `limit Ana 1`, `limit Ana None`, `limit Ana 1.00 none`,
		`add 1 A`, `add A 1 1`, `remove 1`, `remove 1 A 1`,
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%s says %q", line, got)
		}
	}
}

func TestLongLine(t *testing.T) {
	name := strings.Repeat("x", 200_000)
	if got := answers(t, "order "+name+"\norders"); got != "order 1\n1 "+name+" draft 0.00\n" {
		t.Errorf("says %d characters", len(got))
	}
}
