// Package shop reads commands and writes what they answer.
package shop

import "io"

// Run answers each line of the input, with a new shop: what Do gives, or `error: ` and its error, in a line. Lines that are
// nothing (spaces, or a comment) are skipped. A line may be of any length. The error is one of reading or writing.
func Run(in io.Reader, out io.Writer) error { panic("part 1") }

// Do does the command of a line that is not nothing, by calling the method of its type. It gives what the command writes,
// each line with its "\n", or "" if it writes nothing. The error is `bad command`, or that of the method, without `error: `.
func (s *Shop) Do(line string) (string, error) { panic("part 1") }
