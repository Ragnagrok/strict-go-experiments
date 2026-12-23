package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// client asks a server that ends with the test.
type client struct {
	t   *testing.T
	url string
}

func start(t *testing.T, s *Server) client {
	t.Helper()
	h := httptest.NewServer(s)
	t.Cleanup(h.Close)
	return client{t: t, url: h.URL}
}

func (c client) read(r *http.Response, err error) (int, string) {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return r.StatusCode, string(body)
}

func (c client) run(script, want string) {
	c.t.Helper()
	status, got := c.read(http.Post(c.url+"/run", "text/plain", strings.NewReader(script)))
	if status != http.StatusOK || got != want {
		c.t.Errorf("%q answers %d %q; want 200 %q", script, status, got, want)
	}
}

func (c client) get(path string, wantStatus int, want string) {
	c.t.Helper()
	status, got := c.read(http.Get(c.url + path))
	if status != wantStatus || got != want {
		c.t.Errorf("%s answers %d %q; want %d %q", path, status, got, wantStatus, want)
	}
}

func open(t *testing.T, path string) *Server {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAsks(t *testing.T) {
	c := start(t, New())
	c.run("product PEN Pen 2.00\n# nothing\norder \"Ana Paz\"\nadd 1 PEN 2\nplace 9\nhello", "order 1\nerror: no order 9\nerror: bad command\n")
	c.get("/order/1", 200, "order 1 Ana Paz: draft\n  2 x PEN Pen 2.00 = 4.00\ntotal 4.00\n")
	c.get("/orders/draft", 200, "1 Ana Paz draft 4.00\n")
	c.get("/balance/Ana%20Paz", 200, "Ana Paz owes nothing\n")
	c.get("/order/7", 400, "error: no order 7\n")
	c.get("/order", 404, "not found\n")
	c.get("/stats", 200, "requests 1\ncommands 5\nerrors 2\n1 bad command\n1 no order 9\n")
}

func TestStartsAgainFromItsJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal")
	c := start(t, open(t, path))
	c.run("product PEN Pen 2.00\nstock\nreceive PEN 5\nreceive INK 5\nhello", "PEN 0\nerror: no product INK\nerror: bad command\n")

	c = start(t, open(t, path))
	c.get("/stock", 200, "PEN 5\n")
	c.get("/stats", 200, "requests 0\ncommands 0\nerrors 0\n")
}

func TestWaitsForAnOrder(t *testing.T) {
	c := start(t, New())
	c.run("product PEN Pen 2.00\norder Ana\nadd 1 PEN 1\nplace 1", "order 1\norder 1 waits for PEN\n")

	began := time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.get("/order/1/wait", 200, "order 1 Ana: placed\n  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n")
	}()
	time.Sleep(50 * time.Millisecond) // so that it is already waiting
	c.run("receive PEN 1", "order 1 placed\n")
	<-done
	if took := time.Since(began); took >= longestWait {
		t.Errorf("it waited for %s", took)
	}
}
