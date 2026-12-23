package shop

import "testing"

// kgSetup is APPLE, by the kilo at 1.50 (no tax), and PEN by the unit; MAIN has 6 kg of APPLE and 5 PEN, SOUTH 2.75 kg.
const kgSetup = "product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\nreceive APPLE 6\nwarehouse SOUTH\n" +
	"receive APPLE 2.75 SOUTH\nreceive PEN 5\n"

func TestSoldByTheKilo(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"decimals in every place they are written, and the rounding of a line to the cent",
			kgSetup + "order \"Ana Paz\"\nadd 1 APPLE 1.25\nadd 1 PEN 2\nplace 1\nshow 1\nship 1\nreturn 1 APPLE 0.5\nshow 1\nstock\n",
			"order 1\n" +
				"order 1 Ana Paz: placed\n  1.25 kg x APPLE Red apple 1.50 = 1.88\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.88\n" +
				"parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\n" +
				"refund 0.75\n" +
				"order 1 Ana Paz: shipped\n  1.25 kg x APPLE Red apple 1.50 = 1.88\n  2 x PEN Blue pen 2.00 = 4.00\ntotal 5.88\n" +
				"parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nreturned 0.5 kg APPLE 0.75\n" +
				"APPLE 8 kg\n  MAIN 5.25 kg\n  SOUTH 2.75 kg\nPEN 3\n  MAIN 3\n"},
		{"the errors of the kilo and the unit, and the order of the errors of receive",
			"product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\n" +
				"product APPLE \"Red apple\" 1.60\nproduct PEN \"Blue pen\" 2.00 kg\nproduct APPLE X 1.70 0%\n" +
				"product APPLE \"Red apple\" 1.70 kg\nreceive PEN 2.5\nreceive PEN 2.5 SOUTH\nreceive APPLE 0.125\nstock\n",
			"error: APPLE is sold by the kilo\nerror: PEN is sold by the unit\nerror: APPLE is sold by the kilo\n" +
				"error: PEN is sold by the unit\nerror: no warehouse SOUTH\n" +
				"APPLE 0.125 kg\nPEN 0\n"},
		{"bulk QTY may have decimals; the price of the largest one reached; a unit product cannot be bulked by a part",
			"product APPLE \"Red apple\" 2.00 kg\nproduct PEN \"Blue pen\" 2.00\nbulk APPLE 2.5 1.50\nbulk APPLE 2.5 1.40\n" +
				"bulk PEN 2.5 1.00\nreceive APPLE 10\norder A\nadd 1 APPLE 2.4\nshow 1\nadd 1 APPLE 0.1\nshow 1\n",
			"error: PEN is sold by the unit\norder 1\n" +
				"order 1 A: draft\n  2.4 kg x APPLE Red apple 2.00 = 4.80\ntotal 4.80\n" +
				"order 1 A: draft\n  2.5 kg x APPLE Red apple 1.40 = 3.50\ntotal 3.50\n"},
		{"a unit product takes whole quantities, the kilo ones take the decimals as they are",
			"product PEN \"Blue pen\" 2.00\nreceive PEN 2.5\nreceive PEN 0.5 kg\nreceive PEN 1\nstock\n",
			"error: PEN is sold by the unit\nerror: bad command\nPEN 1\n"},
		{"the rounding of a line, a half up",
			"product APPLE \"Red apple\" 1.50 kg\nreceive APPLE 5\norder A\nadd 1 APPLE 1.25\nshow 1\n",
			"order 1\norder 1 A: draft\n  1.25 kg x APPLE Red apple 1.50 = 1.88\ntotal 1.88\n"},
		{"a large quantity is written in full",
			"product APPLE \"Red apple\" 1.00 kg\nreceive APPLE 999999.999\nstock\n",
			"APPLE 999999.999 kg\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Quantities: one to six digits, a point and one to three decimals, above 0; and no more than that.
func TestQuantityForms(t *testing.T) {
	for _, line := range []string{
		"receive APPLE 0.1234", "receive APPLE .5", "receive APPLE 1.", "receive APPLE 0", "receive APPLE 0.000",
		"receive APPLE 00.5", "receive APPLE 1234567.5", "receive APPLE 1,5", "receive APPLE \"1.5\"",
		"receive APPLE 1.5.5", "receive APPLE 0.5 kg", "add 1 APPLE 0.0", "move APPLE 0.5 MAIN",
		"bulk APPLE 0.00 1.00", "return 1 APPLE 1.5555", "return 1 APPLE 0", "add 1 APPLE 1.", "add 1 APPLE -1",
	} {
		if got := answers(t, line+"\n"); got != "error: bad command\n" {
			t.Errorf("%q: got %q", line, got)
		}
	}
	if got := answers(t, "product A \"X\" 1.00 kg\nreceive A 0.5\nreceive A 0.125\nreceive A 6\nreceive A 1.050\nstock\n"); got != "A 7.675 kg\n" {
		t.Errorf("got %q", got)
	}
}

// A product by the kilo: given again, its price per kilo, name and tax are changed, as for a unit product, and its tax
// is 0% when the line gives none. What it is sold by stays.
func TestKiloProductGivenAgain(t *testing.T) {
	got := answers(t, "product A \"X\" 1.00 10% kg\nreceive A 1\norder B\nadd 1 A 0.5\nproduct A \"Y\" 2.00 kg\nshow 1\n")
	want := "order 1\norder 1 B: draft\n  0.5 kg x A Y 2.00 = 1.00\ntotal 1.00\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
