package core

import (
	"fmt"
	"os"      // want "[effects] os is out"
	"reflect" // want "[any]"
	"slices"
	"sort"
	"sync"
	"time"

	"example.com/bad/clock" // want "[effects] example.com/bad/clock says"
)

var counter = 0
var cache = map[string]int{}
var later map[string]int        // want "[globals] later has no value"
var Table = []int{1, 2}         // want "[globals] another package can change"
var single = &plain{a: 1, b: 2} // want "[globals] what single points to"

func count() int {
	counter++      // want "[globals] counter changes"
	cache["a"] = 1 // want "[globals] cache changes"
	p := &counter  // want "[globals] counter changes"
	c := cache     // want "[globals] cache goes where"
	return *p + len(c)
}

func effects() {
	fmt.Println(time.Now(), clock.Now()) // want "[effects] fmt.Println" "[effects] time.Now"
	f := time.Now                        // want "[effects] time.Now"
	fmt.Sprint(os.Args, reflect.TypeOf(f))
}

type book struct {
	lines []int
	stock map[string]int
}

func (b book) sell(k string) {
	b.stock[k]-- // want "[mutation] this changes what b shares"
}

func change(xs []int, m map[string]int, b book) {
	xs[0] = 1                    // want "[mutation] this changes what xs"
	delete(m, "a")               // want "[mutation] delete changes what m"
	sort.Ints(xs)                // want "[mutation] sort.Ints changes what xs"
	slices.Sort(b.lines)         // want "[mutation] slices.Sort changes what b"
	b.lines = append(b.lines, 1) // want "[mutation] append may write in what b"
	ys := xs[1:]
	ys[0] = 2 // want "[mutation] this changes what ys"
	for _, l := range [][]int{xs} {
		fmt.Sprint(l)
	}
}

func rows(grid [][]int) {
	for _, r := range grid {
		r[0] = 1 // want "[mutation] this changes what r"
	}
}

func fails(x any) int { // want "[any]"
	if x == nil {
		panic("nil") // want "[panic] return an error"
	}
	return x.(int) // want "[panic] this panics"
}

func hidden(m map[string]interface{}) {} // want "[any]"

type box struct{ n int }

func races(m map[string]int) int {
	total := 0
	b := &box{n: 1}
	var wg sync.WaitGroup
	wg.Go(func() {
		total++    // want "[goroutine] total changes"
		m["a"] = 1 // want "[goroutine] m, a map[string]int, is shared" "[mutation]"
		b.n++      // want "[goroutine] b, a *box, is shared"
	})
	go func(m map[string]int) {}(m) // want "[goroutine] a map[string]int is shared"
	wg.Wait()
	return total
}
