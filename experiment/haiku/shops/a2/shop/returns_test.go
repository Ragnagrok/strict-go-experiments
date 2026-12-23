package shop

import "testing"

// Each script is a set of lines and what they write, as CHANGES.md says of returns and of the tax of each line.
func TestReturnScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the tax is counted line by line, and the tax of a rate is the sum of those",
			"product X Xx 0.05 10%\nproduct Y Yy 0.05 10%\nreceive X 1\nreceive Y 1\norder Z\nadd 1 X 1\nadd 1 Y 1\nshow 1\n",
			"order 1\norder 1 Z: draft\n  1 x X Xx 0.05 = 0.05\n  1 x Y Yy 0.05 = 0.05\nnet 0.10\ntax 10% 0.02\ntotal 0.12\n"},
		{"each return gives back its share of the cost of the line, less what was given back before",
			"product T Tee 0.10 5%\nreceive T 3\norder Cy\nadd 1 T 3\nplace 1\nship 1\n" +
				"return 1 T 1\nreturn 1 T 1\nreturn 1 T 1\nreturn 1 T 1\nshow 1\n",
			"order 1\nparcel 1 from MAIN: 3 T\nrefund 0.11\nrefund 0.10\nrefund 0.11\n" +
				"error: not enough T was sent\n" +
				"order 1 Cy: shipped\n  3 x T Tee 0.10 = 0.30\nnet 0.30\ntax 5% 0.02\ntotal 0.32\n" +
				"parcel 1 from MAIN: 3 T\nreturned 3 T 0.32\n"},
		{"returns go to the warehouse named, or to MAIN, and are in the stock; errors in their order",
			"product A Aa 1.00\nwarehouse SOUTH\nreceive A 2\norder X\nadd 1 A 2\nplace 1\n" +
				"return 1 A 1\nship 1\nreturn 1 A 1 SOUTH\nreturn 9 A 1\nreturn 1 A 1 NORTH\nreturn 1 B 1\n" +
				"return 1 A 2\nreturn 1 A 1\nstock\n",
			"order 1\nerror: order 1 is placed\nparcel 1 from MAIN: 2 A\nrefund 1.00\nerror: no order 9\n" +
				"error: no warehouse NORTH\nerror: order 1 has no B\nerror: not enough A was sent\nrefund 1.00\n" +
				"A 2\n  MAIN 1\n  SOUTH 1\n"},
		{"a sending order with returns cannot be cancelled; one with none keeps what has left",
			"product A Aa 1.00\nreceive A 2\nwarehouse SOUTH\nreceive A 3 SOUTH\norder K\nadd 1 A 4\nplace 1\n" +
				"ship 1 MAIN\nreturn 1 A 1\ncancel 1\nship 1\nshow 1\n",
			"order 1\nparcel 1 from MAIN: 2 A\nrefund 1.00\nerror: order 1 has returns\nparcel 2 from SOUTH: 2 A\n" +
				"order 1 K: shipped\n  4 x A Aa 1.00 = 4.00\ntotal 4.00\n" +
				"parcel 1 from MAIN: 2 A\nparcel 2 from SOUTH: 2 A\nreturned 1 A 1.00\n"},
		{"cancelling a sending order with nothing returned keeps only what has left",
			"product A Aa 1.00\nreceive A 2\nwarehouse SOUTH\nreceive A 3 SOUTH\norder K\nadd 1 A 4\nplace 1\n" +
				"ship 1 MAIN\ncancel 1\nshow 1\nstock\n",
			"order 1\nparcel 1 from MAIN: 2 A\norder 1 K: shipped\n  2 x A Aa 1.00 = 2.00\ntotal 2.00\n" +
				"parcel 1 from MAIN: 2 A\nA 3\n  SOUTH 3\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
