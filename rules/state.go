package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// What reads or changes something out of the program. The rest of the library
// may too, through a value that it is given, such as an io.Writer.
var effectPackages = []string{"os", "os/*", "net", "net/http", "net/http/*", "net/rpc", "net/smtp",
	"syscall", "log", "log/*", "math/rand", "math/rand/*", "crypto/rand", "database/sql", "plugin", "testing"}

var effectCalls = map[string][]string{
	"time": {"Now", "Since", "Until", "Sleep", "After", "AfterFunc", "Tick", "NewTimer", "NewTicker"},
	"fmt":  {"Print*", "Scan", "Scanf", "Scanln"},
}

const directive = "//strict:io"

// effects: only package main, and those that say //strict:io over their
// package clause, read the clock, files, the network or chance.
func (c *checker) effects() {
	if c.Pkg.Name() == "main" {
		return
	}
	for _, f := range c.files {
		for _, g := range f.Comments {
			for _, l := range g.List {
				if l.End() < f.Package && strings.TrimSpace(l.Text) == directive {
					c.ExportPackageFact(new(hasEffects))
					return
				}
			}
		}
	}
	const fix = "take what it gives as an argument, or do this in main"
	for _, f := range c.files {
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			for _, p := range effectPackages {
				if path == p || strings.HasSuffix(p, "/*") && strings.HasPrefix(path, p[:len(p)-1]) {
					c.report(imp, "effects", "%s is out of a package that only computes: %s", path, fix)
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				fn, ok := c.TypesInfo.Uses[n.Sel].(*types.Func)
				if !ok || fn.Pkg() == nil || fn.Signature().Recv() != nil {
					return true
				}
				for _, name := range effectCalls[fn.Pkg().Path()] {
					if fn.Name() == name || strings.HasSuffix(name, "*") && strings.HasPrefix(fn.Name(), name[:len(name)-1]) {
						c.report(n, "effects", "%s.%s is out of a package that only computes: %s", fn.Pkg().Name(), fn.Name(), fix)
					}
				}
			case *ast.CallExpr:
				if b := c.builtin(n); b == "print" || b == "println" {
					c.report(n, "effects", "%s is out of a package that only computes: %s", b, fix)
				}
			}
			return true
		})
		for _, imp := range f.Imports {
			if p := c.TypesInfo.PkgNameOf(imp); p != nil && c.own(p.Imported()) && c.ImportPackageFact(p.Imported(), new(hasEffects)) {
				c.report(imp, "effects", "%s says %s, so this package needs to say it too, or not to use it", p.Imported().Path(), directive)
			}
		}
	}
}

// globals: a variable of the package has its value from the start and nothing
// changes it.
func (c *checker) globals() {
	isGlobal := func(o types.Object) bool {
		v, ok := o.(*types.Var)
		return ok && !v.IsField() && v.Pkg() != nil && c.own(v.Pkg()) && v.Parent() == v.Pkg().Scope()
	}
	const fix = "make it a field of a struct that is passed"
	for _, f := range c.files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				for _, name := range v.Names {
					o := c.TypesInfo.Defs[name]
					if o == nil { // _
						continue
					}
					if len(v.Values) == 0 {
						c.report(name, "globals", "%s has no value here, so something changes it: %s", name.Name, fix)
					} else if name.IsExported() && hasRef(o.Type()) {
						c.report(name, "globals", "another package can change what is in %s: write a function that gives it", name.Name)
					} else if p, ok := o.Type().Underlying().(*types.Pointer); ok && c.ownNamed(p.Elem()) != nil {
						c.report(name, "globals", "what %s points to can change: %s", name.Name, fix)
					}
				}
			}
		}
		walk(f, func(n ast.Node, in []ast.Node) {
			id, ok := n.(*ast.Ident)
			if !ok || !isGlobal(c.TypesInfo.Uses[id]) {
				return
			}
			o := c.TypesInfo.Uses[id]
			if c.changes(id, in) {
				c.report(id, "globals", "%s changes, and every function can see it: %s", id.Name, fix)
			} else if hasRef(o.Type()) && !c.onlyRead(in) {
				c.report(id, "globals", "%s goes where it may be changed: only index it, range over it or take its len here", id.Name)
			}
		})
	}
}

