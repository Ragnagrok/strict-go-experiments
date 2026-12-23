package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// check runs go vet with the rules on a module, and gives what they say in
// each line, as "core/nil.go:12".
func check(t *testing.T, dir string) map[string][]string {
	t.Helper()
	tool := filepath.Join(t.TempDir(), "strict")
	if out, err := exec.Command("go", "build", "-o", tool, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%s does not compile: %v\n%s", dir, err, out)
	}
	cmd := exec.Command("go", "vet", "-vettool="+tool, "./...")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	_ = cmd.Run() // it fails when there is something to say
	said := map[string][]string{}
	line := regexp.MustCompile(`^(?:vet: )?(?:\./)?(\S+\.go):(\d+):\d+: (\[.*)$`)
	for _, l := range strings.Split(out.String(), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		m := line.FindStringSubmatch(l)
		if m == nil {
			t.Fatalf("not a message of a rule: %s", l)
		}
		said[m[1]+":"+m[2]] = append(said[m[1]+":"+m[2]], m[3])
	}
	return said
}

// Every line with // want "[rule] words" says that, and no other says anything.
func TestBad(t *testing.T) {
	said := check(t, "testdata/bad")
	quoted := regexp.MustCompile(`"[^"]*"`)
	files, _ := filepath.Glob("testdata/bad/*/*.go")
	total := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name, _ := filepath.Rel("testdata/bad", f)
		for i, l := range strings.Split(string(src), "\n") {
			at := name + ":" + strconv.Itoa(i+1)
			_, want, _ := strings.Cut(l, "// want ")
			words := quoted.FindAllString(want, -1)
			total += len(words)
			for _, w := range words {
				if !strings.Contains(strings.Join(said[at], "\n"), strings.Trim(w, `"`)) {
					t.Errorf("%s: wants %s, says %q", at, w, said[at])
				}
			}
			if len(said[at]) > len(words) {
				t.Errorf("%s: wants %d messages, says %q", at, len(words), said[at])
			}
		}
	}
	t.Logf("%d mistakes", total)
}

func TestGood(t *testing.T) {
	for at, m := range check(t, "testdata/good") {
		t.Errorf("%s: %q", at, m)
	}
}

// What README.md says that the rules do not see: a rule that comes to see one
// makes this fail, and then it is not a hole any more.
func TestHoles(t *testing.T) {
	for at, m := range check(t, "testdata/holes") {
		t.Errorf("%s: %q", at, m)
	}
	exe := filepath.Join(t.TempDir(), "holes")
	build := exec.Command("go", "build", "-o", exe, ".")
	build.Dir = "testdata/holes"
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for name, want := range map[string]string{
		"foreign": "nil pointer", "decoded": "nil pointer", "capacity": "nil pointer",
		"index": "out of range", "division": "divide by zero", "alias": "divide by zero",
	} {
		out, err := exec.Command(exe, name).CombinedOutput()
		if err == nil || !strings.Contains(string(out), want) {
			t.Errorf("%s: wants a panic of %s, gives %s", name, want, out)
		}
	}
}

func TestExample(t *testing.T) {
	for at, m := range check(t, "examples/shop1") {
		t.Errorf("%s: %q", at, m)
	}
}
