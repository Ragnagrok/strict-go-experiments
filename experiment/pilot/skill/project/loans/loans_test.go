package loans

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func answers(t *testing.T, input string) string {
	t.Helper()
	var out strings.Builder
	if err := Run(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestScripts(t *testing.T) {
	for _, c := range []struct{ name, input, want string }{
		{"the example", "book 1 Dune\nbook 2 Emma\n\nlend 1 Ana\nlist\n", "1 Dune lent to Ana\n2 Emma\n"},
		{"what is wrong", "lend 1 Ana\nbook 1 Dune\nbook 1 Emma\nreturn 1\nlend 0 Ana\nshelve 1\n",
			"error: no book 1\nerror: book 1 exists\nerror: book 1 is not lent\nerror: bad command\nerror: bad command\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := answers(t, c.input); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// With random books, list has one line for each different one.
func TestListsWhatIsAdded(t *testing.T) {
	for range 100 {
		var input strings.Builder
		different := map[int]bool{}
		for range rand.Intn(20) {
			n := 1 + rand.Intn(10)
			different[n] = true
			fmt.Fprintf(&input, "book %d T\n", n)
		}
		listed := 0
		for l := range strings.Lines(answers(t, input.String()+"list\n")) {
			if !strings.HasPrefix(l, "error") {
				listed++
			}
		}
		if listed != len(different) {
			t.Fatalf("%d listed, of %d:\n%s", listed, len(different), input.String())
		}
	}
}
