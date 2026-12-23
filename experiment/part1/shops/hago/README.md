# The stack

Hago, a language that looks like Haskell and compiles to Go. It is installed:

    export PATH=$WORK/part1/bin:$PATH
    hago verify -o shop           # lays out, checks, tests and builds an executable
    hago api Text.Parser          # what a module of the library has

It is newer than what you know, so read first $WORK/part1/hago-src/AGENTS.md and $WORK/part1/hago-src/.claude/skills/hago/SKILL.md. For concurrency,
$WORK/part1/hago-src/docs/guide/14-concurrency.md. Change nothing there.

Leave an executable script, `run`, in this directory, that starts the program: `./run < commands`, `./run a.txt b.txt`.
Building is up to you, before: `run` only starts what is built, and works from any directory.
