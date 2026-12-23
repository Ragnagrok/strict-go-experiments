# The stack

Go 1.27, with its standard library. It is installed.

    go vet ./...              # types and more
    go test ./...             # the tests
    go build -o shop.bin .    # an executable

[SKILL.md](SKILL.md) says how to work here in few turns, and has a project to copy from: read it first.

[docs/README.md](docs/README.md) says what the program does. `tests/` has scripts and what they answer, which the tests run.

An executable script, `run`, in this directory, starts the program in any of its ways. Building is up to you, before: `run` only starts what is built.

## look

`.tool/look` knows this program. It is the quick way to find and to read what a change needs, in place of `cat` and `grep` of the files:

    .tool/look                                   # every name of the program in one line, by file
    .tool/look Shop.Place State readPlace        # all about each of these, in one answer

Of a function it gives its text, who uses it, the functions that it calls, the types that it looks into, and **real calls of it when the tests ran:** with
what it was called, what it gave, and what it changed in what it was given. Of a type, its text, its methods and who uses it. Ask for many names at once. It
reads the files as they are now, so after a change it says what is new, and it works when the program does not compile, but then with no calls. The first time after a
change it runs the tests, which takes 3 seconds.
