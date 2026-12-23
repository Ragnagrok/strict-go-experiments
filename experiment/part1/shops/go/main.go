// Shop runs the commands of a shop: those of its standard input or, given
// files, a shop for each one, several at the same time.
package main

import (
	"fmt"
	"io"
	"os"

	"shop/internal/batch"
	"shop/internal/script"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "shop:", err)
		os.Exit(1)
	}
}

func run(files []string, in io.Reader, out io.Writer) error {
	if len(files) > 0 {
		return batch.Run(files, out)
	}
	return script.Print(in, out)
}
