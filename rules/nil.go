package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// nils: no value is nil but an error or a slice, and none is half made. The
// zero value of a type that has a nil is only for a failure, next to its error
// or its false, which checked() makes whoever calls look at first.
func (c *checker) nils(f *ast.File) {
	walk(f, func(n ast.Node, in []ast.Node) {
		switch n := n.(type) {
		case *ast.Ident:
			if c.isNil(n) && !c.nilAllowed(n, in) {
				as := "something else"
				if t := c.nilType(n, in); t != nil {
					as = c.name(t)
				}
				c.report(n, "nil", "nil as %s: return it only with an error or a false, or make a sealed interface with a variant for nothing", as)
			}
		case *ast.ValueSpec:
			c.zeroVar(n, in)
		case *ast.CompositeLit:
			c.literal(n, in)
		case *ast.CallExpr:
			c.zeroCall(n)
		case *ast.IndexExpr:
			m, ok := types.Unalias(c.typeOf(n.X)).Underlying().(*types.Map)
			if ok && !c.commaOk(n) && c.hasNil(m.Elem()) && !assigned(n, in) {
				c.report(n, "nil", "a key that is not there gives a nil: write v, ok := m[k], and look at ok")
			}
		case *ast.UnaryExpr:
			if n.Op == token.ARROW && !c.commaOk(n) && c.hasNil(c.typeOf(n)) {
				if _, alone := parent(in).(*ast.ExprStmt); !alone {
					c.report(n, "nil", "a closed channel gives a nil: write v, ok := <-ch, and look at ok, or range over it")
				}
			}
		case *ast.FuncType:
			if n.Results == nil {
				return
			}
			for _, r := range n.Results.List {
				for _, name := range r.Names {
					if name.Name != "_" && c.hasNil(c.typeOf(r.Type)) {
						c.report(name, "nil", "the result %s starts as nil: do not name it", name.Name)
					}
				}
			}
		}
	})
}

