package core

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
)

func load(s string) (*item, error) {
	if s == "" {
		return nil, errors.New("empty")
	}
	return &item{name: s, price: 1, next: &item{name: s, price: 2, next: find()}}, nil
}

func lookup(m map[string]*item, k string) (*item, bool) {
	v, ok := m[k]
	return v, ok
}

func drops(w *bufio.Writer) {
	load("a")                 // want "[check] the error is dropped"
	_, _ = load("a")          // want "[check] the error is dropped"
	_ = perhaps(true)         // want "[check] the error is dropped"
	defer perhaps(true)       // want "[check] the error is dropped"
	n, _ := strconv.Atoi("1") // want "[check] the error is dropped"
	fmt.Fprintln(w, n)
	w.Flush() // want "[check] the error is dropped"
}

func late() string {
	v, err := load("a") // want "[check] look at err in the statement after"
	s := v.name
	if err != nil {
		return ""
	}
	return s
}

func lost() error {
	err := perhaps(true) // want "[check] look at err in the statement after"
	fmt.Sprint("x")
	return err
}

func goesOn() string {
	v, err := load("a")
	if err != nil { // want "[check] after this, v may still be nil"
		fmt.Sprint(err)
	}
	return v.name
}

func inside() string {
	v, err := load("a")
	if err != nil {
		return v.name // want "[check] v is nil here"
	}
	return v.name
}

func outside(m map[string]*item) string {
	v, ok := m["a"]
	if ok {
		fmt.Sprint(v.name)
	}
	return v.name // want "[check] v may be nil here"
}

func inElse(m map[string]*item) string {
	if v, ok := m["a"]; ok {
		return v.name
	} else {
		return v.name // want "[check] v may be nil here"
	}
}

func notFirst(m map[string]*item) bool {
	v, ok := m["a"] // want "[check] v may be nil: write if !ok"
	if v.price > 0 && ok {
		return true
	}
	return false
}

func ignored(m map[string]*item) string {
	v, _ := m["a"] // want "[check] v is nil when there is none"
	return v.name
}

type holder struct{ it *item }

func field(h *holder) error {
	var err error
	h.it, err = load("a") // want "[check] this is nil when it fails"
	if err != nil {
		return err
	}
	return nil
}

func name(i *item, err error) string { return i.name }

func passes() string {
	return name(load("a")) // want "[check] what may fail goes into another call"
}

func priceOf(m map[string]int) int {
	return m["a"] // want "[check] a key that is not there gives a zero"
}

func droppedOk(m map[string]int) int {
	v, _ := m["a"] // want "[check] the bool is dropped"
	return v
}

func reserve(m map[string]int, k string) bool {
	v, ok := m[k]
	return ok && v > 0
}

func droppedBool(m map[string]int) {
	reserve(m, "a") // want "[check] the bool is dropped"
}
