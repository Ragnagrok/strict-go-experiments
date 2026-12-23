// Package shop reads commands and writes what they answer.
package shop

import "io"

// Run answers each line of in, which may be of any length, on out, starting from newShop. A command that gives an error writes
// "error: " and its text, and leaves the shop as it was. Its error is that of reading or writing.
func Run(in io.Reader, out io.Writer) error { panic("part 4") }
