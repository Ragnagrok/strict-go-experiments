# The stack

Go 1.27, with its standard library. It is installed.
A strict subset of it, that a checker looks after: `strict ./...` has to pass.

    export PATH=$WORK/BIN/bin:$PATH
    strict ./...              # go vet, and the rules
    go test ./...             # the tests
    go build -o shop.bin .    # an executable

[SKILL.md](SKILL.md) says how to work here in few turns, and has a project to copy from: read it first.

[docs/README.md](docs/README.md) says what the program does. `tests/` has scripts and what they answer, which the tests run.

An executable script, `run`, in this directory, starts the program in any of its ways. Building is up to you, before: `run` only starts what is built.
