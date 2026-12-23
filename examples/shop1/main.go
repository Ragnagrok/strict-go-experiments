package main

import (
	"bufio"
	"fmt"
	"os"

	"shop1/shop"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	s := shop.New()
	in, out := bufio.NewScanner(os.Stdin), bufio.NewWriter(os.Stdout)
	in.Buffer(make([]byte, 0, 1<<16), 1<<24)
	for in.Scan() {
		out.WriteString(s.Line(in.Text()))
	}
	if err := in.Err(); err != nil {
		return err
	}
	return out.Flush()
}
