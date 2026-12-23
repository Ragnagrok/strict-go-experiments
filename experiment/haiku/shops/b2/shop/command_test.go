package shop

import (
	"fmt"
	"testing"
)

func TestWords(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"", "[]"},
		{"   ", "[]"},
		{`a  b `, "[{text:a quoted:false} {text:b quoted:false}]"},
		{`"Blue pen" x`, "[{text:Blue pen quoted:true} {text:x quoted:false}]"},
		{`"a"`, "[{text:a quoted:true}]"},
		{`"  "`, "[{text:   quoted:true}]"},
		{`"a b"c`, "bad"},
		{`a"b`, "bad"},
		{`"a`, "bad"},
		{`""`, "bad"},
		{`"a""b"`, "bad"},
	} {
		ws, ok := words(c.line)
		got := "bad"
		if ok {
			got = fmt.Sprintf("%+v", ws)
		}
		if got != c.want {
			t.Errorf("words(%q) = %s, want %s", c.line, got, c.want)
		}
	}
}

func TestAmounts(t *testing.T) {
	for _, c := range []struct {
		text string
		want int
		ok   bool
	}{
		{"1.50", 150, true},
		{"0.05", 5, true},
		{"0.50", 50, true},
		{"1200.00", 120000, true},
		{"9999999.99", 999999999, true},
		{"0.00", 0, true},
		{"1.5", 0, false},
		{"01.00", 0, false},
		{"10000000.00", 0, false},
		{"1.234", 0, false},
		{".50", 0, false},
	} {
		got, ok := plainAmount(word{text: c.text, quoted: false})
		if got != c.want || ok != c.ok {
			t.Errorf("plainAmount(%q) = %d, %v; want %d, %v", c.text, got, ok, c.want, c.ok)
		}
	}
}

func TestSKUs(t *testing.T) {
	for _, c := range []struct {
		text string
		ok   bool
	}{
		{"APPLE", true},
		{"T-SHIRT2", true},
		{"apple", false},
		{"-A", false},
		{"A_B", false},
		{"2A", false},
	} {
		if _, ok := plainSKU(word{text: c.text, quoted: false}); ok != c.ok {
			t.Errorf("plainSKU(%q) = %v, want %v", c.text, ok, c.ok)
		}
	}
}

func TestPercents(t *testing.T) {
	for _, c := range []struct {
		text string
		want int
		ok   bool
	}{
		{"0%", 0, true},
		{"10%", 10, true},
		{"100%", 100, true},
		{"101%", 0, false},
		{"010%", 0, false},
		{"%", 0, false},
		{"10", 0, false},
		{"1.5%", 0, false},
	} {
		got, ok := plainPercent(word{text: c.text, quoted: false})
		if got != c.want || ok != c.ok {
			t.Errorf("plainPercent(%q) = %d, %v; want %d, %v", c.text, got, ok, c.want, c.ok)
		}
	}
}

func TestOffs(t *testing.T) {
	for _, c := range []struct {
		text string
		want Off
		ok   bool
	}{
		{"10%", Off{Percent: true, Value: 10}, true},
		{"100%", Off{Percent: true, Value: 100}, true},
		{"0%", Off{Percent: true, Value: 0}, false},
		{"1.50", Off{Percent: false, Value: 150}, true},
		{"0.00", Off{Percent: false, Value: 0}, false},
		{"1.5", Off{Percent: false, Value: 0}, false},
	} {
		got, ok := plainOff(word{text: c.text, quoted: false})
		if got != c.want || ok != c.ok {
			t.Errorf("plainOff(%q) = %+v, %v; want %+v, %v", c.text, got, ok, c.want, c.ok)
		}
	}
}
