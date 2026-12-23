// Package rules has the rules of strict Go, as one analyzer. A rule never
// guesses what a program does: what it cannot check, it forbids, and its
// message says what to write instead. Tests are not checked.
package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer is every rule.
var Analyzer = &analysis.Analyzer{
	Name:      "strict",
	Doc:       "check a strict subset of Go",
	Run:       run,
	FactTypes: []analysis.Fact{new(neverNil), new(hasEffects)},
}

// neverNil is of a function whose last result, an error, is never nil.
type neverNil struct{}

func (*neverNil) AFact()         {}
func (*neverNil) String() string { return "neverNil" }

// hasEffects is of a package that says //strict:io.
type hasEffects struct{}

func (*hasEffects) AFact()         {}
func (*hasEffects) String() string { return "hasEffects" }

type checker struct {
	*analysis.Pass
	module string
	files  []*ast.File // without the tests
	decls  map[*types.Func]*ast.FuncDecl
	never  map[*types.Func]bool
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Module == nil || pass.Module.Path == "" || pass.Module.Path == "std" {
		return nil, nil
	}
	c := &checker{Pass: pass, module: pass.Module.Path,
		decls: map[*types.Func]*ast.FuncDecl{}, never: map[*types.Func]bool{}}
	for _, f := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(f.FileStart).Filename, "_test.go") {
			continue
		}
		c.files = append(c.files, f)
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				if fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func); ok {
					c.decls[fn] = fd
				}
			}
		}
	}
	for fn := range c.decls {
		if c.neverNilFunc(fn) {
			pass.ExportObjectFact(fn, new(neverNil))
		}
	}
	c.effects()
	c.globals()
	for _, f := range c.files {
		c.nils(f)
		c.checked(f)
		c.exhaustive(f)
		c.panics(f)
		c.anys(f)
		c.mutation(f)
		c.goroutines(f)
	}
	return nil, nil
}

func (c *checker) report(at ast.Node, rule, format string, args ...any) {
	c.Report(analysis.Diagnostic{Pos: at.Pos(), Category: rule,
		Message: "[" + rule + "] " + sprintf(format, args...)})
}

// own says if a package is of the module that is checked.
func (c *checker) own(p *types.Package) bool {
	if p == nil {
		return false
	}
	path, _, _ := strings.Cut(p.Path(), " [")
	return p == c.Pkg || path == c.module || strings.HasPrefix(path, c.module+"/")
}

func (c *checker) typeOf(e ast.Expr) types.Type { return c.TypesInfo.TypeOf(e) }

func (c *checker) ownNamed(t types.Type) *types.Named {
	if n, ok := types.Unalias(t).(*types.Named); ok && c.own(n.Obj().Pkg()) {
		return n
	}
	return nil
}

var errorType = types.Universe.Lookup("error").Type()

func isError(t types.Type) bool { return t != nil && types.Identical(t, errorType) }

func isBool(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsBoolean != 0
}

// hasNil says if the zero value of a type is nil, or has one inside, that can
// break what uses it. The nil of a slice does not, and that of an error is how
// Go says that there is none. A struct of another module takes care of its own.
func (c *checker) hasNil(t types.Type) bool { return c.hasNilIn(t, map[types.Type]bool{}) }

func (c *checker) hasNilIn(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if t == nil || seen[t] || isError(t) {
		return false
	}
	seen[t] = true
	if tp, ok := t.(*types.TypeParam); ok {
		return c.paramHasNil(tp, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Map, *types.Chan, *types.Signature, *types.Interface:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Array:
		return u.Len() > 0 && c.hasNilIn(u.Elem(), seen)
	case *types.Struct:
		if n, ok := t.(*types.Named); ok && !c.own(n.Obj().Pkg()) {
			return false
		}
		for i := range u.NumFields() {
			if c.hasNilIn(u.Field(i).Type(), seen) {
				return true
			}
		}
	}
	return false
}

// paramHasNil is false only when the constraint lists its types and none has.
func (c *checker) paramHasNil(tp *types.TypeParam, seen map[types.Type]bool) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok {
		return true
	}
	for i := range iface.NumEmbeddeds() {
		var terms []types.Type
		switch e := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Union:
			for j := range e.Len() {
				terms = append(terms, e.Term(j).Type())
			}
		case *types.Named:
			if in, ok := e.Underlying().(*types.Interface); ok && in.NumEmbeddeds() == 1 {
				if u, ok := in.EmbeddedType(0).(*types.Union); ok {
					for j := range u.Len() {
						terms = append(terms, u.Term(j).Type())
					}
				}
			}
		}
		none := len(terms) > 0
		for _, t := range terms {
			none = none && !c.hasNilIn(t, seen)
		}
		if none {
			return false
		}
	}
	return true
}

