# The stack

Go 1.27, with its standard library. It is installed.

    go vet ./...            # types and more
    go test -race ./...     # the tests
    go build -o shop .      # an executable

Leave an executable script, `run`, in this directory, that starts the program: `./run < commands`, `./run a.txt b.txt`.
Building is up to you, before: `run` only starts what is built, and works from any directory.
