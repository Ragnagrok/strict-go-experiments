package shop

import "testing"

// The tax of each line is the percent of its net, rounded; the tax of a rate is the sum of those of its lines.
func TestTaxIsPerLine(t *testing.T) {
	got := answers(t, "product Q \"Gum\" 0.05 10%\nproduct R \"Mint\" 0.05 10%\norder A\nadd 1 Q 1\nadd 1 R 1\nshow 1\n")
	want := "order 1\norder 1 A: draft\n  1 x Q Gum 0.05 = 0.05\n  1 x R Mint 0.05 = 0.05\nnet 0.10\ntax 10% 0.02\ntotal 0.12\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