// changes says if a place is what an assignment, a ++ or a & is of.
func (c *checker) changes(e ast.Expr, in []ast.Node) bool {
	for i := len(in) - 1; i >= 0; i-- {
		switch p := in[i].(type) {
		case *ast.ParenExpr:
		case *ast.SelectorExpr:
			if p.X != e {
				e = p // pkg.Name
				continue
			}
			if sel := c.TypesInfo.Selections[p]; sel == nil || sel.Kind() != types.FieldVal {
				return false
			}
		case *ast.IndexExpr:
			if p.X != e {
				return false
			}
		case *ast.AssignStmt:
			for _, l := range p.Lhs {
				if l == e {
					return true
				}
			}
			return false
		case *ast.IncDecStmt:
			return true
		case *ast.UnaryExpr:
			return p.Op == token.AND
		case *ast.RangeStmt:
			return p.Key == e || p.Value == e
		default:
			return false
		}
		e = in[i].(ast.Expr)
	}
	return false
}

// onlyRead: table[k], range table, len(table).
func (c *checker) onlyRead(in []ast.Node) bool {
	switch p := parent(in).(type) {
	case *ast.IndexExpr, *ast.RangeStmt, *ast.BinaryExpr, *ast.SelectorExpr:
		return true
	case *ast.CallExpr:
		b := c.builtin(p)
		if b == "len" || b == "cap" {
			return true
		}
		return c.isCall(p, "slices", "Contains*", "Index*", "BinarySearch*", "Clone", "Equal*", "Max*", "Min*", "IsSorted*") ||
			c.isCall(p, "maps", "Clone", "Keys", "Values", "All", "Equal*") || c.isCall(p, "strings", "Join")
	}
	return false
}

// hasRef says if a copy of a value still shares a map or a slice with it. A
// pointer is not counted: it is how a type says that what it has may change.
func hasRef(t types.Type) bool { return hasRefIn(t, map[types.Type]bool{}) }

func hasRefIn(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Map, *types.Slice:
		return true
	case *types.Array:
		return hasRefIn(u.Elem(), seen)
	case *types.Struct:
		for i := range u.NumFields() {
			if hasRefIn(u.Field(i).Type(), seen) {
				return true
			}
		}
	}
	return false
}

// Functions of the library that change their first argument.
var changers = map[string][]string{
	"sort":   {"Slice*", "Sort", "Stable", "Strings", "Ints", "Float64s"},
	"slices": {"Sort*", "Reverse", "Delete*", "Insert", "Replace", "Compact*"},
	"maps":   {"Copy", "DeleteFunc", "Insert"},
}

// mutation: a function changes what is given to it only if its type says so
// with a pointer.
func (c *checker) mutation(f *ast.File) {
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		given := map[types.Object]bool{}
		add := func(fl *ast.FieldList) {
			if fl == nil {
				return
			}
			for _, p := range fl.List {
				for _, name := range p.Names {
					if o := c.TypesInfo.Defs[name]; o != nil && hasRef(o.Type()) {
						given[o] = true
					}
				}
			}
		}
		add(fd.Recv)
		add(fd.Type.Params)
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if l, ok := n.(*ast.FuncLit); ok {
				add(l.Type.Params)
			}
			return true
		})
		for grew := true; grew; {
			grew = c.aliases(fd.Body, given)
		}
		c.changed(fd.Body, given)
	}
}

