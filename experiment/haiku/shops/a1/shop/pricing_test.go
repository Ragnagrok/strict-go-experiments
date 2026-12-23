package shop

import "testing"

func TestRoundPercent(t *testing.T) {
	for _, c := range []struct {
		m    Money
		pct  int
		want Money
	}{
		{5, 50, 3}, {4, 50, 2}, {50, 1, 1}, {1, 1, 0}, {150, 10, 15}, {200, 10, 20},
		{180, 21, 38}, {1350, 10, 135}, {123, 100, 123}, {0, 100, 0},
	} {
		if got := roundPercent(c.m, c.pct); got != c.want {
			t.Errorf("roundPercent(%d, %d%%) = %d; want %d", c.m, c.pct, got, c.want)
		}
	}
}

// The bill of the example in CHANGES.md, with its numbers.
func TestBillOfTheExample(t *testing.T) {
	s := New()
	for _, p := range []struct {
		sku, name string
		price     Money
		tax       int
	}{{"APPLE", "Red apple", 150, 10}, {"PEN", "Blue pen", 200, 21}} {
		if err := s.defineProduct(p.sku, p.name, p.price, p.tax, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.defineBulk("APPLE", 12000, 125); err != nil {
		t.Fatal(err)
	}
	if err := s.defineCode("SPRING", 10, 0, nil); err != nil {
		t.Fatal(err)
	}
	o := &order{customer: "Ana Paz", code: "SPRING", lines: []*line{{sku: "APPLE", qty: 12000}, {sku: "PEN", qty: 1000}}}
	b := s.billOf(o)
	if b.discount != 170 || b.net != 1530 || b.total != 1703 {
		t.Errorf("discount %d, net %d, total %d; want 170, 1530, 1703", b.discount, b.net, b.total)
	}
	want := []tax{{10, 135}, {21, 38}}
	if len(b.taxes) != len(want) || b.taxes[0] != want[0] || b.taxes[1] != want[1] {
		t.Errorf("taxes %v; want %v", b.taxes, want)
	}
}

// Each line's tax is rounded on its own: two lines of 0.05 at 10% are 0.01 each, 0.02 in all.
func TestTaxIsRoundedForEachLine(t *testing.T) {
	got := answers(t, "product X x 0.05 10%\nproduct Y y 0.05 10%\nreceive X 1\nreceive Y 1\norder C\nadd 1 X 1\nadd 1 Y 1\nshow 1\n")
	want := "order 1\norder 1 C: draft\n  1 x X x 0.05 = 0.05\n  1 x Y y 0.05 = 0.05\nnet 0.10\ntax 10% 0.02\ntotal 0.12\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
