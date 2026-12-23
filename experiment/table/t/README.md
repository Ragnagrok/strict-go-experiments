# The stack

Go 1.27, with its standard library, and a table of the commands that is turned into Go. Both are installed. The commands of the program
go in the table, and the rest in Go.

    .tool/table shop/shop.table   # writes shop/shop_table.go
    go vet ./...              # types and more
    go test ./...             # the tests
    go build -o shop.bin .    # an executable

[SKILL.md](SKILL.md) says how to work here in few turns, and has a project to copy from: read it first.

An executable script, `run`, in this directory, starts the program, which reads its standard input: `./run < commands`. Building
is up to you, before: `run` only starts what is built.