// aliases adds the variables that share a map or a slice with those given.
func (c *checker) aliases(body ast.Node, given map[types.Object]bool) bool {
	grew := false
	add := func(l ast.Expr, from ast.Expr) {
		o := c.object(l)
		if o != nil && !given[o] && hasRef(o.Type()) && c.shares(from, given) != nil {
			given[o], grew = true, true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				for i := range n.Lhs {
					add(n.Lhs[i], n.Rhs[i])
				}
			} else if len(n.Rhs) == 1 {
				add(n.Lhs[0], n.Rhs[0])
			}
		case *ast.ValueSpec:
			for i := range n.Values {
				if len(n.Values) == len(n.Names) {
					add(n.Names[i], n.Values[i])
				}
			}
		case *ast.RangeStmt:
			if n.Value != nil {
				add(n.Value, n.X)
			}
		}
		return true
	})
	return grew
}

// shares is the variable given to the function that an expression is a part
// of, with no pointer on the way, or nil.
func (c *checker) shares(e ast.Expr, given map[types.Object]bool) types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		if o := c.TypesInfo.ObjectOf(e); given[o] {
			return o
		}
	case *ast.SelectorExpr:
		if sel := c.TypesInfo.Selections[e]; sel != nil && sel.Kind() == types.FieldVal && !sel.Indirect() {
			return c.shares(e.X, given)
		}
	case *ast.IndexExpr:
		return c.shares(e.X, given)
	case *ast.SliceExpr:
		return c.shares(e.X, given)
	}
	return nil
}

func (c *checker) changed(body ast.Node, given map[types.Object]bool) {
	const fix = "copy it first into another variable, with slices.Clone or maps.Clone, or take a pointer"
	write := func(l ast.Expr) {
		// Something inside a map or a slice: p[i], s.items[i].n
		e, inRef := ast.Unparen(l), false
		for {
			switch x := e.(type) {
			case *ast.IndexExpr:
				if _, array := c.typeOf(x.X).Underlying().(*types.Array); !array {
					inRef = true
				}
				e = ast.Unparen(x.X)
				continue
			case *ast.SelectorExpr:
				if sel := c.TypesInfo.Selections[x]; sel != nil && !sel.Indirect() {
					e = ast.Unparen(x.X)
					continue
				}
			}
			break
		}
		if inRef {
			if o := c.shares(l, given); o != nil {
				c.report(l, "mutation", "this changes what %s shares with whoever calls: %s", o.Name(), fix)
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				write(l)
			}
		case *ast.IncDecStmt:
			write(n.X)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				write(n.X)
			}
		case *ast.CallExpr:
			if len(n.Args) == 0 {
				return true
			}
			o := c.shares(n.Args[0], given)
			if o == nil {
				return true
			}
			switch b := c.builtin(n); b {
			case "delete", "clear", "copy":
				c.report(n, "mutation", "%s changes what %s shares with whoever calls: %s", b, o.Name(), fix)
			case "append":
				if s, ok := ast.Unparen(n.Args[0]).(*ast.SliceExpr); !ok || !s.Slice3 {
					c.report(n, "mutation", "append may write in what %s shares with whoever calls: %s", o.Name(), fix)
				}
			}
			for pkg, names := range changers {
				if c.isCall(n, pkg, names...) {
					c.report(n, "mutation", "%s.%s changes what %s shares with whoever calls: %s", pkg, c.callee(n).Name(), o.Name(), fix)
				}
			}
		}
		return true
	})
}

// goroutines: what a goroutine gets is a channel, a value that shares nothing,
// or something with a lock of its own.
func (c *checker) goroutines(f *ast.File) {
	const fix = "send it through a channel, or give the goroutine a copy"
	walk(f, func(n ast.Node, in []ast.Node) {
		var call *ast.CallExpr
		switch n := n.(type) {
		case *ast.GoStmt:
			call = n.Call
			for _, a := range call.Args {
				if !c.shareable(c.typeOf(a)) {
					c.report(a, "goroutine", "a %s is shared with the goroutine: %s", c.name(c.typeOf(a)), fix)
				}
			}
		case *ast.CallExpr:
			fn := c.callee(n)
			if fn == nil || fn.Name() != "Go" || fn.Signature().Recv() == nil || len(n.Args) != 1 {
				return
			}
			call = &ast.CallExpr{Fun: n.Args[0]}
		default:
			return
		}
		switch fun := ast.Unparen(call.Fun).(type) {
		case *ast.FuncLit:
			outer, _ := c.function(in)
			c.captured(fun, outer, fix)
		case *ast.SelectorExpr:
			if sel := c.TypesInfo.Selections[fun]; sel != nil && !c.shareable(c.typeOf(fun.X)) {
				c.report(fun, "goroutine", "a %s is shared with the goroutine: %s", c.name(c.typeOf(fun.X)), fix)
			}
		}
	})
}

