package batch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, files ...string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(files, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, "a.txt", "# nothing\n\nhello\norder Ana\nshow 7\n")
	write(t, "b.txt", "hello\nshow 1") // order 1 is of the other shop
	write(t, "empty.txt", "")
	if err := os.Mkdir("dir", 0o700); err != nil {
		t.Fatal(err)
	}

	got := run(t, "a.txt", "no.txt", "b.txt", "dir", "empty.txt", "b.txt")
	want := `a.txt: 3 commands, 2 errors
no.txt: cannot be read
b.txt: 2 commands, 2 errors
dir: cannot be read
empty.txt: 0 commands, 0 errors
b.txt: 2 commands, 2 errors
3 bad command
2 no order 1
1 no order 7
total 7 commands, 6 errors
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunManyFiles(t *testing.T) {
	dir := t.TempDir()
	const files, commands = 40, 200
	var names []string
	var want strings.Builder
	for i := range files {
		name := filepath.Join(dir, fmt.Sprint(i))
		write(t, name, strings.Repeat("show 1\nhello\n", commands/2))
		names = append(names, name)
		fmt.Fprintf(&want, "%s: %d commands, %d errors\n", name, commands, commands)
	}
	const half = files * commands / 2
	fmt.Fprintf(&want, "%d bad command\n%d no order 1\n", half, half)
	fmt.Fprintf(&want, "total %d commands, %d errors\n", 2*half, 2*half)

	if got := run(t, names...); got != want.String() {
		t.Errorf("got:\n%s\nwant:\n%s", got, want.String())
	}
}
