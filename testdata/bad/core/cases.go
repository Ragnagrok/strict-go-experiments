package core

import "example.com/bad/sealed"

type Open interface{ Area() int }

func area(s sealed.Shape) int {
	switch s := s.(type) { // want "[cases] no case for *Group, Square"
	case sealed.Circle:
		return s.R
	default:
		return 0
	}
}

func open(s Open) int {
	switch s.(type) { // want "[cases] Open is not sealed"
	default:
		return s.Area()
	}
}

func state(s sealed.State) string {
	switch s { // want "[cases] no case for Shipped"
	case sealed.Draft:
		return "draft"
	case sealed.Placed:
		return "placed"
	default:
		return "?"
	}
}

func parse(n int, w string) (sealed.State, sealed.Color) {
	return sealed.State(n), sealed.Color(w) // want "[cases] this may be none" "[cases] this may be none"
}

func seven() sealed.State { return sealed.State(7) } // want "is none of the constants"

type tree interface{ isTree() }
type leaf struct{ n int }
type node struct{ l, r tree }

func (leaf) isTree() {}
func (node) isTree() {}

func byPointer() tree {
	return &leaf{n: 1} // want "[cases] no switch has a case for a pointer to leaf"
}

func which(t tree) int {
	switch t := t.(type) { // want "no case for node"
	case leaf:
		return t.n
	}
	return 0
}

type option[T any] interface{ isOption() }
type some[T any] struct{ v T }
type none[T any] struct{}

func (some[T]) isOption() {}
func (none[T]) isOption() {}

func get(o option[int]) int {
	switch o := o.(type) { // want "no case for none"
	case some[int]:
		return o.v
	}
	return 0
}
