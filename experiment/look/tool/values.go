package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

//go:embed rec/rec.go.txt
var recorder string

type call struct {
	Func, Shape      string
	In, Out, Changed []string
	More             int
}

// record runs the tests of the program with each function noting its calls, and gives them by function. What is kept is by the text of the program, in .look.
func (p *program) record() (map[string][]call, string) {
	if len(p.broken) > 0 {
		return nil, "(no values: it does not compile)"
	}
	hash := sha256.New()
	filepath.WalkDir(p.root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() && path != p.root && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if !d.IsDir() && !strings.HasSuffix(path, ".bin") {
			b, _ := os.ReadFile(path)
			fmt.Fprintln(hash, path, len(b))
			hash.Write(b)
		}
		return nil
	})
	dir := filepath.Join(p.root, ".look")
	kept := filepath.Join(dir, hex.EncodeToString(hash.Sum(nil))[:16])
	note := ""
	if _, err := os.Stat(kept); err != nil {
		if note, err = p.run(dir, kept); err != nil {
			return nil, err.Error()
		}
	}
	all := map[string][]call{}
	f, err := os.Open(kept)
	if err != nil {
		return nil, err.Error()
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		var c call
		if json.Unmarshal(lines.Bytes(), &c) == nil && !slices.ContainsFunc(all[c.Func], func(o call) bool { return o.Shape == c.Shape }) {
			all[c.Func] = append(all[c.Func], c)
		}
	}
	return all, note
}

func (p *program) run(dir, kept string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	work, err := os.MkdirTemp(dir, "run")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	out := filepath.Join(work, "calls")
	replace := map[string]string{}
	add := func(real, text string) error {
		f := filepath.Join(work, fmt.Sprintf("%d.go", len(replace)))
		replace[real] = f
		return os.WriteFile(f, []byte(text), 0o644)
	}
	if err := add(filepath.Join(p.root, "lookrec", "rec.go"), strings.NewReplacer("LOOKFILE", out, "LOOKMODULE", p.module).Replace(recorder)); err != nil {
		return "", err
	}
	for path, f := range p.files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		if err := add(path, p.noting(path, f)); err != nil {
			return "", err
		}
	}
	b, _ := json.Marshal(map[string]any{"Replace": replace})
	overlay := filepath.Join(work, "overlay.json")
	if err := os.WriteFile(overlay, b, 0o644); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "-vet=off", "-timeout=40s", "-overlay", overlay, "./...")
	cmd.Dir, cmd.WaitDelay = p.root, time.Second
	said, failed := cmd.CombinedOutput()
	if _, err := os.Stat(out); err != nil {
		return "", fmt.Errorf("no values: the program or its tests do not build, or no test runs it\n%s", cut(string(bytes.TrimSpace(said)), 600))
	}
	note := ""
	if failed != nil {
		note = "(some test fails now, so some of these may be wrong)"
	}
	return note, os.Rename(out, kept)
}

// noting is the text of a file with a note at the start of each function, in the same lines.
func (p *program) noting(path string, f *ast.File) string {
	src := p.text[path]
	type edit struct {
		from, to int
		text     string
	}
	var edits []edit
	at := func(pos token.Pos) int { return p.fset.Position(pos).Offset }
	put := func(pos token.Pos, s string) { edits = append(edits, edit{at(pos), at(pos), s}) }
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil || fn.Name.Name == "main" || fn.Name.Name == "init" || fn.Name.Name == "_" {
			continue
		}
		var in, out []string
		for _, l := range []*ast.FieldList{fn.Recv, fn.Type.Params} {
			if l != nil {
				for _, x := range l.List {
					for _, n := range x.Names {
						if n.Name != "_" {
							in = append(in, n.Name)
						}
					}
				}
			}
		}
		if r := fn.Type.Results; r != nil {
			for _, x := range r.List {
				for _, n := range x.Names {
					name := n.Name
					if name == "_" {
						name = fmt.Sprintf("look_r%d", len(out))
						edits = append(edits, edit{at(n.Pos()), at(n.End()), name})
					}
					out = append(out, name)
				}
				if len(x.Names) == 0 {
					name := fmt.Sprintf("look_r%d", len(out))
					out = append(out, name)
					open := ""
					if !r.Opening.IsValid() {
						open = "("
						put(x.End(), ")")
					}
					put(x.Pos(), open+name+" ")
				}
			}
		}
		if len(in)+len(out) == 0 {
			continue
		}
		names := make([]string, len(in))
		for i, n := range in {
			names[i] = fmt.Sprintf("%q", n)
		}
		put(fn.Body.Lbrace+1, fmt.Sprintf(" defer lookrec.In(%q, []string{%s}, []any{%s})(func() []any { return []any{%s} }); ",
			p.key(fn), strings.Join(names, ", "), strings.Join(in, ", "), strings.Join(out, ", ")))
	}
	if len(edits) == 0 {
		return src
	}
	put(f.Name.End(), fmt.Sprintf("; import lookrec %q", p.module+"/lookrec"))
	slices.SortStableFunc(edits, func(a, b edit) int { return a.from - b.from })
	var s strings.Builder
	last := 0
	for _, e := range edits {
		s.WriteString(src[last:e.from] + e.text)
		last = e.to
	}
	return s.String() + src[last:]
}