// callee is the function or method that a call names, if it names one.
func (c *checker) callee(call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	var id *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return nil
	}
	fn, _ := c.TypesInfo.Uses[id].(*types.Func)
	if fn == nil {
		return nil
	}
	return fn.Origin()
}

// foreign says if a call is to a function of another module.
func (c *checker) foreign(call *ast.CallExpr) bool {
	fn := c.callee(call)
	return fn != nil && fn.Pkg() != nil && !c.own(fn.Pkg())
}

// isCall says if a call is to one of the functions of a package.
func (c *checker) isCall(call *ast.CallExpr, pkg string, names ...string) bool {
	fn := c.callee(call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != pkg || fn.Signature().Recv() != nil {
		return false
	}
	for _, n := range names {
		if fn.Name() == n || strings.HasSuffix(n, "*") && strings.HasPrefix(fn.Name(), n[:len(n)-1]) {
			return true
		}
	}
	return false
}

func (c *checker) builtin(call *ast.CallExpr) string {
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if b, ok := c.TypesInfo.Uses[id].(*types.Builtin); ok {
			return b.Name()
		}
	}
	return ""
}

func (c *checker) object(e ast.Expr) types.Object {
	if id, ok := ast.Unparen(e).(*ast.Ident); ok {
		return c.TypesInfo.ObjectOf(id)
	}
	return nil
}

func isBlank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}

func (c *checker) isNil(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = c.TypesInfo.Uses[id].(*types.Nil)
	return ok
}

// commaOk says if an expression gives a value and a bool: v, ok := m[k].
func (c *checker) commaOk(e ast.Expr) bool {
	_, ok := c.typeOf(e).(*types.Tuple)
	return ok
}

// mentions says where a node uses an object first, or nil.
func (c *checker) mentions(n ast.Node, o types.Object) *ast.Ident {
	var at *ast.Ident
	if o == nil {
		return nil
	}
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && at == nil && c.TypesInfo.Uses[id] == o {
			at = id
		}
		return at == nil
	})
	return at
}

// walk visits every node with those that it is in, the nearest last.
func walk(root ast.Node, visit func(n ast.Node, in []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		visit(n, stack)
		stack = append(stack, n)
		return true
	})
}

func parent(in []ast.Node) ast.Node {
	for i := len(in) - 1; i >= 0; i-- {
		if _, ok := in[i].(*ast.ParenExpr); !ok {
			return in[i]
		}
	}
	return nil
}

// function is the nearest function that a node is in, and its signature.
func (c *checker) function(in []ast.Node) (ast.Node, *types.Signature) {
	for i := len(in) - 1; i >= 0; i-- {
		switch f := in[i].(type) {
		case *ast.FuncLit:
			s, _ := c.typeOf(f).(*types.Signature)
			return f, s
		case *ast.FuncDecl:
			if fn, ok := c.TypesInfo.Defs[f.Name].(*types.Func); ok {
				return f, fn.Signature()
			}
		}
	}
	return nil, nil
}

func inside(n ast.Node, pos token.Pos) bool { return n != nil && n.Pos() <= pos && pos < n.End() }

// terminates says if what comes after some statements is never reached.
func (c *checker) terminates(list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}
	switch s := list[len(list)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	case *ast.BlockStmt:
		return c.terminates(s.List)
	case *ast.IfStmt:
		if s.Else == nil {
			return false
		}
		return c.terminates(s.Body.List) && c.terminates([]ast.Stmt{s.Else})
	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		return ok && (c.builtin(call) == "panic" || c.isCall(call, "os", "Exit") || c.isCall(call, "log", "Fatal*"))
	}
	return false
}
