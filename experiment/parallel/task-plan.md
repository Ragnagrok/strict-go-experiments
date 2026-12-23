# The task

SPEC.md describes a program. It has five parts: each one changes what those before say, and what the program has to do is all five
together: its final state, not five versions. README.md says the stack, its commands and its documentation: use that stack and add no
dependencies.

Four others will write it at the same time, each in a copy of this directory, without talking to each other. **You write now only what
they share,** and when they end you will get the four parts back, to put them together. What counts is how long all of it takes, from
now to the end, and that it is right.

Write, in `shop/`:

- the types, whole;
- the functions of each part that another part, or `main.go`, calls: the signature, a comment that says exactly what it gives and which
  errors, in which order, and as its body `panic("part 1")`. Each part has files of its own;
- `PARTS.md`, in this directory: for each of the four parts, its files, and what of SPEC.md it does.

The four parts have to be about as much work each, since the slowest one is waited for, and none can need that another is done. Do not write
the bodies, nor tests. It has to pass `go vet ./...`.

STYLE

When you finish, someone will run `./run` with many scripts of commands that you will not see, and compare what it writes, character by
character. Others will go on from this code: it has to be easy to change, with its tests.
