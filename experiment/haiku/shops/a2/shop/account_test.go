package shop

import "testing"

// Each script is a set of lines and what they write, as CHANGES.md says of customers, payments and limits.
func TestAccountScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"what a customer owes is their placed orders, less what is given back and what they paid",
			"product A Aa 1.00\nreceive A 4\norder \"Ana Paz\"\nadd 1 A 4\npay \"Ana Paz\" 1.00\nbalance \"Ana Paz\"\n" +
				"place 1\nbalance \"Ana Paz\"\nship 1\nreturn 1 A 1\nbalance \"Ana Paz\"\nreturn 1 A 3\nbalance \"Ana Paz\"\n" +
				"customers\nbalance Nobody\npay Nobody 1.00\n",
			"order 1\nAna Paz is owed 1.00\nAna Paz owes 3.00\nparcel 1 from MAIN: 4 A\nrefund 1.00\nAna Paz owes 2.00\n" +
				"refund 3.00\nAna Paz is owed 1.00\nAna Paz is owed 1.00\nerror: no customer Nobody\nerror: no customer Nobody\n"},
		{"the most a customer may owe: placing over it is an error, and none is no limit",
			"product A Aa 1.00\nreceive A 10\norder B\nadd 1 A 5\norder B\nadd 2 A 3\nlimit B 4.00\nplace 1\nlimit B 5.00\n" +
				"place 1\nplace 2\nlimit B none\nplace 2\ncustomers\ncancel 2\ncustomers\nlimit Nobody 1.00\nlimit B 0.00\n",
			"order 1\norder 2\nerror: B would owe 5.00, over 4.00\nerror: B would owe 8.00, over 5.00\n" +
				"B owes 8.00\nB owes 5.00\nerror: no customer Nobody\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestParseAccountCommands(t *testing.T) {
	for _, c := range []struct {
		line string
		ok   bool
	}{
		{"return 1 APPLE 2", true},
		{"return 1 APPLE 2 SOUTH", true},
		{"return 1 APPLE 2 south", false},
		{"return 1 APPLE", false},
		{"return 0 APPLE 1", false},
		{"return 1 APPLE 0", false},
		{"return 1 \"APPLE\" 1", false},
		{"return 1 APPLE 2 SOUTH X", false},
		{"pay \"Ana Paz\" 1.00", true},
		{"pay Ana 0.00", false},
		{"pay Ana 1", false},
		{"pay Ana", false},
		{"pay Ana 1.00 x", false},
		{"balance Ana", true},
		{"balance \"Ana Paz\"", true},
		{"balance", false},
		{"balance Ana Paz", false},
		{"customers", true},
		{"customers x", false},
		{"limit Ana 0.00", true},
		{"limit Ana none", true},
		{"limit Ana \"none\"", false},
		{"limit Ana", false},
		{"limit Ana 1.5", false},
		{"limit Ana none 1.00", false},
	} {
		if _, ok := parse(c.line); ok != c.ok {
			t.Errorf("parse(%q) ok = %v, want %v", c.line, ok, c.ok)
		}
	}
}
