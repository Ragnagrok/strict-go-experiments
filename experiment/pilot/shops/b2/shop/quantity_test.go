package shop

import "testing"

func TestQuantities(t *testing.T) {
	for text, want := range map[string]string{"1": "1", "10": "10", "999999.999": "999999.999", "0.5": "0.5", "0.125": "0.125", "1.50": "1.5", "3.000": "3", "0.001": "0.001", "100.050": "100.05"} {
		if q, ok := readQuantity(text); !ok || q.String() != want {
			t.Errorf("%s is read as %s, %t", text, q, ok)
		}
	}
	for _, text := range []string{"", "0", "0.0", "0.000", "00.5", "01", "01.5", ".5", "1.", "1.0000", "1000000", "1000000.5", "-1", "+1", "1,5", "1.5.5", "1e3", "1.5kg"} {
		if q, ok := readQuantity(text); ok {
			t.Errorf("%q is read as %s", text, q)
		}
	}
}

// fruit is sold by the kilo, and PEN by the unit.
const fruit = "product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\nwarehouse SOUTH\n"

func TestByTheKilo(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example", fruit + `receive APPLE 7.25
receive APPLE 2.750 SOUTH
receive PEN 2.0
order "Ana Paz"
order Bo
add 1 APPLE 1.25
add 1 PEN 2
add 2 APPLE 1.5
add 2 APPLE 0.50
place 1
place 2
ship 1
show 1
return 1 APPLE 0.5
show 1
stock
`, `order 1
order 2
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg (2 kg reserved)
  MAIN 6.5 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 0
`},
		{"there is none", "product A a 1.00 kg\nstock\n", "A 0 kg\n"},
		{"it stays as it was sold", fruit + "product APPLE x 9.00\nproduct APPLE x 9.00 5%\nproduct PEN x 9.00 kg\nproduct PEN x 9.00 5% kg\nproduct APPLE New 2.00 10% kg\norder Bo\nadd 1 APPLE 0.5\nadd 1 PEN 1\nshow 1\n",
			"error: APPLE is sold by the kilo\nerror: APPLE is sold by the kilo\nerror: PEN is sold by the unit\nerror: PEN is sold by the unit\norder 1\n" +
				"order 1 Bo: draft\n  0.5 kg x APPLE New 2.00 = 1.00\n  1 x PEN Blue pen 2.00 = 2.00\nnet 3.00\ntax 10% 0.10\ntotal 3.10\n"},
		{"bulk prices", fruit + "bulk APPLE 2.5 1.00\nbulk APPLE 0.5 1.20\norder Bo\nadd 1 APPLE 0.499\norders\nadd 1 APPLE 0.001\norders\nadd 1 APPLE 1.999\norders\nadd 1 APPLE 0.001\norders\n",
			"order 1\n1 Bo draft 0.75\n1 Bo draft 0.60\n1 Bo draft 3.00\n1 Bo draft 2.50\n"},
		{"in parts, and cancelled", fruit + "receive APPLE 0.5\nreceive APPLE 0.75 SOUTH\norder Bo\nadd 1 APPLE 1.125\nplace 1\nship 1 SOUTH\ncancel 1\nshow 1\nstock\n",
			"order 1\nparcel 1 from SOUTH: 0.625 kg APPLE\norder 1 Bo: shipped\n  0.625 kg x APPLE Red apple 1.50 = 0.94\ntotal 0.94\nparcel 1 from SOUTH: 0.625 kg APPLE\n" +
				"APPLE 0.625 kg\n  MAIN 0.5 kg\n  SOUTH 0.125 kg\nPEN 0\n"},
		{"where the error of what is not whole goes", fruit + "receive X 1.5\nreceive PEN 1.5 N\nreceive PEN 1.5\nbulk X 1.5 1.00\nbulk PEN 1.5 1.00\n" +
			"move PEN 1.5 N SOUTH\nmove PEN 1.5 MAIN N\nmove PEN 1.5 MAIN SOUTH\nadd 1 PEN 1.5\norder Bo\nadd 1 X 1.5\nadd 1 PEN 1.5\nreceive PEN 1\nadd 1 PEN 1\nplace 1\nadd 1 PEN 1.5\n" +
			"return 1 PEN 1.5 N\nreturn 1 PEN 1.5\nship 1\nreturn 1 APPLE 1.5\nreturn 1 PEN 1.5\nreturn 1 PEN 2\n",
			"error: no product X\nerror: no warehouse N\nerror: PEN is sold by the unit\nerror: no product X\nerror: PEN is sold by the unit\n" +
				"error: no warehouse N\nerror: no warehouse N\nerror: PEN is sold by the unit\nerror: no order 1\norder 1\nerror: no product X\nerror: PEN is sold by the unit\nerror: PEN is sold by the unit\n" +
				"error: no warehouse N\nerror: order 1 is placed\nparcel 1 from MAIN: 1 PEN\nerror: order 1 has no APPLE\nerror: PEN is sold by the unit\nerror: not enough PEN was sent\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
