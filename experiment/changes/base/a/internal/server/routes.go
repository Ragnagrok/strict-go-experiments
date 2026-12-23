package server

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"shop/internal/script"
)

// ServeHTTP answers a request. It does not use [http.ServeMux], which answers
// with a redirection or another status some paths that here are not found.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path, ok := split(r.URL)
	switch {
	case !ok:
	case r.Method == http.MethodPost && len(path) == 1 && path[0] == "run":
		s.serveRun(w, r)
		return
	case r.Method == http.MethodGet:
		s.serveGet(w, r, path)
		return
	}
	notFound(w)
}

// serveRun has the whole script before it runs any of it, however long the
// client takes to send it.
func (s *Server) serveRun(w http.ResponseWriter, r *http.Request) {
	text, err := io.ReadAll(r.Body)
	if err != nil {
		write(w, http.StatusBadRequest, "cannot read the script\n")
		return
	}
	answer, err := s.run(text)
	if err != nil {
		write(w, http.StatusInternalServerError, err.Error()+"\n")
		return
	}
	write(w, http.StatusOK, answer)
}

func (s *Server) serveGet(w http.ResponseWriter, r *http.Request, path []string) {
	if len(path) == 1 && path[0] == "stats" {
		write(w, http.StatusOK, s.stats())
		return
	}
	if len(path) == 3 && path[0] == "order" && path[2] == "wait" {
		c, n, err := script.ParseShow(path[1])
		if err != nil {
			writeAnswer(w, script.Answer{Err: err})
			return
		}
		writeAnswer(w, s.askWhenPlaced(r.Context(), c, n))
		return
	}
	words, ok := question(path)
	if !ok {
		notFound(w)
		return
	}
	c, err := script.ParseWords(words...)
	if err != nil {
		writeAnswer(w, script.Answer{Err: err})
		return
	}
	writeAnswer(w, s.ask(c))
}

// question is the command that a path asks for, if it does.
func question(path []string) (words []string, ok bool) {
	switch len(path) {
	case 1:
		switch path[0] {
		case "stock", "orders", "customers", "purchases":
			return path, true
		}
	case 2:
		switch path[0] {
		case "order":
			return []string{"show", path[1]}, true
		case "orders", "history", "balance", "report":
			return path, true
		}
	}
	return nil, false
}

// split returns the parts of a path, none of which may be empty.
func split(u *url.URL) (parts []string, ok bool) {
	for part := range strings.SplitSeq(strings.TrimPrefix(u.EscapedPath(), "/"), "/") {
		text, err := url.PathUnescape(part)
		if err != nil || text == "" {
			return nil, false
		}
		parts = append(parts, text)
	}
	return parts, true
}

func writeAnswer(w http.ResponseWriter, a script.Answer) {
	status := http.StatusOK
	if a.Err != nil {
		status = http.StatusBadRequest
	}
	write(w, status, a.String())
}

func notFound(w http.ResponseWriter) { write(w, http.StatusNotFound, "not found\n") }

func write(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, text) // if it fails, the client has gone
}
