package script

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Each script of tests/ has next to it what it has to write.
func TestScripts(t *testing.T) {
	files, err := filepath.Glob("../../tests/*.txt")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts (%v)", err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(file, ".txt")
		t.Run(filepath.Base(name), func(t *testing.T) {
			script, err := os.Open(file)
			if err != nil {
				t.Fatal(err)
			}
			defer script.Close()
			want, err := os.ReadFile(name + ".out")
			if err != nil {
				t.Fatal(err)
			}
			var got strings.Builder
			if err := Print(script, &got); err != nil {
				t.Fatal(err)
			}
			if got.String() != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got.String(), want)
			}
		})
	}
}
