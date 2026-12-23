package server

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"shop/internal/script"
)

// askedAlone are the paths of one word that write what the command of the same name does.
var askedAlone = map[string]bool{"stock": true, "orders": true, "customers": true, "purchases": true}

// askedWith are the commands of the paths of two words, by the first. The second is their argument.
var askedWith = map[string]string{
	"orders":  "orders",
	"order":   "show",
	"history": "history",
	"balance": "balance",
	"report":  "report",
}

// ServeHTTP answers a client.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := words(r.URL)
	switch {
	case r.Method == http.MethodPost && len(path) == 1 && path[0] == "run":
		// All of it is read before the shop is locked, since a client may be slow to send it.
		text, err := io.ReadAll(r.Body)
		if err != nil {
			write(w, http.StatusBadRequest, []string{"cannot read the script"})
			return
		}
		write(w, http.StatusOK, s.run(string(text)))
	case r.Method == http.MethodGet && len(path) == 1 && path[0] == "stats":
		write(w, http.StatusOK, s.stats())
	case r.Method == http.MethodGet && len(path) == 3 && path[0] == "order" && path[2] == "wait":
		s.waitForOrder(r.Context(), path[1])
		s.answer(w, script.Line("show", path[1]))
	case r.Method == http.MethodGet:
		line, ok := asked(path)
		if !ok {
			writeNotFound(w)
			return
		}
		s.answer(w, line)
	default:
		writeNotFound(w)
	}
}

// asked is the command that a path asks for, if it is of one.
func asked(path []string) (string, bool) {
	if len(path) == 1 {
		return path[0], askedAlone[path[0]]
	}
	if len(path) != 2 {
		return "", false
	}
	command, ok := askedWith[path[0]]
	return script.Line(command, path[1]), ok
}

// words are those between the slashes of a path, or none if one of them is empty.
func words(u *url.URL) []string {
	var words []string
	for part := range strings.SplitSeq(strings.TrimPrefix(u.EscapedPath(), "/"), "/") {
		word, err := url.PathUnescape(part)
		if err != nil || word == "" {
			return nil
		}
		words = append(words, word)
	}
	return words
}

// answer writes what a command that changes nothing does.
func (s *Server) answer(w http.ResponseWriter, line string) {
	lines := s.ask(line)
	status := http.StatusOK
	if _, ok := script.ErrorIn(lines); ok {
		status = http.StatusBadRequest
	}
	write(w, status, lines)
}

func writeNotFound(w http.ResponseWriter) {
	write(w, http.StatusNotFound, []string{"not found"})
}

func write(w http.ResponseWriter, status int, lines []string) {
	var text strings.Builder
	for _, line := range lines {
		text.WriteString(line + "\n")
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	if _, err := io.WriteString(w, text.String()); err != nil {
		return // the client has gone
	}
}
