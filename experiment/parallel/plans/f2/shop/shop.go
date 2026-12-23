// Package shop reads commands and writes what they answer.
package shop

import "io"

// Run does each line of in on the shop that the one before left, from newShop, and writes to out what it answers: what the command
// writes, or "error: " and the error. A line of nothing or a comment is passed over; one that is not a command is "error: bad command".
// Its error is only of reading or writing. A line may be of any length.
func Run(in io.Reader, out io.Writer) error { panic("part 1") }

// newShop has nothing but mainWarehouse. Its maps are made.
func newShop() Shop { panic("part 1") }
