package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScripts(t *testing.T) {
	scripts, err := filepath.Glob("tests/*.txt")
	if err != nil || len(scripts) == 0 {
		t.Fatalf("there are no scripts: %v", err)
	}
	for _, path := range scripts {
		t.Run(filepath.Base(path), func(t *testing.T) {
			script, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer script.Close()
			want, err := os.ReadFile(strings.TrimSuffix(path, ".txt") + ".out")
			if err != nil {
				t.Fatal(err)
			}
			var got strings.Builder
			if err := run(nil, script, &got); err != nil {
				t.Fatal(err)
			}
			if got.String() != string(want) {
				t.Errorf("it writes:\n%s\nwant:\n%s", got.String(), want)
			}
		})
	}
}
