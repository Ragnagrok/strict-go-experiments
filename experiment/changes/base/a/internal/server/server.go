// Package server keeps one shop and answers many clients at once, by HTTP.
package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"shop/internal/journal"
	"shop/internal/script"
	"shop/internal/shop"
	"shop/internal/tally"
)

// maxWait is how long a client waits for an order.
const maxWait = 2 * time.Second

// Server is a shop with its clients. What a client asks for runs with mu held,
// from its first line to its last, but nothing that depends on how fast the
// client is.
type Server struct {
	mu       sync.Mutex
	runner   script.Runner // guarded by mu, with its shop
	requests int           // guarded by mu; the scripts that ran
	ran      tally.Tally   // of those scripts; read with mu held, to have whole ones
	changed  chan struct{} // guarded by mu; closed, and another made, after each script
}

// New is a server of an empty shop, which it does not keep in any file.
func New() *Server {
	return &Server{runner: script.Runner{Shop: shop.New()}, changed: make(chan struct{})}
}

// Restore is a server that goes on from the journal of a file, and keeps there
// what happens.
func Restore(file string) (*Server, error) {
	s := New()
	j, err := journal.Open(file, func(line string) bool {
		c, err := script.Parse(line)
		if err != nil || !c.Changes {
			return false
		}
		c.Run(s.runner.Shop) // an error is the same that it answered then
		return true
	})
	if err != nil {
		return nil, err
	}
	s.runner.Save = j.Append
	return s, nil
}

// Serve answers at a port of this machine until it fails. When it is ready for
// clients, it says so on w.
func (s *Server) Serve(port string, w io.Writer) error {
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "ready"); err != nil {
		return err
	}
	server := http.Server{Handler: s, DisableGeneralOptionsHandler: true}
	return server.Serve(listener)
}

// run runs a script, with nothing of others in between, and returns what it
// writes.
func (s *Server) run(text []byte) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out strings.Builder
	err := s.runner.Run(bytes.NewReader(text), func(a script.Answer) error {
		s.ran.Add(a.Err)
		out.WriteString(a.String())
		return nil
	})
	s.requests++
	close(s.changed)
	s.changed = make(chan struct{})
	return out.String(), err
}

// ask runs a command that only asks.
func (s *Server) ask(c script.Command) script.Answer {
	s.mu.Lock()
	defer s.mu.Unlock()
	return c.Run(s.runner.Shop)
}

// askWhenPlaced runs a command that asks for an order once it does not wait, or
// after some time even if it does. It returns before if the client goes away.
func (s *Server) askWhenPlaced(ctx context.Context, c script.Command, n shop.OrderNumber) script.Answer {
	ctx, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()
	for {
		s.mu.Lock()
		answer, waits, changed := c.Run(s.runner.Shop), s.runner.Shop.IsWaiting(n), s.changed
		s.mu.Unlock()
		if !waits {
			return answer
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return s.ask(c)
		}
	}
}

func (s *Server) stats() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	commands, errors := s.ran.Totals()
	return fmt.Sprintf("requests %d\ncommands %d\nerrors %d\n%s", s.requests, commands, errors, s.ran.Errors())
}
