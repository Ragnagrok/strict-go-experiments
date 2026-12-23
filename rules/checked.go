package rules

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A guard is the error, or the bool, that says if the values next to it count.
type guard struct {
	stmt   *ast.AssignStmt
	what   string // error or bool
	of     types.Object
	name   string
	values []*types.Var // those that are nil when it fails
}

// checked: an error is never dropped, and what may be nil when a call fails is
// not used before looking at whether it did, in the statement that follows.
func (c *checker) checked(f *ast.File) {
	seen := map[*ast.AssignStmt]bool{}
	follow := func(s ast.Stmt, next ast.Stmt, in []ast.Node) {
		if a, ok := s.(*ast.AssignStmt); ok && !seen[a] {
			seen[a] = true
			c.assignment(a, next, in)
		}
	}
	block := func(stmts []ast.Stmt, in []ast.Node) {
		for i, s := range stmts {
			var next ast.Stmt
			if i+1 < len(stmts) {
				next = stmts[i+1]
			}
			follow(s, next, in)
		}
	}
	walk(f, func(n ast.Node, in []ast.Node) {
		switch n := n.(type) {
		case *ast.BlockStmt:
			block(n.List, in)
		case *ast.CaseClause:
			block(n.Body, in)
		case *ast.CommClause:
			if len(n.Body) > 0 {
				follow(n.Comm, n.Body[0], in)
			}
			block(n.Body, in)
		case *ast.IfStmt:
			follow(n.Init, n, in)
		case *ast.SwitchStmt:
			follow(n.Init, n, in)
		case *ast.AssignStmt:
			follow(n, nil, in) // in no block: a for, or another place
		case *ast.ValueSpec:
			if len(n.Names) > 1 && len(n.Values) == 1 {
				c.report(n, "check", "write := here, so that what may fail is looked at")
			}
		case *ast.ExprStmt:
			if call, ok := n.X.(*ast.CallExpr); ok {
				c.dropped(call)
			}
		case *ast.GoStmt:
			c.dropped(n.Call)
		case *ast.DeferStmt:
			if fn := c.callee(n.Call); fn == nil || fn.Name() != "Close" && fn.Name() != "Rollback" {
				c.dropped(n.Call)
			}
		case *ast.IndexExpr:
			c.lookup(n, in)
		case *ast.CallExpr:
			if len(n.Args) == 1 && c.TypesInfo.Types[n.Fun].IsValue() {
				if t, ok := c.typeOf(n.Args[0]).(*types.Tuple); ok && c.mayFail(t) {
					c.report(n, "check", "what may fail goes into another call without a look: give it to variables first")
				}
			}
		}
	})
}

// mayFail: the last of several results says if the others, that may be nil, count.
func (c *checker) mayFail(t *types.Tuple) bool {
	if t.Len() < 2 {
		return false
	}
	last := t.At(t.Len() - 1).Type()
	if !isError(last) && !isBool(last) {
		return false
	}
	for i := range t.Len() - 1 {
		if c.hasNil(t.At(i).Type()) {
			return true
		}
	}
	return false
}

func (c *checker) ownCall(call *ast.CallExpr) bool {
	fn := c.callee(call)
	return fn != nil && c.own(fn.Pkg())
}

// lookup: a map is read with its ok, or a key that is not there passes for a
// zero. That of a bool or a slice is as good as none, m[k]++ starts from it,
// and a key that comes from going over the map is there.
func (c *checker) lookup(n *ast.IndexExpr, in []ast.Node) {
	m, ok := types.Unalias(c.typeOf(n.X)).Underlying().(*types.Map)
	if !ok || c.commaOk(n) || c.hasNil(m.Elem()) || isBool(m.Elem()) || assigned(n, in) {
		return
	}
	switch p := parent(in).(type) {
	case *ast.IncDecStmt:
		return
	case *ast.AssignStmt: // m[k] += 1
		if p.Tok != token.ASSIGN && p.Tok != token.DEFINE && ast.Unparen(p.Lhs[0]) == ast.Expr(n) {
			return
		}
	}
	if _, ok := m.Elem().Underlying().(*types.Slice); ok {
		return
	}
	key, of := c.object(n.Index), types.ExprString(n.X)
	for _, p := range in {
		if r, ok := p.(*ast.RangeStmt); ok && key != nil && r.Key != nil && c.object(r.Key) == key && types.ExprString(r.X) == of {
			return
		}
	}
	c.report(n, "check", "a key that is not there gives a zero: write v, ok := m[k], and say with if !ok what there is then")
}

