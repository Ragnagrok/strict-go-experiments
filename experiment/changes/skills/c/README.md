# The stack

Hago, a language that looks like Haskell and compiles to Go. It is installed.

    export PATH=$WORK/BIN/bin:$PATH
    hago verify -o shop.bin   # lays out, checks, tests and builds an executable
    hago api Text.Parser      # what a module of the library has

It is newer than what you know: [AGENTS.md](AGENTS.md) says what it is. [SKILL.md](SKILL.md) says how to work here in few turns, and has
a project to copy from: read both first.

[docs/README.md](docs/README.md) says what the program does. `tests/` has scripts and what they answer, which the tests run.

An executable script, `run`, in this directory, starts the program in any of its ways. Building is up to you, before: `run` only starts what is built.
