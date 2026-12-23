package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReadsItsInput(t *testing.T) {
	var out strings.Builder
	if err := run(nil, strings.NewReader("order Ana\n\nshow 1\nplace 1"), &out); err != nil {
		t.Fatal(err)
	}
	if want := "order 1\norder 1 Ana: draft\ntotal 0.00\nerror: order 1 is empty\n"; out.String() != want {
		t.Errorf("it writes %q; want %q", out.String(), want)
	}
}

func TestRunReadsFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no.txt")
	var out strings.Builder
	if err := run([]string{path}, strings.NewReader("stock now\n"), &out); err != nil {
		t.Fatal(err)
	}
	if want := path + ": cannot be read\ntotal 0 commands, 0 errors\n"; out.String() != want {
		t.Errorf("it writes %q; want %q", out.String(), want)
	}
}
