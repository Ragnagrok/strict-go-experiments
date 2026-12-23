# strict

> **This is a public copy, in one commit.** Absolute paths of the machine where the experiments ran are written here as
> `$WORK`, `$TASKS` and `$LLM_DIR`, the author is "the author", and the raw transcripts of the three trial sessions with an
> open model (`experiment/open/pilot/*.jsonl`) are left out. So the hashes in the `frozen*.txt` files of the few files that had
> such a path are not those of these files.

A strict subset of Go, checked by one analyzer over `go vet`. It is for code that agents write and nobody reads: what
it cannot check, it forbids, and its messages say what to write instead. The programs are plain Go, and need nothing
of this to be built. It is a prototype, made to be compared with Go and with Hago: see [EXPERIMENT.md](EXPERIMENT.md).

Three of its rounds are behind the article *Lo que cuesta es entender*
([español](https://blog.ragnagrok.com/es/2026-12-23-lo-que-cuesta-es-entender),
[English](https://blog.ragnagrok.com/en/2026-12-23-lo-que-cuesta-es-entender)): see
[experiment/shortcuts](experiment/shortcuts/README.md). `./check.sh` builds `strict`, runs the tests of its rules, and
recomputes the numbers of that article from the logs.

```sh
go build -o bin/strict .
strict ./...                            # go vet, and then the rules
go vet -vettool=$(which strict) ./...   # only the rules
go test ./...                           # the tests of the rules
```

## The rules

| Rule | What it asks |
| --- | --- |
| `nil` | No nil but that of an error or a slice. The zero value of a type that has one inside is only for `return nil, err` and `return x, false`, where the error is surely not nil. |
| `fields` | A struct of this module is written with all its fields. |
| `check` | No error is dropped. What may be nil when a call fails is used only after `if err != nil { return }` or `if !ok { return }`, in the next statement. A map is read with its `ok`, but for `m[k]++`, bools and slices. A bool that says if it could is not dropped. |
| `cases` | A `switch` over a sealed interface (one with a method in small letters) or over the constants of a type has a case for each. A `default` does not stand for those left out. |
| `panic` | No `panic` but in the `default` of such a switch, and no `x.(T)` without its `ok`. |
| `any` | No `any` but in `args ...any` and constraints, no `reflect`, no `unsafe`. |
| `effects` | Files, network, clock and chance are for `package main` and for the packages that say `//strict:io` over their `package`. One that uses such a package has to say it too. |
| `globals` | A variable of a package has its value from the start, and nothing changes it. |
| `mutation` | A function changes the maps and slices given to it only if its type has a pointer. |
| `goroutine` | A goroutine gets channels, values that share nothing, and what has a lock of its own. |

There is no comment that turns a rule off. Files `_test.go` are not checked.

## What gets through

`testdata/holes` has programs that pass and fail when they run, and a test that says so:

- a nil that a library gives with no error or bool next to it, or that it writes in a value, as `json.Unmarshal` does;
- the places of a slice between its length and its capacity;
- an index out of range, and an integer divided by zero;
- a slice or a map that a method returns, which is still the one inside.

With no test: a struct with a lock may be used without taking it; what a function given to a library does, such as an
HTTP handler, runs in goroutines that no `go` of the program starts; a function value may have effects; a package of
another module is not looked at for effects; the zero value of a string type with constants may be none of them; and
anyone who can write a package can write `//strict:io` in it, so whoever judges has to list those that do.
