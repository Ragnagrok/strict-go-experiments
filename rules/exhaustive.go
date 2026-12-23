package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// sealed says if an interface of this module has a method that only its
// package can write, so that all its variants are known.
func (c *checker) sealed(t types.Type) bool {
	n := c.ownNamed(t)
	if n == nil {
		return false
	}
	iface, ok := n.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for i := range iface.NumMethods() {
		if !iface.Method(i).Exported() {
			return true
		}
	}
	return false
}

// variants are the types of a sealed interface: its names, and if it is the
// pointer that has the methods.
func (c *checker) variants(t types.Type) map[*types.TypeName]bool {
	n := c.ownNamed(t)
	found := map[*types.TypeName]bool{}
	scope := n.Obj().Pkg().Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() || types.IsInterface(tn.Type()) {
			continue
		}
		v, ok := tn.Type().(*types.Named)
		if !ok {
			continue
		}
		var typ types.Type = v
		if v.TypeParams().Len() > 0 {
			if v.TypeParams().Len() != n.TypeArgs().Len() {
				continue
			}
			var targs []types.Type
			for i := range n.TypeArgs().Len() {
				targs = append(targs, n.TypeArgs().At(i))
			}
			inst, err := types.Instantiate(nil, v, targs, false)
			if err != nil {
				continue
			}
			typ = inst
		}
		iface := n.Underlying().(*types.Interface)
		if types.Implements(typ, iface) {
			found[tn] = false
		} else if types.Implements(types.NewPointer(typ), iface) {
			found[tn] = true
		}
	}
	return found
}

// exhaustive: a switch over a sealed interface, or over the constants of a
// type, has a case for each. A default does not stand for those left out.
func (c *checker) exhaustive(f *ast.File) {
	values := c.valueVariants()
	walk(f, func(n ast.Node, in []ast.Node) {
		switch n := n.(type) {
		case *ast.TypeSwitchStmt:
			c.typeSwitch(n)
		case *ast.SwitchStmt:
			c.enumSwitch(n)
		case *ast.UnaryExpr:
			if n.Op == token.AND && values[typeName(c.typeOf(n.X))] {
				c.report(n, "cases", "no switch has a case for a pointer to %s: use the value", c.name(c.typeOf(n.X)))
			}
		case *ast.CallExpr:
			c.toEnum(n)
			if c.builtin(n) == "new" && values[typeName(c.typeOf(n.Args[0]))] {
				c.report(n, "cases", "no switch has a case for a pointer to %s: use the value", c.name(c.typeOf(n.Args[0])))
			}
		}
	})
}

func typeName(t types.Type) *types.TypeName {
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Obj()
	}
	return nil
}

// valueVariants are those of the sealed interfaces of this package that are
// not pointers. A pointer to one is a variant too, that no switch would have.
func (c *checker) valueVariants() map[*types.TypeName]bool {
	all := map[*types.TypeName]bool{}
	scope := c.Pkg.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || !c.sealed(tn.Type()) {
			continue
		}
		for v, pointer := range c.variants(tn.Type()) {
			if !pointer {
				all[v] = true
			}
		}
	}
	return all
}

func (c *checker) typeSwitch(s *ast.TypeSwitchStmt) {
	var x ast.Expr
	switch a := s.Assign.(type) {
	case *ast.ExprStmt:
		x = a.X.(*ast.TypeAssertExpr).X
	case *ast.AssignStmt:
		x = a.Rhs[0].(*ast.TypeAssertExpr).X
	}
	t := c.typeOf(x)
	if !c.sealed(t) {
		if c.ownNamed(t) != nil {
			c.report(s, "cases", "%s is not sealed, and may have types that are not here: give it a method in small letters", c.name(t))
		} else if !hasDefault(s.Body) {
			c.report(s, "cases", "%s may be of any type: write a default", c.name(t))
		}
		return
	}
	missing := c.variants(t)
	for _, cl := range s.Body.List {
		for _, e := range cl.(*ast.CaseClause).List {
			ct := c.typeOf(e)
			if iface, ok := ct.Underlying().(*types.Interface); ok {
				for v, pointer := range missing {
					var vt types.Type = v.Type()
					if pointer {
						vt = types.NewPointer(vt)
					}
					if types.Implements(vt, iface) {
						delete(missing, v)
					}
				}
				continue
			}
			delete(missing, typeName(deref(ct)))
		}
	}
	var names []string
	for _, name := range c.ownNamed(t).Obj().Pkg().Scope().Names() { // in order
		for v, pointer := range missing {
			if v.Name() == name && pointer {
				names = append(names, "*"+name)
			} else if v.Name() == name {
				names = append(names, name)
			}
		}
	}
	if len(names) > 0 {
		c.report(s, "cases", "no case for %s", list(names))
	}
}

