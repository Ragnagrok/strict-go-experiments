// Command holes has what the rules do not see. It passes them, and each of
// these fails when it runs.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

type leaf struct{ name string }

type box struct{ Next *leaf }

type bag struct{ items []int }

func (b *bag) all() []int { return b.items }

func main() {
	args := os.Args[1:]
	if len(args) != 1 {
		return
	}
	switch args[0] {
	case "foreign": // a library gives a nil with no error or bool next to it
		fmt.Println(flag.Lookup("none").Name)
	case "decoded": // a library writes a nil in what it is given
		b := box{Next: &leaf{name: "x"}}
		if err := json.Unmarshal([]byte(`{"Next": null}`), &b); err != nil {
			return
		}
		fmt.Println(b.Next.name)
	case "capacity": // the places of a slice after its length
		fmt.Println(make([]*leaf, 0, 1)[:1][0].name)
	case "index": // as in Hago, the type of a slice does not say how long it is
		fmt.Println(strings.Fields("a b")[len(args)+1])
	case "division":
		fmt.Println(1 / (len(args) - 1))
	case "alias": // a slice that a method gives is still the one inside
		b := &bag{items: []int{1, 2}}
		got := b.all()
		got[0] = 0
		fmt.Println(1 / b.items[0])
	}
}
