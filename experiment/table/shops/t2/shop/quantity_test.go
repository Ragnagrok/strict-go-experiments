package shop

import (
	"strings"
	"testing"
)

func TestKilos(t *testing.T) {
	const both = "product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\nwarehouse SOUTH\n"
	for _, c := range []struct{ name, input, want string }{
		{"the example",
			both + "stock\nreceive APPLE 6.75\nreceive APPLE 2.750 SOUTH\nreceive PEN 2.0\norder \"Ana Paz\"\nadd 1 APPLE 1.250\nadd 1 PEN 2\nplace 1\n" +
				"order Bo\nadd 2 APPLE 2\nplace 2\nship 1\nreturn 1 APPLE 0.5\nshow 1\nstock\n",
			"APPLE 0 kg\nPEN 0\norder 1\norder 2\nparcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nrefund 0.75\n" +
				"order 1 Ana Paz: shipped\n  1.25 kg x APPLE Red apple 1.50 = 1.88\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.88\n" +
				"parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nreturned 0.5 kg APPLE 0.75\n" +
				"APPLE 8.75 kg (2 kg reserved)\n  MAIN 6 kg (2 kg reserved)\n  SOUTH 2.75 kg\nPEN 0\n"},
		{"a cost is rounded, a half up, before the discount and the tax",
			"product A a 0.10 50% kg\norder Bo\nadd 1 A 0.05\nshow 1\nremove 1 A\nadd 1 A 0.049\nshow 1\n",
			"order 1\norder 1 Bo: draft\n  0.05 kg x A a 0.10 = 0.01\nnet 0.01\ntax 50% 0.01\ntotal 0.02\n" +
				"order 1 Bo: draft\n  0.049 kg x A a 0.10 = 0.00\nnet 0.00\ntax 50% 0.00\ntotal 0.00\n"},
		{"bulk from a part of a kilo",
			"product A a 1.00 kg\nbulk A 2.5 0.50\nbulk A 2.50 0.40\norder Bo\nadd 1 A 2.499\norders\nadd 1 A 0.001\norders\n",
			"order 1\n1 Bo draft 2.50\n1 Bo draft 1.00\n"},
		{"returns give back all in the end",
			"product A a 1.00 kg\nreceive A 0.3\norder Bo\nadd 1 A 0.3\nplace 1\nship 1\nreturn 1 A 0.155\nreturn 1 A 0.146\nreturn 1 A 0.145\nbalance Bo\n",
			"order 1\nparcel 1 from MAIN: 0.3 kg A\nrefund 0.16\nerror: not enough A was sent\nrefund 0.14\nBo owes nothing\n"},
		{"a product is sold as it was",
			both + "product APPLE a 9.00\nproduct APPLE a 9.00 5%\nproduct PEN p 9.00 kg\nproduct PEN p 9.00 5% kg\norder Bo\nadd 1 APPLE 1\nadd 1 PEN 1\norders\n" +
				"product APPLE a 9.00 10% kg\nproduct PEN p 9.00\norders\n",
			"error: APPLE is sold by the kilo\nerror: APPLE is sold by the kilo\nerror: PEN is sold by the unit\nerror: PEN is sold by the unit\n" +
				"order 1\n1 Bo draft 3.50\n1 Bo draft 18.90\n"},
		{"what is sold by the unit, after what there is not and before the rest",
			both + "bulk X 1.5 1.00\nbulk PEN 1.5 1.00\nreceive X 1.5 Y\nreceive PEN 1.5 Y\nreceive PEN 1.5\nmove PEN 1.5 Y MAIN\nmove PEN 1.5 MAIN Y\nmove PEN 1.5 MAIN SOUTH\n" +
				"receive PEN 1\nadd 1 PEN 1.5\norder Bo\nadd 1 X 1.5\nadd 1 PEN 1.5\nadd 1 PEN 1\nreturn 1 PEN 1.5\nplace 1\nadd 1 PEN 1.5\nadd 1 PEN 1\nship 1\n" +
				"return 1 PEN 1.5 Y\nreturn 1 X 1.5\nreturn 1 APPLE 1.5\nreturn 1 PEN 1.5\nreturn 1 PEN 2\nstock\n",
			"error: no product X\nerror: PEN is sold by the unit\nerror: no product X\nerror: no warehouse Y\nerror: PEN is sold by the unit\n" +
				"error: no warehouse Y\nerror: no warehouse Y\nerror: PEN is sold by the unit\n" +
				"error: no order 1\norder 1\nerror: no product X\nerror: PEN is sold by the unit\nerror: order 1 is draft\nerror: PEN is sold by the unit\nerror: order 1 is placed\n" +
				"parcel 1 from MAIN: 1 PEN\nerror: no warehouse Y\nerror: order 1 has no X\nerror: order 1 has no APPLE\nerror: PEN is sold by the unit\n" +
				"error: not enough PEN was sent\nAPPLE 0 kg\nPEN 0\n"},
		{"large amounts",
			"product A a 9999999.99 100% kg\nreceive A 999999.999\n" + strings.Repeat("receive A 999999.999\n", 99) + "order Bo\n" + strings.Repeat("add 1 A 999999.999\n", 100) +
				"place 1\nship 1\nreturn 1 A 999999.999\nstock\n",
			"order 1\nparcel 1 from MAIN: 99999999.9 kg A\nrefund 19999999960000.00\nA 999999.999 kg\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestQuantities(t *testing.T) {
	for _, q := range []string{"0", "0.0", "0.000", "00.5", "01", "01.5", "1.", ".5", "1.2345", "1234567", "1234567.5", "-1", "+1", "1,5", "1.5kg", "\"1.5\"", "1.5.5"} {
		if got := answers(t, "product A a 1.00 kg\nreceive A "+q+"\n"); got != "error: bad command\n" {
			t.Errorf("%q answers %q", q, got)
		}
	}
	for q, want := range map[string]string{
		"2.5": "2.5", "0.125": "0.125", "3": "3", "1.50": "1.5", "0.5": "0.5", "0.001": "0.001", "10.000": "10", "100": "100", "1.05": "1.05", "999999.999": "999999.999",
	} {
		if got := answers(t, "product A a 1.00 kg\nreceive A "+q+"\nstock\n"); got != "A "+want+" kg\n" {
			t.Errorf("%q answers %q", q, got)
		}
	}
	for _, l := range []string{"product A a 1.00 KG", "product A a 1.00 \"kg\"", "product A a 1.00 kg 5%", "product A a 1.00 kg kg", "product A a kg", "product A a 1.00 5% 5% kg"} {
		if got := answers(t, l+"\n"); got != "error: bad command\n" {
			t.Errorf("%q answers %q", l, got)
		}
	}
}
