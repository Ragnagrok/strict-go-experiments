// Command look tells, in one answer, what an agent needs to know of a function or a type of a Go program: its text, who uses it, what it uses, and what went in and
// out of it when the tests ran.
//
//	look                 the names of the program, by file
//	look Shop.Place ...  all about each
package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// values is "no" in the one that only navigates; it is set when it is built.
var values = "yes"

type decl struct {
	name, key string // Shop.Place, and with its package before
	kind      string
	path      string
	from, to  token.Pos // with what is said of it before
	head      string    // in one line
	fn        *ast.FuncDecl
	obj       string // where its name is
	pkg       *packages.Package
	methodsOf string
	isTest    bool
}

type use struct {
	at, in, line string
	key          string
	pos          token.Position
}

type program struct {
	root, module string
	fset         *token.FileSet
	files        map[string]*ast.File
	text         map[string]string
	decls        []*decl
	byObj        map[string]*decl
	uses         map[string][]use // by where the name is
	broken       []string
	keys         map[*ast.FuncDecl]string
}

// most is how much is told in one answer: a terminal of an agent cuts what is longer.
const most = 24000

var out strings.Builder

func main() {
	p, err := load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "look:", err)
		os.Exit(1)
	}
	if len(os.Args) == 1 {
		p.map_()
	} else {
		p.about(os.Args[1:])
	}
	fmt.Print(out.String())
}

func load() (*program, error) {
	cfg := &packages.Config{Tests: true, Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedModule | packages.NeedImports | packages.NeedDeps}
	all, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, err
	}
	p := &program{files: map[string]*ast.File{}, text: map[string]string{}, byObj: map[string]*decl{}, uses: map[string][]use{}, keys: map[*ast.FuncDecl]string{}, fset: cfg.Fset}
	// the one with its tests says more, so it goes first
	slices.SortStableFunc(all, func(a, b *packages.Package) int { return len(b.Syntax) - len(a.Syntax) })
	seen := map[string]bool{}
	for _, pkg := range all {
		if pkg.Module == nil || strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}
		p.root, p.module, p.fset = pkg.Module.Dir, pkg.Module.Path, pkg.Fset
		for _, e := range pkg.Errors {
			if m := e.Error(); !slices.Contains(p.broken, m) {
				p.broken = append(p.broken, m)
			}
		}
		for _, f := range pkg.Syntax {
			path := p.fset.Position(f.Pos()).Filename
			if seen[path] {
				continue
			}
			seen[path] = true
			b, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			p.files[path], p.text[path] = f, string(b)
			p.read(pkg, path, f)
		}
	}
	if p.root == "" {
		return nil, fmt.Errorf("no program here")
	}
	return p, nil
}

func (p *program) where(pos token.Pos) string { return p.fset.Position(pos).String() }

func (p *program) short(pos token.Pos) string {
	at := p.fset.Position(pos)
	r, err := filepath.Rel(p.root, at.Filename)
	if err != nil {
		r = at.Filename
	}
	return fmt.Sprintf("%s:%d", r, at.Line)
}

func (p *program) src(from, to token.Pos) string {
	a, b := p.fset.Position(from), p.fset.Position(to)
	return p.text[a.Filename][a.Offset:b.Offset]
}

func recvName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	t := fn.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}

func (p *program) key(fn *ast.FuncDecl) string { return p.keys[fn] }

