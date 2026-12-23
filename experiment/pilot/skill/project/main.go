package main

import (
	"fmt"
	"os"

	"loans/loans"
)

func main() {
	if err := loans.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
