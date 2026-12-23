package script

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The files of testdata are scripts in which each command is followed by what
// it has to answer, in lines that start with "> ".
func TestTranscripts(t *testing.T) {
	files, err := filepath.Glob("testdata/*.txt")
	if err != nil || len(files) == 0 {
		t.Fatalf("no transcripts (%v)", err)
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".txt"), func(t *testing.T) {
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			checkTranscript(t, string(text))
		})
	}
}

type step struct {
	line    int
	command string
	want    []string
}

func checkTranscript(t *testing.T, text string) {
	t.Helper()
	var steps []step
	var commands strings.Builder
	for i, line := range strings.Split(text, "\n") {
		if answer, ok := strings.CutPrefix(line, "> "); ok {
			last := &steps[len(steps)-1]
			last.want = append(last.want, answer)
			continue
		}
		commands.WriteString(line + "\n")
		if !isNothing(line) {
			steps = append(steps, step{line: i + 1, command: line})
		}
	}

	done := 0
	err := Run(strings.NewReader(commands.String()), func(got []string, err error) error {
		if err != nil {
			got = []string{"error: " + err.Error()}
		}
		s := steps[done]
		done++
		if !slices.Equal(got, s.want) {
			t.Errorf("line %d: %s\n got: %s\nwant: %s", s.line, s.command,
				strings.Join(got, "\n      "), strings.Join(s.want, "\n      "))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if done != len(steps) {
		t.Errorf("ran %d commands, want %d", done, len(steps))
	}
}

func TestPrint(t *testing.T) {
	tests := []struct{ name, script, want string }{
		{"empty", "", ""},
		{"nothing to say", "\n# x\nstock\n", ""},
		{"no newline at the end", "order Ana\norder Bo", "order 1\norder 2\n"},
		{"error", "show 1\nx", "error: no order 1\nerror: bad command\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := Print(strings.NewReader(tt.script), &out); err != nil {
				t.Fatal(err)
			}
			if out.String() != tt.want {
				t.Errorf("got %q, want %q", out.String(), tt.want)
			}
		})
	}
}
