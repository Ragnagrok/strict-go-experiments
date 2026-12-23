package amount

import "testing"

func TestParseMoney(t *testing.T) {
	good := map[string]Money{"1.50": 150, "0.05": 5, "0.00": 0, "1200.00": 120000, "9999999.99": 999999999}
	for text, want := range good {
		if got, ok := ParseMoney(text); !ok || got != want {
			t.Errorf("ParseMoney(%q) = %d, %t; want %d", text, got, ok, want)
		}
	}
	for _, text := range []string{"", "1", "1.5", "01.50", "00.50", ".50", "-1.00", "1.500", "12345678.00", "1.50\n"} {
		if got, ok := ParseMoney(text); ok {
			t.Errorf("ParseMoney(%q) = %d; want it to be bad", text, got)
		}
	}
}

func TestParsePercent(t *testing.T) {
	good := map[string]Percent{"0%": 0, "5%": 5, "21%": 21, "100%": 100}
	for text, want := range good {
		if got, ok := ParsePercent(text); !ok || got != want {
			t.Errorf("ParsePercent(%q) = %d, %t; want %d", text, got, ok, want)
		}
	}
	for _, text := range []string{"", "%", "10", "05%", "00%", "101%", "1.5%"} {
		if got, ok := ParsePercent(text); ok {
			t.Errorf("ParsePercent(%q) = %d; want it to be bad", text, got)
		}
	}
}

func TestQuantity(t *testing.T) {
	good := map[string]string{
		"3": "3", "2.5": "2.5", "0.125": "0.125", "1.50": "1.5", "4.000": "4", "0.050": "0.05", "999999.999": "999999.999",
	}
	for text, want := range good {
		if got, ok := ParseQuantity(text); !ok || got.String() != want {
			t.Errorf("ParseQuantity(%q) = %s, %t; want %s", text, got, ok, want)
		}
	}
	for _, text := range []string{"", "0", "0.0", "0.000", "01", "00.5", "1.", ".5", "1.2345", "1000000", "-1"} {
		if got, ok := ParseQuantity(text); ok {
			t.Errorf("ParseQuantity(%q) = %s; want it to be bad", text, got)
		}
	}
}

func TestMoneyString(t *testing.T) {
	for m, want := range map[Money]string{0: "0.00", 5: "0.05", 150: "1.50", -205: "-2.05"} {
		if got := m.String(); got != want {
			t.Errorf("Money(%d) = %s; want %s", int64(m), got, want)
		}
	}
}

func TestRounding(t *testing.T) {
	tests := []struct {
		name      string
		got, want Money
	}{
		{"a half goes up", Money(150).Times(1250), 188},
		{"less than a half goes down", Money(149).Times(1250), 186},
		{"percent, a half up", Percent(50).Of(1), 1},
		{"percent, down", Percent(49).Of(1), 0},
		{"a third", Money(100).Share(1000, 3000), 33},
		{"two thirds", Money(100).Share(2000, 3000), 67},
		{"a product of more than 64 bits", Money(999999000000000).Share(999999999, 999999999), 999999000000000},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: %d; want %d", tt.name, tt.got, tt.want)
		}
	}
}