func (c *checker) dropped(call *ast.CallExpr) {
	var last types.Type
	switch t := c.typeOf(call).(type) {
	case nil:
		return
	case *types.Tuple:
		if t.Len() == 0 {
			return
		}
		last = t.At(t.Len() - 1).Type()
	default:
		last = t
	}
	if isBool(last) && c.ownCall(call) {
		c.report(call, "check", "the bool is dropped: look at it, since it says if it could, or give no result")
		return
	}
	if !isError(last) || c.isCall(call, "fmt", "Print*", "Fprint*") {
		return
	}
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		switch types.TypeString(deref(c.typeOf(sel.X)), nil) {
		case "strings.Builder", "bytes.Buffer": // which never fail
			return
		case "bufio.Writer": // which says it in Flush
			if sel.Sel.Name != "Flush" {
				return
			}
		}
	}
	c.report(call, "check", "the error is dropped: return it, or do something about it")
}

func (c *checker) assignment(a *ast.AssignStmt, next ast.Stmt, in []ast.Node) {
	g, ok := c.guardOf(a)
	if !ok {
		return
	}
	if g.of == nil { // it is _
		if g.what == "error" {
			c.report(a, "check", "the error is dropped: return it, or do something about it")
		} else if len(g.values) > 0 {
			c.report(a, "check", "%s is nil when there is none: look at the bool", g.values[0].Name())
		} else if call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); !ok || c.ownCall(call) {
			c.report(a, "check", "the bool is dropped: look at it, since it says if there is a value")
		}
		return
	}
	if len(g.values) == 0 && g.what == "bool" {
		return
	}
	if v, ok := g.of.(*types.Var); ok && next == nil && c.isResult(v, in) {
		return // defer func() { err = f.Close() }()
	}
	if next == nil || c.mentions(next, g.of) == nil {
		c.report(a, "check", "look at %s in the statement after this one", g.name)
		return
	}
	if len(g.values) > 0 {
		c.used(g, next, in)
	}
}

func (c *checker) guardOf(a *ast.AssignStmt) (guard, bool) {
	g := guard{stmt: a}
	if len(a.Rhs) != 1 {
		return c.drops(a), false
	}
	if len(a.Lhs) == 1 {
		if _, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); !ok || !isError(c.typeOf(a.Rhs[0])) {
			return g, false
		}
		if call := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); c.TypesInfo.Types[call.Fun].IsType() || c.makesError(call) {
			return g, false // it makes an error, and does not fail
		}
		if !isBlank(a.Lhs[0]) && c.object(a.Lhs[0]) == nil {
			return g, false // into a field
		}
		g.what, g.of, g.name = "error", c.guardObject(a.Lhs[0]), nameOf(a.Lhs[0])
		return g, true
	}
	t, ok := c.typeOf(a.Rhs[0]).(*types.Tuple)
	if !ok {
		return g, false
	}
	n := t.Len() - 1
	switch last := t.At(n).Type(); {
	case isError(last):
		g.what = "error"
	case isBool(last):
		g.what = "bool"
	default:
		return g, false
	}
	g.of, g.name = c.guardObject(a.Lhs[n]), nameOf(a.Lhs[n])
	for i, l := range a.Lhs[:n] {
		if isBlank(l) {
			continue
		}
		if !c.hasNil(t.At(i).Type()) {
			continue
		}
		v, ok := c.object(l).(*types.Var)
		if !ok {
			c.report(l, "check", "this is nil when it fails: give it to a variable, look at %s, and then store it", g.what)
			continue
		}
		g.values = append(g.values, v)
	}
	return g, true
}

// makesError: err := fmt.Errorf(...)
func (c *checker) makesError(call *ast.CallExpr) bool {
	return c.neverNilExpr(call, nil)
}

// drops: _, _ = f(), g()
func (c *checker) drops(a *ast.AssignStmt) guard {
	for i, r := range a.Rhs {
		if _, ok := ast.Unparen(r).(*ast.CallExpr); ok && isBlank(a.Lhs[i]) && isError(c.typeOf(r)) {
			c.report(r, "check", "the error is dropped: return it, or do something about it")
		}
	}
	return guard{}
}

func (c *checker) guardObject(e ast.Expr) types.Object {
	if isBlank(e) {
		return nil
	}
	return c.object(e)
}

