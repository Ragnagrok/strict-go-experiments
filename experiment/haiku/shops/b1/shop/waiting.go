package shop

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// settle is the answer of a command that may free stock or give it back (receive, return, cancel): when it succeeds,
// the orders that wait are looked at, and what they write comes after its answer.
func (s *Shop) settle(answer string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return answer + s.placeWaiting(), nil
}

// placeWaiting places the orders that wait, from the one that began to wait first, each one that now has enough of every
// line. It reserves as place does, and keeps the prices it had when it began to wait. It writes a line for each one
// placed; one that still has not enough goes on waiting, and the next one is looked at.
func (s *Shop) placeWaiting() string {
	var queue []int // order numbers
	for i, o := range s.orders {
		if o.state == waiting {
			queue = append(queue, i+1)
		}
	}
	slices.SortFunc(queue, func(a, b int) int { return cmp.Compare(s.orders[a-1].waitedAt, s.orders[b-1].waitedAt) })
	var b strings.Builder
	for _, n := range queue {
		o := s.orders[n-1]
		if _, short := o.short(); short {
			continue
		}
		o.reserve()
		o.state = placed
		fmt.Fprintf(&b, "order %d placed\n", n)
	}
	return b.String()
}