func (p *program) read(pkg *packages.Package, path string, f *ast.File) {
	test := strings.HasSuffix(path, "_test.go")
	add := func(d *decl, name *ast.Ident) {
		d.path, d.pkg, d.isTest, d.obj, d.key = path, pkg, test, p.where(name.Pos()), f.Name.Name+"."+d.name
		p.decls = append(p.decls, d)
		p.byObj[d.obj] = d
	}
	start := func(doc *ast.CommentGroup, pos token.Pos) token.Pos {
		if doc != nil {
			return doc.Pos()
		}
		return pos
	}
	line := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name, of := d.Name.Name, recvName(d)
			if of != "" {
				name = of + "." + name
			}
			end := d.End()
			if d.Body != nil {
				end = d.Body.Lbrace
			}
			n := &decl{name: name, kind: "func", fn: d, from: start(d.Doc, d.Pos()), to: d.End(), head: line(p.src(d.Pos(), end)), methodsOf: of}
			add(n, d.Name)
			p.keys[d] = n.key
		case *ast.GenDecl:
			for i, s := range d.Specs {
				from, to := s.Pos(), s.End()
				if len(d.Specs) == 1 {
					from, to = start(d.Doc, d.Pos()), d.End()
				}
				switch s := s.(type) {
				case *ast.TypeSpec:
					if len(d.Specs) > 1 {
						from = start(s.Doc, from)
					}
					head := "type " + s.Name.Name + " " + line(p.src(s.Type.Pos(), s.Type.End()))
					add(&decl{name: s.Name.Name, kind: "type", from: from, to: to, head: head}, s.Name)
				case *ast.ValueSpec:
					if d.Tok == token.CONST && len(d.Specs) > 1 { // the others of its group say what it is
						from, to = start(d.Doc, d.Pos()), d.End()
					} else if i >= 0 && len(d.Specs) > 1 {
						from = start(s.Doc, from)
					}
					for _, n := range s.Names {
						if n.Name != "_" {
							add(&decl{name: n.Name, kind: d.Tok.String(), from: from, to: to, head: d.Tok.String() + " " + cut(line(p.src(s.Pos(), s.End())), 120)}, n)
						}
					}
				}
			}
		}
	}
	lines := strings.Split(p.text[path], "\n")
	for _, d := range f.Decls {
		in, key := "", ""
		if fn, ok := d.(*ast.FuncDecl); ok {
			in = fn.Name.Name
			if of := recvName(fn); of != "" {
				in = of + "." + in
			}
			key = p.keys[fn]
		}
		ast.Inspect(d, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			o := pkg.TypesInfo.Uses[id]
			if o == nil || !o.Pos().IsValid() {
				return true
			}
			o = origin(o)
			at, pos := p.where(o.Pos()), p.fset.Position(id.Pos())
			l := p.uses[at]
			if len(l) > 0 && l[len(l)-1].pos.Filename == pos.Filename && l[len(l)-1].pos.Line == pos.Line {
				return true
			}
			p.uses[at] = append(l, use{at: p.short(id.Pos()), in: in, key: key, line: cut(strings.TrimSpace(lines[pos.Line-1]), 140), pos: pos})
			return true
		})
	}
}