func assigned(e ast.Expr, in []ast.Node) bool {
	a, ok := parent(in).(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN {
		return false
	}
	for _, l := range a.Lhs {
		if ast.Unparen(l) == e {
			return true
		}
	}
	return false
}

func (c *checker) nilAllowed(id *ast.Ident, in []ast.Node) bool {
	if t := c.nilType(id, in); t != nil {
		if _, ok := t.Underlying().(*types.Slice); ok || isError(t) {
			return true
		}
	}
	switch p := parent(in).(type) {
	case *ast.BinaryExpr, *ast.CaseClause:
		return true
	case *ast.CallExpr:
		return c.foreign(p)
	case *ast.KeyValueExpr:
		if lit, ok := in[len(in)-2].(*ast.CompositeLit); ok {
			_, isStruct := deref(c.typeOf(lit)).Underlying().(*types.Struct)
			return isStruct && c.ownNamed(deref(c.typeOf(lit))) == nil
		}
	case *ast.ReturnStmt:
		return c.failing(p, in)
	}
	return false
}

// nilType is the type that a nil is used as, which go/types does not say, or
// nil where this does not know.
func (c *checker) nilType(id *ast.Ident, in []ast.Node) types.Type {
	at := ast.Node(id)
	i := len(in) - 1
	for ; i >= 0; i-- {
		if _, ok := in[i].(*ast.ParenExpr); !ok {
			break
		}
		at = in[i]
	}
	if i < 0 {
		return nil
	}
	index := func(list []ast.Expr) int {
		for j, e := range list {
			if ast.Node(e) == at {
				return j
			}
		}
		return -1
	}
	switch p := in[i].(type) {
	case *ast.ReturnStmt:
		if _, sig := c.function(in); sig != nil && len(p.Results) == sig.Results().Len() {
			return sig.Results().At(index(p.Results)).Type()
		}
	case *ast.AssignStmt:
		if j := index(p.Rhs); j >= 0 && len(p.Lhs) == len(p.Rhs) {
			return c.typeOf(p.Lhs[j])
		}
	case *ast.ValueSpec:
		if p.Type != nil {
			return c.typeOf(p.Type)
		}
	case *ast.SendStmt:
		if ch, ok := c.typeOf(p.Chan).Underlying().(*types.Chan); ok {
			return ch.Elem()
		}
	case *ast.CallExpr:
		if tv := c.TypesInfo.Types[p.Fun]; tv.IsType() {
			return tv.Type
		}
		sig, ok := c.typeOf(p.Fun).Underlying().(*types.Signature)
		if !ok {
			return nil
		}
		j, n := index(p.Args), sig.Params().Len()
		if sig.Variadic() && j >= n-1 && !p.Ellipsis.IsValid() {
			if s, ok := sig.Params().At(n - 1).Type().(*types.Slice); ok {
				return s.Elem()
			}
			return nil
		}
		if j >= 0 && j < n {
			return sig.Params().At(j).Type()
		}
	case *ast.KeyValueExpr:
		if i > 0 && ast.Node(p.Value) == at {
			if lit, ok := in[i-1].(*ast.CompositeLit); ok {
				if _, ok := deref(c.typeOf(lit)).Underlying().(*types.Struct); ok {
					if key, ok := p.Key.(*ast.Ident); ok {
						return c.TypesInfo.ObjectOf(key).Type()
					}
				}
				return elem(deref(c.typeOf(lit)))
			}
		}
	case *ast.CompositeLit:
		t := deref(c.typeOf(p))
		if s, ok := t.Underlying().(*types.Struct); ok {
			return s.Field(index(p.Elts)).Type()
		}
		return elem(t)
	}
	return nil
}

func elem(t types.Type) types.Type {
	if e, ok := t.Underlying().(interface{ Elem() types.Type }); ok {
		return e.Elem()
	}
	return nil
}

// failing says if a return gives an error that is not nil, or a false, after
// other results, which then do not count.
func (c *checker) failing(ret *ast.ReturnStmt, in []ast.Node) bool {
	_, sig := c.function(in)
	if sig == nil || len(ret.Results) < 2 || len(ret.Results) != sig.Results().Len() {
		return false
	}
	last := ret.Results[len(ret.Results)-1]
	t := sig.Results().At(sig.Results().Len() - 1).Type()
	if isBool(t) {
		v := c.TypesInfo.Types[last].Value
		return v != nil && v.Kind() == constant.Bool && !constant.BoolVal(v)
	}
	return isError(t) && c.neverNilExpr(last, in)
}

func (c *checker) neverNilExpr(e ast.Expr, in []ast.Node) bool {
	e = ast.Unparen(e)
	if t := c.typeOf(e); t != nil {
		switch t.Underlying().(type) {
		case *types.Struct, *types.Basic:
			return !c.isNil(e)
		}
	}
	switch e := e.(type) {
	case *ast.UnaryExpr:
		return e.Op == token.AND
	case *ast.CallExpr:
		if c.isCall(e, "errors", "New") || c.isCall(e, "fmt", "Errorf") {
			return true
		}
		if tv := c.TypesInfo.Types[e.Fun]; tv.IsType() && len(e.Args) == 1 {
			return c.neverNilExpr(e.Args[0], in)
		}
		fn := c.callee(e)
		return fn != nil && c.own(fn.Pkg()) && c.neverNilFunc(fn)
	case *ast.SelectorExpr:
		v, ok := c.TypesInfo.Uses[e.Sel].(*types.Var)
		return ok && !v.IsField() && v.Pkg() != nil && v.Parent() == v.Pkg().Scope()
	case *ast.Ident:
		v, ok := c.TypesInfo.Uses[e].(*types.Var)
		if !ok {
			return false
		}
		return v.Parent() == c.Pkg.Scope() || c.knownNotNil(v, e, in)
	}
	return false
}

// knownNotNil says if a place is inside if err != nil { }, or after its else.
func (c *checker) knownNotNil(v *types.Var, at ast.Node, in []ast.Node) bool {
	for i := len(in) - 1; i >= 0; i-- {
		switch s := in[i].(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		case *ast.IfStmt:
			if inside(s.Body, at.Pos()) && c.holds(s.Cond, token.LAND, token.NEQ, v) ||
				inside(s.Else, at.Pos()) && c.holds(s.Cond, token.LOR, token.EQL, v) {
				return true
			}
		case *ast.CaseClause:
			if len(s.List) == 1 && c.holds(s.List[0], token.LAND, token.NEQ, v) {
				return true
			}
		}
	}
	return false
}

// holds says if v op nil is a condition, or one of those that join makes it of.
func (c *checker) holds(cond ast.Expr, join, op token.Token, v types.Object) bool {
	b, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if b.Op == join {
		return c.holds(b.X, join, op, v) || c.holds(b.Y, join, op, v)
	}
	return b.Op == op && (c.object(b.X) == v && c.isNil(b.Y) || c.object(b.Y) == v && c.isNil(b.X))
}

// neverNilFunc says if every return of a function has an error at its end.
func (c *checker) neverNilFunc(fn *types.Func) bool {
	res := fn.Signature().Results()
	if res.Len() == 0 {
		return false
	}
	switch res.At(res.Len() - 1).Type().Underlying().(type) {
	case *types.Struct:
		return true
	}
	if !isError(res.At(res.Len() - 1).Type()) {
		return false
	}
	if known, ok := c.never[fn]; ok {
		return known
	}
	c.never[fn] = false // while it is looked at: one that calls itself is not known
	fd := c.decls[fn]
	if fd == nil {
		return c.ImportObjectFact(fn, new(neverNil))
	}
	all := true
	walk(fd, func(n ast.Node, in []ast.Node) {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return
		}
		if f, _ := c.function(in); f != fd {
			return
		}
		all = all && len(ret.Results) == res.Len() && c.neverNilExpr(ret.Results[len(ret.Results)-1], in)
	})
	c.never[fn] = all
	return all
}

