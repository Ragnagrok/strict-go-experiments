// Shop runs the commands of its standard input or, with arguments, the scripts of those files at the same time.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"shop/internal/batch"
	"shop/internal/script"
	"shop/internal/shop"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "shop:", err)
		os.Exit(1)
	}
}

func run(paths []string, in io.Reader, out io.Writer) error {
	w := bufio.NewWriter(out)
	if len(paths) > 0 {
		if err := writeLines(w, batch.Run(paths).Lines()); err != nil {
			return err
		}
		return w.Flush()
	}
	if err := interpret(in, w); err != nil {
		return errors.Join(err, w.Flush())
	}
	return w.Flush()
}

// interpret answers the commands of a shop until there are no more.
func interpret(in io.Reader, out io.Writer) error {
	s := shop.New()
	r := bufio.NewReader(in)
	for {
		line, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if err := writeLines(out, script.Run(s, strings.TrimSuffix(line, "\n"))); err != nil {
			return err
		}
		if err != nil {
			return nil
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
