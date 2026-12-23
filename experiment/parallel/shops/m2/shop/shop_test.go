package shop

import (
	"strings"
	"testing"
)

// answers is what a new shop writes for a script.
func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSaysNothing(t *testing.T) {
	if got := answers(t, ""); got != "" {
		t.Errorf("says %q", got)
	}
}
