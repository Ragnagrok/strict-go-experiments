package rules

import (
	"fmt"
	"go/types"
	"strings"
)

func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }

// name writes a type as the package that is checked would.
func (c *checker) name(t types.Type) string { return types.TypeString(t, types.RelativeTo(c.Pkg)) }

func list(names []string) string { return strings.Join(names, ", ") }

func deref(t types.Type) types.Type {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}