func origin(o types.Object) types.Object {
	switch x := o.(type) {
	case *types.Func:
		return x.Origin()
	case *types.Var:
		return x.Origin()
	}
	return o
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func (p *program) sorted() []*decl {
	return slices.SortedFunc(slices.Values(p.decls), func(a, b *decl) int {
		if c := strings.Compare(a.path, b.path); c != 0 {
			return c
		}
		return int(a.from - b.from)
	})
}

// map_ writes each name of the program in a line, by file. Of the tests, only how many.
func (p *program) map_() {
	last := ""
	tests := map[string]int{}
	for _, d := range p.sorted() {
		if d.isTest {
			tests[d.path]++
			continue
		}
		if d.path != last {
			last = d.path
			rel, _ := filepath.Rel(p.root, d.path)
			fmt.Fprintf(&out, "\n%s, %d lines\n", rel, strings.Count(p.text[d.path], "\n"))
		}
		fmt.Fprintln(&out, "  "+cut(strings.TrimPrefix(d.head, "func "), 150))
	}
	fmt.Fprintln(&out)
	for path, n := range tests {
		rel, _ := filepath.Rel(p.root, path)
		fmt.Fprintf(&out, "%s, %d lines, %d names\n", rel, strings.Count(p.text[path], "\n"), n)
	}
	p.complain()
}

func (p *program) complain() {
	for i, b := range p.broken {
		if i == 5 {
			break
		}
		fmt.Fprintln(&out, "DOES NOT COMPILE:", strings.TrimPrefix(b, p.root+"/"))
	}
}

func (p *program) find(name string) []*decl {
	name = strings.TrimPrefix(strings.TrimPrefix(name, "type:"), "func:")
	var l []*decl
	for _, d := range p.sorted() {
		if d.name == name || d.key == name || d.fn != nil && d.fn.Name.Name == name {
			l = append(l, d)
		}
	}
	if len(l) > 0 {
		return l
	}
	for _, d := range p.sorted() {
		if !d.isTest && strings.Contains(strings.ToLower(d.name), strings.ToLower(name)) {
			l = append(l, d)
		}
	}
	if len(l) == 0 {
		fmt.Fprintf(&out, "== %s: nothing has that name\n\n", name)
		return nil
	}
	fmt.Fprintf(&out, "== %s: nothing has that name. Like it:\n", name)
	for i, d := range l {
		if i == 20 {
			break
		}
		fmt.Fprintln(&out, "  "+cut(d.head, 130), " ", p.short(d.from))
	}
	fmt.Fprintln(&out)
	return nil
}

func (p *program) about(names []string) {
	var asked []*decl
	told := map[*decl]bool{}
	for _, n := range names {
		for _, d := range p.find(n) {
			if !told[d] {
				told[d] = true
				asked = append(asked, d)
			}
		}
	}
	var calls map[string][]call
	note := ""
	if values == "yes" && slices.ContainsFunc(asked, func(d *decl) bool { return d.fn != nil && !d.isTest }) {
		calls, note = p.record()
	}
	shown := map[token.Pos]bool{}
	var left []string
	for i, d := range asked {
		before := out.Len()
		fmt.Fprintf(&out, "== %s  %s\n", d.name, p.short(d.from))
		if shown[d.from] {
			fmt.Fprintln(&out, "(above)")
		} else {
			shown[d.from] = true
			fmt.Fprintln(&out, p.src(d.from, d.to))
		}
		if d.kind == "type" {
			p.methods(d)
		}
		p.usedBy(d)
		if d.fn != nil {
			p.usesOf(d, told)
			if !d.isTest && calls != nil {
				p.seen(calls[d.key], len(asked))
			}
		}
		if out.Len() > most && i > 0 {
			kept := out.String()[:before]
			out.Reset()
			out.WriteString(kept)
			for _, d := range asked[i:] {
				left = append(left, d.name)
			}
			break
		}
		fmt.Fprintln(&out)
	}
	if len(left) > 0 {
		fmt.Fprintf(&out, "NO ROOM for these, ask for them apart: %s\n", strings.Join(left, " "))
	}
	if note != "" {
		fmt.Fprintln(&out, note)
	}
	p.complain()
}

func (p *program) methods(d *decl) {
	first := true
	for _, m := range p.sorted() {
		if m.methodsOf == d.name && filepath.Dir(m.path) == filepath.Dir(d.path) {
			if first {
				fmt.Fprintln(&out, "-- its methods")
				first = false
			}
			fmt.Fprintln(&out, "  "+cut(m.head, 150), " ", p.short(m.from))
		}
	}
}

func (p *program) usedBy(d *decl) {
	l := p.uses[d.obj]
	var tests, rest []use
	for _, u := range l {
		if strings.HasSuffix(u.pos.Filename, "_test.go") {
			tests = append(tests, u)
		} else {
			rest = append(rest, u)
		}
	}
	if len(rest) == 0 && len(tests) == 0 {
		fmt.Fprintln(&out, "-- nobody uses it")
		return
	}
	var by []string
	for _, u := range rest {
		in := u.in
		if in == "" {
			in = cut(u.line, 40)
		}
		if n := len(by); n > 0 && strings.HasPrefix(by[n-1], in+" ") {
			by[n-1] += "," + u.at[strings.LastIndex(u.at, ":"):]
			continue
		}
		by = append(by, in+" "+strings.TrimPrefix(u.at, "internal/"))
	}
	if len(by) > 20 {
		by = append(by[:20], fmt.Sprintf("… %d more", len(by)-20))
	}
	fmt.Fprintf(&out, "-- used by: %s", strings.Join(by, "; "))
	if len(tests) > 0 {
		fmt.Fprintf(&out, "; %d lines of the tests", len(tests))
	}
	fmt.Fprintln(&out)
}

// usesOf tells the functions of the program that it calls, by their first line, and the types that it looks into, whole.
func (p *program) usesOf(d *decl, told map[*decl]bool) {
	var funcs, kinds []*decl
	put := func(l *[]*decl, o types.Object) {
		if o == nil || !o.Pos().IsValid() {
			return
		}
		if x := p.byObj[p.where(origin(o).Pos())]; x != nil && x != d && !told[x] && !slices.Contains(*l, x) {
			*l = append(*l, x)
		}
	}
	named := func(t types.Type) {
		for {
			switch x := t.(type) {
			case *types.Pointer:
				t = x.Elem()
				continue
			case *types.Slice:
				t = x.Elem()
				continue
			case *types.Map:
				t = x.Elem()
				continue
			case *types.Named:
				put(&kinds, x.Obj())
			}
			return
		}
	}
	info := d.pkg.TypesInfo
	ast.Inspect(d.fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			switch o := info.Uses[n].(type) {
			case *types.Func:
				put(&funcs, o)
			case *types.TypeName:
				put(&kinds, o)
			}
		case *ast.SelectorExpr:
			if t := info.TypeOf(n.X); t != nil && info.Selections[n] != nil && info.Selections[n].Kind() == types.FieldVal {
				named(t)
			}
		}
		return true
	})
	if len(funcs) > 0 {
		fmt.Fprintln(&out, "-- calls")
		for _, f := range funcs {
			fmt.Fprintln(&out, "  "+cut(f.head, 150), " ", p.short(f.from))
		}
	}
	first := true
	for _, k := range kinds {
		if k.kind != "type" {
			continue
		}
		told[k] = true
		if first {
			fmt.Fprintln(&out, "-- types")
			first = false
		}
		text := p.src(k.from, k.to)
		if !strings.Contains(text, "type ") {
			text = "type " + text
		}
		if l := strings.Split(text, "\n"); len(l) > 40 {
			text = strings.Join(l[:40], "\n") + "\n…"
		}
		fmt.Fprintf(&out, "%s   // %s\n", text, p.short(k.from))
	}
}

