// Shop runs the commands of its standard input or, with arguments, the scripts of those files at the same time, or a
// server for many clients.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"

	"shop/internal/batch"
	"shop/internal/script"
	"shop/internal/server"
	"shop/internal/shop"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	switch {
	case len(args) == 0:
		return interpret(in, out)
	case args[0] == "serve":
		return serve(args[1:], out)
	default:
		w := bufio.NewWriter(out)
		return errors.Join(writeLines(w, batch.Run(args)), w.Flush())
	}
}

// interpret answers the commands of a shop until there are no more.
func interpret(in io.Reader, out io.Writer) error {
	s, r, w := shop.New(), bufio.NewReader(in), bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return errors.Join(err, w.Flush())
		}
		if err := writeLines(w, script.Run(s, strings.TrimSuffix(line, "\n"), script.Unkept)); err != nil {
			return err
		}
		if err != nil {
			return w.Flush()
		}
		if r.Buffered() == 0 { // whoever writes the commands may be waiting for the answers
			if err := w.Flush(); err != nil {
				return err
			}
		}
	}
}

func writeLines(out io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	return nil
}

// serve answers clients at a port until it is stopped. The port is taken before the journal is opened, so that a second
// server started by mistake does not touch the journal of the first.
func serve(args []string, out io.Writer) error {
	if len(args) != 1 && len(args) != 2 {
		return errors.New("usage: run serve PORT [FILE]")
	}
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", args[0]))
	if err != nil {
		return err
	}
	s := server.New()
	if len(args) == 2 {
		s, err = server.Open(args[1])
		if err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(out, "ready"); err != nil {
		return err
	}
	return http.Serve(listener, s)
}