func (c *checker) zeroVar(s *ast.ValueSpec, in []ast.Node) {
	if s.Type == nil || len(s.Values) > 0 || !c.hasNil(c.typeOf(s.Type)) {
		return
	}
	fn, _ := c.function(in)
	if fn == nil {
		return // globals() says it
	}
	for _, name := range s.Names {
		if name.Name == "_" || c.onlyFails(c.TypesInfo.Defs[name], fn) {
			continue
		}
		c.report(name, "nil", "%s starts as nil: give it its value here, from a function if it takes several cases", name.Name)
	}
}

// onlyFails: var zero T; return zero, false.
func (c *checker) onlyFails(o types.Object, fn ast.Node) bool {
	only := true
	walk(fn, func(n ast.Node, in []ast.Node) {
		if id, ok := n.(*ast.Ident); ok && c.TypesInfo.Uses[id] == o {
			ret, ok := parent(in).(*ast.ReturnStmt)
			only = only && ok && c.failing(ret, in)
		}
	})
	return only
}

// literal: a struct of this module has every field written, so that a new
// field is an error in each place that makes one.
func (c *checker) literal(lit *ast.CompositeLit, in []ast.Node) {
	t := deref(c.typeOf(lit))
	switch u := t.Underlying().(type) {
	case *types.Array:
		if int64(len(lit.Elts)) < u.Len() && c.hasNil(u.Elem()) {
			c.report(lit, "nil", "the array has places without a value, which are nil")
		}
	case *types.Struct:
		if n, ok := types.Unalias(t).(*types.Named); ok && !c.own(n.Obj().Pkg()) {
			return
		}
		if ret, ok := parent(in).(*ast.ReturnStmt); ok && len(lit.Elts) == 0 && c.failing(ret, in) {
			return
		}
		given := map[string]bool{}
		for _, e := range lit.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				return // by position: Go asks for all of them
			}
			if id, ok := kv.Key.(*ast.Ident); ok {
				given[id.Name] = true
			}
		}
		var missing []string
		for i := range u.NumFields() {
			if f := u.Field(i); !given[f.Name()] && f.Name() != "_" && !zeroWorks(f.Type()) {
				missing = append(missing, f.Name())
			}
		}
		if len(missing) > 0 {
			c.report(lit, "fields", "%s without %s: write every field", c.name(t), list(missing))
		}
	}
}

// zeroWorks is of the types whose zero value is how one is made.
func zeroWorks(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return false
	}
	switch n.Obj().Pkg().Path() {
	case "sync", "sync/atomic":
		return true
	case "strings", "bytes":
		return n.Obj().Name() == "Builder" || n.Obj().Name() == "Buffer"
	}
	return false
}

func (c *checker) zeroCall(call *ast.CallExpr) {
	switch c.builtin(call) {
	case "new":
		if c.TypesInfo.Types[call.Args[0]].IsType() && c.hasNil(c.typeOf(call.Args[0])) {
			c.report(call, "nil", "new makes a value with a nil: write &T{...} with every field")
		}
	case "make":
		s, ok := c.typeOf(call.Args[0]).Underlying().(*types.Slice)
		if !ok || len(call.Args) < 2 || !c.hasNil(s.Elem()) {
			return
		}
		if v := c.TypesInfo.Types[call.Args[1]].Value; v == nil || v.String() != "0" {
			c.report(call, "nil", "the slice starts full of nils: write make([]T, 0, n), and append")
		}
	case "clear":
		if s, ok := c.typeOf(call.Args[0]).Underlying().(*types.Slice); ok && c.hasNil(s.Elem()) {
			c.report(call, "nil", "clear fills the slice with nils: write s = s[:0]")
		}
	}
}