func hasDefault(b *ast.BlockStmt) bool {
	for _, cl := range b.List {
		if cc, ok := cl.(*ast.CaseClause); ok && cc.List == nil {
			return true
		}
	}
	return false
}

// constants are those of a type of this module, in its package: two or more
// make it an enumeration.
func (c *checker) constants(t types.Type) []*types.Const {
	n := c.ownNamed(t)
	if n == nil {
		return nil
	}
	if b, ok := n.Underlying().(*types.Basic); !ok || b.Info()&(types.IsInteger|types.IsString) == 0 {
		return nil
	}
	var all []*types.Const
	scope := n.Obj().Pkg().Scope()
	for _, name := range scope.Names() {
		if k, ok := scope.Lookup(name).(*types.Const); ok && types.Identical(k.Type(), n) {
			all = append(all, k)
		}
	}
	if len(all) < 2 {
		return nil
	}
	return all
}

func (c *checker) enumSwitch(s *ast.SwitchStmt) {
	if s.Tag == nil {
		return
	}
	given := map[string]bool{}
	for _, cl := range s.Body.List {
		for _, e := range cl.(*ast.CaseClause).List {
			if v := c.TypesInfo.Types[e].Value; v != nil {
				given[v.ExactString()] = true
			}
		}
	}
	var names []string
	for _, k := range c.constants(c.typeOf(s.Tag)) {
		if !given[k.Val().ExactString()] {
			names = append(names, k.Name())
		}
	}
	if len(names) > 0 {
		c.report(s, "cases", "no case for %s", list(names))
	}
}

// toEnum: State(word) may be none of its constants.
func (c *checker) toEnum(call *ast.CallExpr) {
	tv := c.TypesInfo.Types[call.Fun]
	if !tv.IsType() || len(call.Args) != 1 || c.constants(tv.Type) == nil {
		return
	}
	v := c.TypesInfo.Types[call].Value
	if v == nil {
		c.report(call, "cases", "this may be none of the constants of %s: write a switch that gives one, or a false", c.name(tv.Type))
		return
	}
	for _, k := range c.constants(tv.Type) {
		if constant.Compare(k.Val(), token.EQL, v) {
			return
		}
	}
	c.report(call, "cases", "%s is none of the constants of %s", v, c.name(tv.Type))
}

// panics: only the default of a switch that has every case may panic, and a
// type assertion says if it was so.
func (c *checker) panics(f *ast.File) {
	walk(f, func(n ast.Node, in []ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			if c.builtin(n) == "panic" && !inDefault(in) {
				c.report(n, "panic", "return an error: panic is only for the default of a switch that has every case")
			}
		case *ast.TypeAssertExpr:
			if n.Type != nil && !c.commaOk(n) {
				c.report(n, "panic", "this panics if it is of another type: write v, ok := x.(T), or a switch")
			}
		}
	})
}

func inDefault(in []ast.Node) bool {
	for i := len(in) - 1; i >= 0; i-- {
		switch s := in[i].(type) {
		case *ast.FuncLit:
			return false
		case *ast.CaseClause:
			return s.List == nil && i >= 2 && switches(in[i-2])
		}
	}
	return false
}

// switches: with a tag, or on a type. One of conditions covers nothing.
func switches(n ast.Node) bool {
	switch s := n.(type) {
	case *ast.TypeSwitchStmt:
		return true
	case *ast.SwitchStmt:
		return s.Tag != nil
	}
	return false
}

// anys: no type that can be anything, but in the last arguments of a function
// (args ...any), which go to fmt, and in constraints.
func (c *checker) anys(f *ast.File) {
	for _, imp := range f.Imports {
		if imp.Path.Value == `"reflect"` || imp.Path.Value == `"unsafe"` {
			c.report(imp, "any", "%s goes around the types", imp.Path.Value)
		}
	}
	walk(f, func(n ast.Node, in []ast.Node) {
		e, ok := n.(ast.Expr)
		if !ok || !c.TypesInfo.Types[e].IsType() {
			return
		}
		switch t := n.(type) {
		case *ast.Ident:
			if c.TypesInfo.Uses[t] != types.Universe.Lookup("any") {
				return
			}
		case *ast.InterfaceType:
			if len(t.Methods.List) > 0 {
				return
			}
		default:
			return
		}
		if _, ok := parent(in).(*ast.Ellipsis); ok || inConstraint(in) {
			return
		}
		c.report(n, "any", "any says nothing: write the type, a sealed interface with its variants, or a type parameter")
	})
}

func inConstraint(in []ast.Node) bool {
	for i := len(in) - 1; i > 1; i-- {
		list, ok := in[i].(*ast.FieldList)
		if !ok {
			continue
		}
		switch p := in[i-1].(type) {
		case *ast.FuncType:
			return p.TypeParams == list
		case *ast.TypeSpec:
			return p.TypeParams == list
		}
	}
	return false
}
