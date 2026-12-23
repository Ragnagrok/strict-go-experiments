package shop

import "testing"

func TestAmounts(t *testing.T) {
	for in, want := range map[string]Money{
		"0.05": 5, "0.50": 50, "0.00": 0, "1200.00": 120000, "1234567.99": 123456799,
	} {
		if got, ok := ParseAmount(in); !ok || got != want {
			t.Errorf("ParseAmount(%q) = %d, %v; want %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "1", "1.5", "1.505", "00.10", "01.00", "12345678.00", "-1.00", "1,00", " 1.00", "1.00 "} {
		if got, ok := ParseAmount(in); ok {
			t.Errorf("ParseAmount(%q) = %d; want no amount", in, got)
		}
	}
}

func TestAmountText(t *testing.T) {
	for m, want := range map[Money]string{5: "0.05", 150: "1.50", 120000: "1200.00", 123456799: "1234567.99"} {
		if got := m.String(); got != want {
			t.Errorf("Money(%d).String() = %q; want %q", m, got, want)
		}
	}
}
