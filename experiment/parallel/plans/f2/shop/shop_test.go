package shop

import (
	"strings"
	"testing"
)

func TestSaysNothing(t *testing.T) {
	var out strings.Builder
	if err := Run(strings.NewReader(""), &out); err != nil || out.String() != "" {
		t.Errorf("says %q, %v", out.String(), err)
	}
}
