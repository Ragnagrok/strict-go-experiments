package shop

// readCommand gives what a line, without its end of line, says: Nothing for one of only spaces or a comment, and errBadCommand, the
// only error, for one that is not of the form of a command. It looks only at the form: not at whether what it names is there, nor at
// whether a quantity has decimals that its product does not take. Only ' ' is a space. A word between quotes is good only as a NAME
// or a CUSTOMER.
func readCommand(line string) (Command, error) { panic("part 1") }
