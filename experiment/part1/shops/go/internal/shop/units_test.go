package shop

import "testing"

func TestMoneyString(t *testing.T) {
	for m, want := range map[Money]string{0: "0.00", 5: "0.05", 120000: "1200.00", -205: "-2.05"} {
		if got := m.String(); got != want {
			t.Errorf("Money(%d) = %q, want %q", int64(m), got, want)
		}
	}
}

func TestQtyString(t *testing.T) {
	for q, want := range map[Qty]string{0: "0", 3000: "3", 2500: "2.5", 125: "0.125", 10010: "10.01"} {
		if got := q.String(); got != want {
			t.Errorf("Qty(%d) = %q, want %q", int64(q), got, want)
		}
	}
}

func TestMulDiv(t *testing.T) {
	tests := []struct{ a, b, c, want int64 }{
		{0, 5, 3, 0},
		{1, 1, 2, 1},   // a half goes up
		{1, 49, 99, 0}, // just under a half, with an odd divisor
		{1, 50, 99, 1}, // just over it
		{149, 1, 100, 1},
		{150, 1, 100, 2},
		{1e18, 1e9, 1e9, 1e18}, // the product does not fit in 64 bits
	}
	for _, tt := range tests {
		if got := mulDiv(tt.a, tt.b, tt.c); got != tt.want {
			t.Errorf("mulDiv(%d, %d, %d) = %d, want %d", tt.a, tt.b, tt.c, got, tt.want)
		}
	}
}
