package shop

import "testing"

func TestByTheKilo(t *testing.T) {
	const fruit = "product APPLE \"Red apple\" 1.50 kg\nproduct PEN \"Blue pen\" 2.00\n"
	const setup = fruit + "receive APPLE 10\nreceive PEN 5\norder \"Ana Paz\"\nadd 1 APPLE 1.250\nadd 1 PEN 2.0\n"
	for _, c := range []struct{ name, input, want string }{
		{"the example", setup + "place 1\nship 1\nreturn 1 APPLE 0.5\nshow 1\nstock\n", `order 1
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
refund 0.75
order 1 Ana Paz: shipped
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
total 5.88
parcel 1 from MAIN: 1.25 kg APPLE, 2 PEN
returned 0.5 kg APPLE 0.75
APPLE 9.25 kg
PEN 3
`},
		{"stock", fruit + "stock\nwarehouse SOUTH\nreceive APPLE 6\nreceive APPLE 2.75 SOUTH\norder Bo\nadd 1 APPLE 2\nplace 1\nstock\n",
			"APPLE 0 kg\nPEN 0\norder 1\nAPPLE 8.75 kg (2 kg reserved)\n  MAIN 6 kg (2 kg reserved)\n  SOUTH 2.75 kg\nPEN 0\n"},
		{"split and moved", fruit + "warehouse SOUTH\nreceive APPLE 0.4\nreceive APPLE 1\nmove APPLE 0.875 MAIN SOUTH\norder Bo\nadd 1 APPLE 1.2\nplace 1\nship 1\n",
			"order 1\nparcel 1 from MAIN: 0.525 kg APPLE\nparcel 2 from SOUTH: 0.675 kg APPLE\n"},
		{"refunds add up to all", setup + "place 1\nship 1\nreturn 1 APPLE 0.4\nreturn 1 APPLE 0.4\nreturn 1 APPLE 0.451\nreturn 1 APPLE 0.45\n",
			"order 1\nparcel 1 from MAIN: 1.25 kg APPLE, 2 PEN\nrefund 0.60\nrefund 0.60\nerror: not enough APPLE was sent\nrefund 0.68\n"},
		{"a tax and a bulk price", "product A a 3.00 10% kg\nbulk A 1.5 1.01\norder Bo\nadd 1 A 1.499\norders\nadd 1 A 0.001\nshow 1\n",
			"order 1\n1 Bo draft 4.95\norder 1 Bo: draft\n  1.5 kg x A a 1.01 = 1.52\nnet 1.52\ntax 10% 0.15\ntotal 1.67\n"},
		{"too little to cost", "product A a 0.01 kg\norder Bo\nadd 1 A 0.499\norders\nadd 1 A 0.001\norders\n",
			"order 1\n1 Bo draft 0.00\n1 Bo draft 0.01\n"},
		{"very much", "product A a 9999999.99 kg\norder Bo\nadd 1 A 999999.999\norders\n", "order 1\n1 Bo draft 9999999980000.00\n"},
		{"a product again", setup + "product APPLE a 1.00\nproduct PEN p 1.00 5% kg\nproduct APPLE a 1.00 kg\nproduct PEN p 1.00\nshow 1\n",
			"order 1\nerror: APPLE is sold by the kilo\nerror: PEN is sold by the unit\norder 1 Ana Paz: draft\n" +
				"  1.25 kg x APPLE a 1.00 = 1.25\n  2 x PEN p 1.00 = 2.00\ntotal 3.25\n"},
		{"errors of what is sold by the unit", fruit + `bulk X 1.5 1.00
bulk PEN 1.5 1.00
receive X 1.5
receive PEN 1.5 W
receive PEN 1.5
move PEN 1.5 MAIN W
move PEN 1.5 MAIN MAIN
receive PEN 1
order Bo
add 7 PEN 1.5
add 1 X 1.5
add 1 PEN 1
return 1 PEN 1.5
place 1
add 1 PEN 1.5
ship 1
return 7 PEN 1.5
return 1 PEN 1.5 W
return 1 APPLE 1.5
return 1 PEN 1.5
return 1 PEN 2
`, `error: no product X
error: PEN is sold by the unit
error: no product X
error: no warehouse W
error: PEN is sold by the unit
error: no warehouse W
error: PEN is sold by the unit
order 1
error: no order 7
error: no product X
error: order 1 is draft
error: PEN is sold by the unit
parcel 1 from MAIN: 1 PEN
error: no order 7
error: no warehouse W
error: order 1 has no APPLE
error: PEN is sold by the unit
error: not enough PEN was sent
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestWritesQuantities(t *testing.T) {
	for q, want := range map[Quantity]string{0: "0", 1: "0.001", 125: "0.125", 500: "0.5", 1000: "1", 10_000: "10", 100_050: "100.05"} {
		if got := q.String(); got != want {
			t.Errorf("%d: %s, want %s", int(q), got, want)
		}
	}
}
