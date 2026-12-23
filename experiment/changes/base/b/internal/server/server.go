// Package server answers by HTTP the many clients of one shop.
//
//strict:io
package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"shop/internal/journal"
	"shop/internal/script"
	"shop/internal/shop"
	"shop/internal/tally"
)

// longestWait is how long a client waits for an order.
const longestWait = 2 * time.Second

// Server is a shop, and what its clients have asked for. It has to be locked for anything that is done with either.
type Server struct {
	mu       sync.Mutex
	shop     *shop.Shop
	keep     script.Keep
	changed  chan struct{} // closed, and another put in its place, after each script
	requests int
	commands int
	failed   int
	errors   *tally.Tally
}

// New is the server of a shop that starts empty and is not saved.
func New() *Server {
	return serverOf(shop.New(), script.Unkept)
}

// Open is the server of the shop that a journal has, which goes on in it.
func Open(path string) (*Server, error) {
	s := shop.New()
	j, err := journal.Open(path, func(line string) bool { return script.Redo(s, line) })
	if err != nil {
		return nil, err
	}
	return serverOf(s, j.Keep), nil
}

func serverOf(s *shop.Shop, keep script.Keep) *Server {
	return &Server{
		mu:       sync.Mutex{},
		shop:     s,
		keep:     keep,
		changed:  make(chan struct{}),
		requests: 0,
		commands: 0,
		failed:   0,
		errors:   tally.New(),
	}
}

// run does the commands of a script, with none of another in between, and gives what they write.
func (s *Server) run(text string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var lines []string
	for line := range script.Commands(text) {
		answer := script.Run(s.shop, line, s.keep)
		s.commands++
		if text, ok := script.ErrorIn(answer); ok {
			s.failed++
			s.errors.Add(text)
		}
		lines = append(lines, answer...)
	}
	s.requests++
	close(s.changed)
	s.changed = make(chan struct{})
	return lines
}

// ask gives what a command that changes nothing writes.
func (s *Server) ask(line string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return script.Run(s.shop, line, script.Unkept)
}

// waitForOrder waits until an order is not waiting any more, but not for too long, nor after the client has gone.
func (s *Server) waitForOrder(client context.Context, number string) {
	ctx, cancel := context.WithTimeout(client, longestWait)
	defer cancel()
	for {
		changed, waits := s.orderWaits(number)
		if !waits {
			return
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return
		}
	}
}

// orderWaits says if an order is waiting, and gives what will be closed when that may be no longer so.
func (s *Server) orderWaits(number string) (<-chan struct{}, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.changed, script.OrderWaits(s.shop, number)
}

// stats say what the clients have asked for.
func (s *Server) stats() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{
		fmt.Sprintf("requests %d", s.requests),
		fmt.Sprintf("commands %d", s.commands),
		fmt.Sprintf("errors %d", s.failed),
	}, s.errors.Lines()...)
}