func nameOf(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return "it"
}

func (c *checker) isResult(v *types.Var, in []ast.Node) bool {
	for i := len(in); i > 0; i-- {
		if _, sig := c.function(in[:i]); sig != nil {
			for j := range sig.Results().Len() {
				if sig.Results().At(j) == v {
					return true
				}
			}
		}
	}
	return false
}

// used reports a use of a value where its guard may have failed.
func (c *checker) used(g guard, next ast.Stmt, in []ast.Node) {
	switch s := next.(type) {
	case *ast.ReturnStmt:
		n := len(s.Results) - 1
		if n >= 0 && c.object(s.Results[n]) == g.of {
			for _, r := range s.Results[:n] {
				for _, v := range g.values {
					if c.object(r) != v && c.mentions(r, v) != nil {
						c.report(r, "check", "%s may be nil here: look at %s first", v.Name(), g.name)
					}
				}
			}
			return // passes on both, and who calls looks
		}
	case *ast.IfStmt:
		if s.Init != nil && s.Init != ast.Stmt(g.stmt) {
			break
		}
		fails, holds := c.test(s.Cond, g)
		switch {
		case fails && c.terminates(s.Body.List):
			c.useIn(g, s.Body)
			return
		case fails && s.Else != nil:
			c.useOutside(g, s.Cond, s.Else, in)
			return
		case fails:
			c.report(s, "check", "after this, %s may still be nil: return here, or go on to the next one", g.values[0].Name())
			return
		case holds:
			c.useOutside(g, s.Cond, s.Body, in)
			return
		}
	case *ast.SwitchStmt:
		if s.Tag == nil && len(s.Body.List) > 0 {
			first, ok := s.Body.List[0].(*ast.CaseClause)
			if ok && len(first.List) == 1 {
				if fails, _ := c.test(first.List[0], g); fails && c.terminates(first.Body) {
					c.useIn(g, first)
					return
				}
			}
		}
	}
	want := "if " + g.name + " != nil { return ... }"
	if g.what == "bool" {
		want = "if !" + g.name + " { return ... }"
	}
	c.report(g.stmt, "check", "%s may be nil: write %s in the statement after this one", g.values[0].Name(), want)
}

// test says if a condition holds always when the guard fails, or only when it
// does not. The guard goes first, so that nothing uses a value before.
func (c *checker) test(cond ast.Expr, g guard) (fails, holds bool) {
	cond = ast.Unparen(cond)
	if b, ok := cond.(*ast.BinaryExpr); ok {
		switch b.Op {
		case token.LOR:
			fails, _ = c.test(b.X, g)
			return fails, false
		case token.LAND:
			_, holds = c.test(b.X, g)
			return false, holds
		}
	}
	if g.what == "error" {
		return c.holds(cond, token.ILLEGAL, token.NEQ, g.of), c.holds(cond, token.ILLEGAL, token.EQL, g.of)
	}
	if u, ok := cond.(*ast.UnaryExpr); ok && u.Op == token.NOT {
		return c.object(u.X) == g.of, false
	}
	return false, c.object(cond) == g.of
}

// useIn reports the first use of each value inside a node.
func (c *checker) useIn(g guard, n ast.Node) {
	for _, v := range g.values {
		if at := c.mentions(n, v); at != nil {
			c.report(at, "check", "%s is nil here: %s says that it failed", v.Name(), g.name)
		}
	}
}

// useOutside reports the first use of each value after its guard and out of
// where the guard says that it is there. In cond it goes after the guard.
func (c *checker) useOutside(g guard, cond, safe ast.Node, in []ast.Node) {
	fn, _ := c.function(in)
	if fn == nil {
		return
	}
	for _, v := range g.values {
		done := false
		walk(fn, func(n ast.Node, in []ast.Node) {
			id, ok := n.(*ast.Ident)
			if done || !ok || c.TypesInfo.Uses[id] != v || id.Pos() < g.stmt.End() || inside(cond, id.Pos()) || inside(safe, id.Pos()) {
				return
			}
			if a, ok := parent(in).(*ast.AssignStmt); ok && a.Tok == token.ASSIGN {
				for _, l := range a.Lhs {
					if l == ast.Expr(id) {
						done = true // it has another value from here
						return
					}
				}
			}
			done = true
			c.report(id, "check", "%s may be nil here: use it only where %s was looked at", v.Name(), g.name)
		})
	}
}
