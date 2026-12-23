package main

import (
	"fmt"
	"os"

	"shop/shop"
)

func main() {
	if err := shop.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
