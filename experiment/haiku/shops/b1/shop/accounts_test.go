package shop

import "testing"

// accountSetup is APPLE at 1.00 with 10% tax, and 10 of them in MAIN: an order of 3 comes to 3.30.
const accountSetup = "product APPLE \"Red apple\" 1.00 10%\nreceive APPLE 10\n"

func TestAccounts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"a customer owes what their placed orders come to",
			accountSetup + "order \"Ana Paz\"\nbalance \"Ana Paz\"\nadd 1 APPLE 3\nplace 1\nbalance \"Ana Paz\"\n",
			"order 1\nAna Paz owes nothing\nAna Paz owes 3.30\n"},
		{"payments, and more paid than owed is owed back",
			accountSetup + "order \"Ana Paz\"\nadd 1 APPLE 3\nplace 1\npay \"Ana Paz\" 1.00\nbalance \"Ana Paz\"\n" +
				"pay \"Ana Paz\" 5.00\nbalance \"Ana Paz\"\npay Bo 1.00\nbalance Bo\n",
			"order 1\nAna Paz owes 2.30\nAna Paz is owed 2.70\nerror: no customer Bo\nerror: no customer Bo\n"},
		{"customers are sorted by name, and each order makes one, whatever its state",
			accountSetup + "customers\norder Bo\norder \"Ana Paz\"\nadd 2 APPLE 3\nplace 2\ncustomers\n",
			"order 1\norder 2\nAna Paz owes 3.30\nBo owes nothing\n"},
		{"a cancelled order is not owed",
			accountSetup + "order \"A B\"\nadd 1 APPLE 3\nplace 1\ncancel 1\nbalance \"A B\"\norders\n",
			"order 1\nA B owes nothing\n1 A B cancelled 3.30\n"},
		{"what is given back is taken off what is owed",
			accountSetup + "order A\nadd 1 APPLE 3\nplace 1\nship 1\nreturn 1 APPLE 1\nbalance A\nreturn 1 APPLE 2\nbalance A\n",
			"order 1\nparcel 1 from MAIN: 3 APPLE\nrefund 1.10\nA owes 2.20\nrefund 2.20\nA owes nothing\n"},
		{"a limit stops a placing that would owe more, counting what they owe and what the order costs",
			accountSetup +
				"order \"Ana Paz\"\nadd 1 APPLE 3\nplace 1\nlimit \"Ana Paz\" 5.00\n" +
				"order \"Ana Paz\"\nadd 2 APPLE 2\nplace 2\nbalance \"Ana Paz\"\n" +
				"limit \"Ana Paz\" none\nplace 2\nbalance \"Ana Paz\"\n" +
				"limit \"Ana Paz\" 0.00\norder \"Ana Paz\"\nadd 3 APPLE 1\nplace 3\n" +
				"pay \"Ana Paz\" 5.50\nbalance \"Ana Paz\"\nplace 3\n" +
				"limit Bo 1.00\nlimit \"Ana Paz\" 1.5\n",
			"order 1\norder 2\n" +
				"error: Ana Paz would owe 5.50, over 5.00\n" +
				"Ana Paz owes 3.30\nAna Paz owes 5.50\n" +
				"order 3\n" +
				"error: Ana Paz would owe 6.60, over 0.00\n" +
				"Ana Paz owes nothing\n" +
				"error: Ana Paz would owe 1.10, over 0.00\n" +
				"error: no customer Bo\nerror: bad command\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Lines that the grammar of returns, payments and limits does not give are bad commands, and change nothing.
func TestAccountBadCommands(t *testing.T) {
	for _, line := range []string{
		"return", "return 1 APPLE", "return 1 APPLE 0", "return 1 apple 1", "return x APPLE 1", "return 01 APPLE 1",
		"return 1 APPLE 1 SOUTH extra", "return \"1\" APPLE 1", "return 1 APPLE 1 \"SOUTH\"", "Return 1 APPLE 1",
		"pay", "pay Ana", "pay Ana 0.00", "pay Ana -1.00", "pay Ana 1", "pay Ana 1.5", "pay Ana 1.00 extra", "pay \"\" 1.00",
		"balance", "balance a b", "balance \"\"", "customers now", "customers \"x\"",
		"limit", "limit Ana", "limit Ana None", "limit Ana -1.00", "limit Ana \"none\"", "limit Ana 1", "limit Ana 1.500",
		"limit Ana none none", "limit \"\" 1.00",
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%q: got %q", line, got)
		}
	}
}
