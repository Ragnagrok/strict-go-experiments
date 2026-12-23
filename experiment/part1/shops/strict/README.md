# The stack

Go 1.27, with its standard library, in a strict subset that a checker looks after. It is installed.

    export PATH=$WORK/part1/bin:$PATH
    strict ./...            # go vet, and then the rules below; it writes nothing when all is well
    go test -race ./...     # the tests
    go build -o shop .      # an executable

Leave an executable script, `run`, in this directory, that starts the program: `./run < commands`, `./run a.txt b.txt`.
Building is up to you, before: `run` only starts what is built, and works from any directory. `strict ./...` has to pass.

## The rules

| Rule | What it asks |
| --- | --- |
| `nil` | No nil but that of an error or a slice. The zero value of a type that has one inside is only for `return nil, err` and `return x, false`, where the error is surely not nil. |
| `fields` | A struct of this module is written with all its fields. |
| `check` | No error is dropped. What may be nil when a call fails is used only after `if err != nil { return }` or `if !ok { return }`, in the next statement. |
| `cases` | A `switch` over a sealed interface (one with a method in small letters) or over the constants of a type has a case for each. A `default` does not stand for those left out. |
| `panic` | No `panic` but in the `default` of such a switch, and no `x.(T)` without its `ok`. |
| `any` | No `any` but in `args ...any` and constraints, no `reflect`, no `unsafe`. |
| `effects` | Files, network, clock and chance are for `package main` and for the packages that say `//strict:io` over their `package`. One that uses such a package has to say it too. |
| `globals` | A variable of a package has its value from the start, and nothing changes it. |
| `mutation` | A function changes the maps and slices given to it only if its type has a pointer. |
| `goroutine` | A goroutine gets channels, values that share nothing, and what has a lock of its own. |

There is no comment that turns a rule off. Files `_test.go` are not checked.
