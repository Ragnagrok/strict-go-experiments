package batch

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// write leaves a script in a directory, and gives its path.
func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	a := write(t, dir, "a.txt", "# a comment\n\nhello\nstock\n  bye")
	b := write(t, dir, "b.txt", "order Ana\nplace 7\n")
	missing := filepath.Join(dir, "no.txt")

	got := Run([]string{a, missing, b}).Lines()
	want := []string{
		a + ": 3 commands, 2 errors",
		missing + ": cannot be read",
		b + ": 2 commands, 1 errors",
		"2 bad command",
		"1 no order 7",
		"total 5 commands, 3 errors",
	}
	if !slices.Equal(got, want) {
		t.Errorf("it gives %q; want %q", got, want)
	}
}

func TestRunManyScripts(t *testing.T) {
	const files = 50
	dir := t.TempDir()
	var paths, want []string
	for i := range files {
		// Each has a shop of its own: the order is always the first.
		path := write(t, dir, fmt.Sprintf("%d.txt", i), "order Ana\nplace 1\nplace 2\nadd 1 PEN 1\nplace 1\n")
		paths = append(paths, path)
		want = append(want, path+": 5 commands, 4 errors")
	}
	want = append(want, "100 order 1 is empty", "50 no order 2", "50 no product PEN", "total 250 commands, 200 errors")
	if got := Run(paths).Lines(); !slices.Equal(got, want) {
		t.Errorf("it gives %q; want %q", got, want)
	}
}
