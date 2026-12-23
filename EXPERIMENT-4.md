# Is there something faster than writing Go?

Written on 2026-12-23, before any run. The author asked if agents could write something else than text that is turned into Go, and chose two of the
ideas that came out of it: **a table, as characters are in MUGEN, with Go for the rest,** and **pure functions, so that several write at once.** Here what counts is
how long it takes, and then what it costs. What is decided here does not change after seeing results.

## What is known

From the transcripts of the sessions of Go of [part 2](experiment/part2/RESULTS.md), with Opus 5.6: a session takes 119 s on average, of which 36 are thinking, 76 writing and
7 waiting for tools. By characters, 42 % of what is written is the program, 35 % its tests, 11 % old text repeated to say where a change goes, and the rest
commands. So writing the program in no time at all would make a session 1.37 times faster, and nothing that only shortens the program can do more.

Written once and whole, with six specs, the program took one agent 317 s (part 1).

## First: a table

`experiment/table/gen` turns `shop.table` into Go: the form of each command and of its arguments, its errors in their order, the states, and what it does, in a line of Go
or a call to it. It is not made for the shop, and knows nothing of products or orders. But I made it knowing the shop, which is a program of commands and
states, so **this is the best case for a table:** it does not count what making `table` costs, nor says anything of a program of another kind.

- **A** is Go, and **T** is Go and the table: the same base, specs, tasks, judge, steps and example, which T has with a table.
- Two chains of five sessions of each, a session of the four at the same time, since the speed of the model changes with the hour. Each session is a new agent.
- The time of a session is that of its transcript, from the task to its last word (`time.py`).

| Average time of T over that of A | Then |
| --- | --- |
| up to 0.85, and both chains of T under both of A | It is worth more: four chains of each, to confirm it. |
| from 0.85 to 1 | Even in its best case it gives little. It ends. |
| over 1 | It ends: a table does not pay here. |

**What I expect:** 0.95. In the shops in Go the reading of commands is a quarter of the lines, and the table takes that away and little more.

## Second: several at once

The program of the five specs, from nothing:

- **S:** one agent writes it.
- **M:** one writes the types and the signatures, four write a part each at the same time, and the first puts them together. As is usual in Go, with methods that change the shop.
- **F:** the same, with every function pure: it changes nothing, and the shop is a value.

Two runs of each. The time of M and of F is that of the plan, plus the slowest of the four, plus the joining. What it takes to start one after another does not count, so it
is the best case for them too. Cost is the sum of all.

| | Then |
| --- | --- |
| S takes at least 1.3 times what F does, on average, and both of F are under both of S | Several at once pays, with pure functions. It is worth more runs, and a larger program. |
| The same for M, and F is not faster than M | Several at once pays, and being pure is not why. |
| F takes up to 0.85 of what M does, and both of F are under both of M | Being pure helps to write at once. It is worth more runs. |
| None of these | At this size it does not pay, or two runs do not tell it. |

**What I expect:** about 1.2 for both, at more than twice the cost, and no difference between them that two runs can tell.

## For both

- **Right** is that the judge finds every script right. A run that is not counts with its time, and is told. If T, M or F has wrong ones and Go has none, being faster does not count as winning.
- Opus 5.6, with the effort of the session that starts them, which is the same for all.
- Two of each say whether to go on, and none of these rows is a conclusion.
