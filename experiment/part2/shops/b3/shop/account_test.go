package shop

import "testing"

// Orders 1 and 2 of Ana Paz, of 10.00 each, and 3 of Bo, all drafts.
const drafts = `product A a 10.00
receive A 100
order "Ana Paz"
order "Ana Paz"
order Bo
add 1 A 1
add 2 A 1
add 3 A 1
`

const draftsAnswer = "order 1\norder 2\norder 3\n"

func TestAccounts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"no customers", "customers\n", ""},
		{"through the states", drafts + "customers\nplace 1\nbalance \"Ana Paz\"\nplace 2\nship 2\ncustomers\ncancel 1\nbalance \"Ana Paz\"\nreturn 2 A 1\nbalance \"Ana Paz\"\n",
			draftsAnswer + "Ana Paz owes nothing\nBo owes nothing\nAna Paz owes 10.00\nparcel 1 from MAIN: 1 A\n" +
				"Ana Paz owes 20.00\nBo owes nothing\nAna Paz owes 10.00\nrefund 10.00\nAna Paz owes nothing\n"},
		{"paying", drafts + "place 3\npay Bo 9.95\nbalance Bo\npay Bo 0.05\nbalance Bo\npay Bo 2.00\nbalance Bo\n",
			draftsAnswer + "Bo owes 0.05\nBo owes nothing\nBo is owed 2.00\n"},
		{"in the order of the names", "order b\norder \"a b\"\norder é\norder B\norder a\ncancel 1\ncustomers\n",
			"order 1\norder 2\norder 3\norder 4\norder 5\nB owes nothing\na owes nothing\na b owes nothing\nb owes nothing\né owes nothing\n"},
		{"only part of an order was sent", spread + "place 1\nship 1 MAIN\nbalance \"Ana Paz\"\ncancel 1\nbalance \"Ana Paz\"\n",
			"order 1\nparcel 1 from MAIN: 6 APPLE\nAna Paz owes 11.22\nAna Paz owes 6.60\n"},
		{"a limit", drafts + "limit \"Ana Paz\" 19.99\nplace 1\nplace 2\nplace 3\nstock\norders draft\nlimit \"Ana Paz\" 20.00\nplace 2\norders draft\n",
			draftsAnswer + "error: Ana Paz would owe 20.00, over 19.99\nA 100 (2 reserved)\n2 Ana Paz draft 10.00\n"},
		{"a limit of nothing, and none", drafts + "limit Bo 0.00\nplace 3\npay Bo 4.00\nplace 3\nlimit Bo none\nplace 3\nbalance Bo\n",
			draftsAnswer + "error: Bo would owe 10.00, over 0.00\nerror: Bo would owe 6.00, over 0.00\nBo owes 6.00\n"},
		{"the limit is also for what would wait", drafts + "limit Bo 0.00\nadd 3 A 100\nplace 3\norders draft\n",
			draftsAnswer + "error: Bo would owe 1010.00, over 0.00\n1 Ana Paz draft 10.00\n2 Ana Paz draft 10.00\n3 Bo draft 1010.00\n"},
		{"errors", "pay \"Ana Paz\" 1.00\nbalance Ana\nlimit Ana 1.00\nlimit Ana none\n",
			"error: no customer Ana Paz\nerror: no customer Ana\nerror: no customer Ana\nerror: no customer Ana\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
