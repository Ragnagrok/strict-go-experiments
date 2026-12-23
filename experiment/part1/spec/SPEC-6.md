# Several scripts at the same time

What is not here stays as it was: with no arguments, the program reads its standard input.

With arguments, `./run a.txt b.txt c.txt`, each one is a file with a script, of a shop of its own that starts empty. The scripts run
**at the same time, up to four at once**, and what their commands answer is not written. The errors of all of them are counted
together while they run. When all have ended, it writes:

- a line for each file, in the order of the arguments: `a.txt: 12 commands, 3 errors`. Commands are the lines that are not nothing
  (blank, or `#`); errors are those that answered one line that starts with `error: `. A file that cannot be read is
  `b.txt: cannot be read`, and counts for nothing else;
- a line for each different error of all the files, with how many times it came, from the most to the fewest, and those
  with the same number by their text (by the code of each character): `5 bad command`, `2 no product APPLE`;
- `total 40 commands, 8 errors`.

```
a.txt: 3 commands, 2 errors
no.txt: cannot be read
b.txt: 2 commands, 1 errors
2 bad command
1 no order 7
total 5 commands, 3 errors
```