func (c *checker) captured(lit *ast.FuncLit, outer ast.Node, fix string) {
	seen := map[types.Object]bool{}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := c.TypesInfo.Uses[id].(*types.Var)
		if !ok || seen[v] || v.IsField() || v.Parent() == nil || v.Parent() == v.Pkg().Scope() || inside(lit, v.Pos()) {
			return true
		}
		seen[v] = true
		if !c.shareable(v.Type()) {
			c.report(id, "goroutine", "%s, a %s, is shared with the goroutine: %s", v.Name(), c.name(v.Type()), fix)
		} else if c.reassigned(v, outer) {
			c.report(id, "goroutine", "%s changes, and the goroutine sees it: %s", v.Name(), fix)
		}
		return true
	})
}

// reassigned says if a variable gets a value after its first. The i++ of a for
// is of the next i.
func (c *checker) reassigned(v *types.Var, fn ast.Node) bool {
	found := false
	walk(fn, func(n ast.Node, in []ast.Node) {
		id, ok := n.(*ast.Ident)
		if !ok || c.TypesInfo.Uses[id] != v || !c.changes(id, in) {
			return
		}
		if len(in) >= 2 {
			if f, ok := in[len(in)-2].(*ast.ForStmt); ok && in[len(in)-1] == ast.Node(f.Post) {
				return
			}
		}
		if u, ok := parent(in).(*ast.UnaryExpr); ok && u.Op == token.AND && c.shareable(types.NewPointer(v.Type())) {
			return // &wg
		}
		found = true
	})
	return found
}

func (c *checker) shareable(t types.Type) bool { return c.shareableIn(t, map[types.Type]bool{}) }

func (c *checker) shareableIn(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if t == nil || seen[t] || isError(t) {
		return true
	}
	seen[t] = true
	if n, ok := t.(*types.Named); ok && !c.own(n.Obj().Pkg()) {
		return !zeroWorks(t) || n.Obj().Pkg().Path() != "strings" && n.Obj().Pkg().Path() != "bytes"
	}
	switch u := t.Underlying().(type) {
	case *types.Basic, *types.Chan, *types.Signature:
		return true
	case *types.Pointer:
		if s, ok := u.Elem().Underlying().(*types.Struct); ok && c.ownNamed(u.Elem()) != nil {
			return locked(s)
		}
		n, ok := types.Unalias(u.Elem()).(*types.Named)
		return ok && !c.own(n.Obj().Pkg()) && c.shareableIn(n, seen)
	case *types.Array:
		return c.shareableIn(u.Elem(), seen)
	case *types.Struct:
		for i := range u.NumFields() {
			if !c.shareableIn(u.Field(i).Type(), seen) {
				return false
			}
		}
		return true
	case *types.Interface:
		if !c.sealed(t) {
			return false
		}
		for v, pointer := range c.variants(t) {
			if pointer || !c.shareableIn(v.Type(), seen) {
				return false
			}
		}
		return true
	}
	return false
}

// locked says if a struct has a lock, or something atomic, of its own.
func locked(s *types.Struct) bool {
	for i := range s.NumFields() {
		if n, ok := types.Unalias(s.Field(i).Type()).(*types.Named); ok && n.Obj().Pkg() != nil {
			switch n.Obj().Pkg().Path() {
			case "sync", "sync/atomic":
				return true
			}
		}
	}
	return false
}
