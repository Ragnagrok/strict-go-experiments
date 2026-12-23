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

type client struct {
	t   *testing.T
	url string
}

func start(t *testing.T, s *Server) client {
	t.Helper()
	server := httptest.NewServer(s)
	t.Cleanup(server.Close)
	return client{t, server.URL}
}

func (c client) run(script, want string) {
	c.t.Helper()
	r, err := http.Post(c.url+"/run", "text/plain", strings.NewReader(script))
	c.check("run "+script, r, err, http.StatusOK, want)
}

func (c client) get(path string, status int, want string) {
	c.t.Helper()
	r, err := http.Get(c.url + path)
	c.check(path, r, err, status, want)
}

func (c client) check(what string, r *http.Response, err error, status int, want string) {
	c.t.Helper()
	if err != nil {
		c.t.Error(err)
		return
	}
	defer r.Body.Close()
	got, err := io.ReadAll(r.Body)
	if err != nil || r.StatusCode != status || string(got) != want {
		c.t.Errorf("%s\ngot %d (%v):\n%s\nwant %d:\n%s", what, r.StatusCode, err, got, status, want)
	}
}

func TestAsk(t *testing.T) {
	c := start(t, New())
	c.run("product PEN Pen 2.00\nreceive PEN 5\norder \"Ana Paz\"\nadd 1 PEN 2\nplace 1\nplace 1\nfoo\n\n",
		"order 1\nerror: order 1 is placed\nerror: bad command\n")
	c.get("/stock", http.StatusOK, "PEN 5 (2 reserved)\n")
	c.get("/orders/draft", http.StatusOK, "")
	c.get("/balance/Ana%20Paz", http.StatusOK, "Ana Paz owes 4.00\n")
	c.get("/order/7", http.StatusBadRequest, "error: no order 7\n")
	c.get("/report/foo", http.StatusBadRequest, "error: bad command\n")
	c.get("/run", http.StatusNotFound, "not found\n")
	c.get("/stats", http.StatusOK, "requests 1\ncommands 7\nerrors 2\n1 bad command\n1 order 1 is placed\n")
}

func TestJournal(t *testing.T) {
	file := filepath.Join(t.TempDir(), "journal")
	restore := func() client {
		s, err := Restore(file)
		if err != nil {
			t.Fatal(err)
		}
		return start(t, s)
	}
	restore().run("product PEN Pen 2.00\nreceive PEN 5\nreceive INK 5\nstock\n", "error: no product INK\nPEN 5\n")
	c := restore()
	c.get("/stats", http.StatusOK, "requests 0\ncommands 0\nerrors 0\n")
	c.run("receive PEN 1", "")
	restore().get("/history/PEN", http.StatusOK, "+5 MAIN receive\n+1 MAIN receive\n")
}

func TestWait(t *testing.T) {
	c := start(t, New())
	c.run("product PEN Pen 2.00\norder Ana\nadd 1 PEN 1\nplace 1\n", "order 1\norder 1 waits for PEN\n")
	const lines = "\n  1 x PEN Pen 2.00 = 2.00\ntotal 2.00\n"

	begin := time.Now()
	c.get("/order/1/wait", http.StatusOK, "order 1 Ana: waiting"+lines)
	if waited := time.Since(begin); waited < maxWait {
		t.Errorf("answered after %v, with the order still waiting", waited)
	}

	done := make(chan struct{})
	begin = time.Now()
	go func() {
		defer close(done)
		c.get("/order/1/wait", http.StatusOK, "order 1 Ana: placed"+lines)
	}()
	c.run("receive PEN 1", "order 1 placed\n")
	<-done
	if waited := time.Since(begin); waited >= maxWait {
		t.Errorf("answered after %v, with the order already placed", waited)
	}
}
