// Shop runs the commands of a shop: those of its standard input or, given
// files, a shop for each one, several at the same time; or it serves a shop to
// many clients at once.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"shop/internal/batch"
	"shop/internal/script"
	"shop/internal/server"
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
		return script.Print(in, out)
	case args[0] == "serve":
		return serve(args[1:], out)
	default:
		return batch.Run(args, out)
	}
}

// serve takes a port and, if what happens has to be kept, a file.
func serve(args []string, out io.Writer) error {
	switch len(args) {
	case 1:
		return server.New().Serve(args[0], out)
	case 2:
		s, err := server.Restore(args[1])
		if err != nil {
			return err
		}
		return s.Serve(args[0], out)
	default:
		return errors.New("usage: serve PORT [FILE]")
	}
}
