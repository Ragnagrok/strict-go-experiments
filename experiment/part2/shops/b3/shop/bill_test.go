package shop

import (
	"strings"
	"testing"
)

// The example of CHANGES.md, with the order still a draft.
const taxed = `product PEN "Blue pen" 2.00 21%
product APPLE "Red apple" 1.50 10%
bulk APPLE 10 1.25
receive APPLE 100
receive PEN 100
code SPRING 10%
order "Ana Paz"
add 1 APPLE 12
add 1 PEN 1
use 1 SPRING
`

const taxedBill = `  12 x APPLE Red apple 1.25 = 15.00
  1 x PEN Blue pen 2.00 = 2.00
code SPRING -1.70
net 15.30
tax 10% 1.35
tax 21% 0.38
total 17.03
`

// afterwards is what `show 1` writes after the commands, without its first line.
func afterwards(t *testing.T, commands string) string {
	t.Helper()
	_, shown, _ := strings.Cut(answers(t, commands+"show 1\n"), "order 1 Ana Paz: ")
	_, bill, _ := strings.Cut(shown, "\n")
	return bill
}

func TestBills(t *testing.T) {
	const two = "product A a 1.00\nproduct B b 2.00\norder \"Ana Paz\"\nadd 1 A 1\nadd 1 B 1\n"
	const twoLines = "  1 x A a 1.00 = 1.00\n  1 x B b 2.00 = 2.00\n"
	for _, c := range []struct{ name, input, want string }{
		{"the example", taxed, taxedBill},
		{"a tax and no code", taxed + "use 1 none\nremove 1 APPLE\n",
			"  1 x PEN Blue pen 2.00 = 2.00\nnet 2.00\ntax 21% 0.42\ntotal 2.42\n"},
		{"a product again without its tax", taxed + "remove 1 APPLE\nuse 1 none\nproduct PEN Pen 2.00\n",
			"  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n"},
		{"a code and no tax", two + "code C 50%\nuse 1 C\n", twoLines + "code C -1.50\nnet 1.50\ntotal 1.50\n"},
		{"a code for some", two + "code C 50% B\nuse 1 C\n", twoLines + "code C -1.00\nnet 2.00\ntotal 2.00\n"},
		{"a code for none of its lines", two + "product D d 1.00\ncode C 50% D\nuse 1 C\n",
			twoLines + "code C -0.00\nnet 3.00\ntotal 3.00\n"},
		{"an empty order with a code", "order \"Ana Paz\"\ncode C 5.00\nuse 1 C\n", "code C -0.00\nnet 0.00\ntotal 0.00\n"},
		{"an amount goes through the lines in order", two + "product A a 1.00 10%\nproduct B b 2.00 20%\ncode C 1.50 B A\nuse 1 C\n",
			twoLines + "code C -1.50\nnet 1.50\ntax 10% 0.00\ntax 20% 0.30\ntotal 1.80\n"},
		{"an amount only from what it is for", two + "code C 1.50 A\nuse 1 C\n", twoLines + "code C -1.00\nnet 2.00\ntotal 2.00\n"},
		{"an amount larger than the order", two + "code C 100.00\nuse 1 C\n", twoLines + "code C -3.00\nnet 0.00\ntotal 0.00\n"},
		{"another code takes its place", two + "code C 50%\ncode D 1.00\nuse 1 C\nuse 1 D\n",
			twoLines + "code D -1.00\nnet 2.00\ntotal 2.00\n"},
		{"each line rounds its half cent up", "product A a 0.05\nproduct B b 0.05\norder \"Ana Paz\"\nadd 1 A 1\nadd 1 B 1\ncode C 50%\nuse 1 C\n",
			"  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\ncode C -0.06\nnet 0.04\ntotal 0.04\n"},
		{"the tax rounds each of its lines", "product A a 0.05 10%\nproduct B b 0.05 10%\norder \"Ana Paz\"\nadd 1 A 1\nadd 1 B 1\n",
			"  1 x A a 0.05 = 0.05\n  1 x B b 0.05 = 0.05\nnet 0.10\ntax 10% 0.02\ntotal 0.12\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := afterwards(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestBulkPrices(t *testing.T) {
	const bulks = "product A a 5.00\nbulk A 10 3.00\nbulk A 5 4.00\nbulk A 20 9.00\norder \"Ana Paz\"\n"
	for _, c := range []struct{ commands, want string }{
		{"add 1 A 4\n", "4 x A a 5.00 = 20.00"},
		{"add 1 A 5\n", "5 x A a 4.00 = 20.00"},
		{"add 1 A 9\nadd 1 A 1\n", "10 x A a 3.00 = 30.00"},
		{"add 1 A 20\n", "20 x A a 9.00 = 180.00"},
		{"add 1 A 5\nbulk A 5 1.00\n", "5 x A a 1.00 = 5.00"},
		{"add 1 A 5\nproduct A b 7.00\n", "5 x A b 4.00 = 20.00"},
	} {
		if got := afterwards(t, bulks+c.commands); !strings.Contains(got, "  "+c.want+"\n") {
			t.Errorf("after %q, want %q:\n%s", c.commands, c.want, got)
		}
	}
}

// Each change is seen in a draft, and not in an order that was one.
func TestABillIsAgreedOnLeavingDraft(t *testing.T) {
	for _, change := range []string{
		"product PEN Pen 2.00 21%\n", "product PEN \"Blue pen\" 3.00 21%\n", "product PEN \"Blue pen\" 2.00 22%\n",
		"bulk PEN 1 1.00\n", "bulk APPLE 10 1.00\n", "code SPRING 20%\n", "code SPRING 10% PEN\n",
	} {
		if afterwards(t, taxed+change) == taxedBill {
			t.Errorf("%q does not change a draft", change)
		}
		for _, leave := range []string{"place 1\n", "cancel 1\n"} {
			if got := afterwards(t, taxed+leave+change); got != taxedBill {
				t.Errorf("after %q and %q:\n%s", leave, change, got)
			}
		}
		if got := afterwards(t, taxed+"place 1\n"+change+"cancel 1\n"); got != taxedBill {
			t.Errorf("placed, %q and cancelled:\n%s", change, got)
		}
	}
}

func TestErrorsOfTaxesAndDiscounts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"bulk", "bulk APPLE 1 1.00\n", "error: no product APPLE\n"},
		{"code changes nothing", taxed + "code SPRING 50% PEN NO NOR\norders\n",
			"order 1\nerror: no product NO\n1 Ana Paz draft 17.03\n"},
		{"use", taxed + "use 7 NO\nplace 1\nuse 1 NO\nuse 1 SPRING\nuse 1 none\nuse 7 none\norders\n",
			"order 1\nerror: no order 7\nerror: no code NO\nerror: order 1 is placed\nerror: order 1 is placed\n" +
				"error: no order 7\n1 Ana Paz placed 17.03\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