// seen tells some real calls, of those that fail and of the others: fewer if many functions were asked for.
func (p *program) seen(l []call, asked int) {
	if len(l) == 0 {
		fmt.Fprintln(&out, "-- when the tests ran: never called")
		return
	}
	fmt.Fprintln(&out, "-- when the tests ran, some calls")
	fails := func(c call) bool {
		return strings.Contains(strings.Join(c.Out, ","), `error "`) || strings.HasPrefix(strings.Join(c.Out, ","), "panics")
	}
	slices.SortStableFunc(l, func(a, b call) int { return btoi(fails(a)) - btoi(fails(b)) })
	each, changes := 4, 8
	if asked > 6 {
		each, changes = 2, 4
	}
	told := map[bool]int{}
	for _, c := range l {
		if told[fails(c)]++; told[fails(c)] > each {
			continue
		}
		gives := strings.Join(c.Out, ", ")
		if gives == "" {
			gives = "nothing"
		}
		fmt.Fprintf(&out, "  (%s) gives %s\n", strings.Join(c.In, ", "), gives)
		if n := len(c.Changed); n > changes {
			c.Changed, c.More = c.Changed[:changes], c.More+n-changes
		}
		for _, x := range c.Changed {
			fmt.Fprintln(&out, "    changes "+x)
		}
		if c.More > 0 {
			fmt.Fprintf(&out, "    and %d more\n", c.More)
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
