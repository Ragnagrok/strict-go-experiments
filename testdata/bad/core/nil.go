package core

import (
	"errors"
	"fmt"
	"strconv"
)

type item struct {
	name  string
	price int
	next  *item
}

type plain struct{ a, b int }

func find() *item           { return nil } // want "[nil] nil as *item"
func table() map[string]int { return nil } // want "[nil] nil as map"
func names() []string       { return nil }

func zeros() {
	var p *item          // want "[nil] p starts as nil"
	var m map[string]int // want "[nil] m starts as nil"
	var i item           // want "[nil] i starts as nil"
	var ok plain
	var f func() // want "[nil] f starts as nil"
	fmt.Sprint(p, m, i, ok, f)
	q := new(item)        // want "[nil] new makes"
	s := make([]*item, 3) // want "[nil] the slice starts full"
	r := make([]*item, 0, 3)
	a := [2]*item{}                // want "[nil] the array has places"
	l := item{name: "x", price: 1} // want "[fields] item without next"
	z := plain{a: 1}               // want "[fields] plain without b"
	fmt.Sprint(q, s, r, a, l, z)
}

func named() (p *item, err error) { // want "[nil] the result p starts as nil"
	return
}

func index(m map[string]*item) string {
	return m["a"].name // want "[nil] a key that is not there"
}

func nested(m map[string]map[string]int) {
	mm := map[string]map[string]int{"a": m["a"]} // want "[nil] a key that is not there"
	mm["b"]["c"] = 1                             // want "[nil] a key that is not there"
}

func receive(ch chan *item) string {
	p := <-ch // want "[nil] a closed channel"
	return p.name
}

func zero[T any]() T {
	var z T // want "[nil] z starts as nil"
	return z
}

func maybeNil(s string) (*item, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return nil, err // want "[nil] nil as *item"
	}
	return &item{name: s, price: n, next: &item{name: "", price: 0, next: find()}}, nil
}

func halfFail(ok bool) (item, bool) {
	return item{}, ok // want "[fields] item without name, price, next"
}

func perhaps(b bool) error {
	if b {
		return errors.New("b")
	}
	return nil
}

func wraps(b bool) (*item, error) {
	return nil, perhaps(b) // want "[nil] nil as *item"
}
