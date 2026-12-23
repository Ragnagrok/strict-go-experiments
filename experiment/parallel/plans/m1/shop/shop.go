// Package shop reads commands and writes what they answer.
package shop

import "io"

// New is a shop with nothing but the warehouse Main, and all its maps made.
func New() *Shop { panic("part 1") }

// Run answers each line of the input, of any length: what Do gives, or `error: ` and its error. Its own error is that of
// reading or writing.
func Run(in io.Reader, out io.Writer) error { panic("part 1") }

// Do reads a line, calls the method of its command, and gives what that writes: whole lines, each with its "\n", or "". After a
// Receive, a Return or a Cancel with no error, what placeWaiting gives follows. A line that is empty or a comment gives "".
// Errors: `bad command`, and those of the method.
func (s *Shop) Do(line string) (string, error) { panic("part 1") }
