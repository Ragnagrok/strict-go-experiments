# A table for Go: nearly no time won

2026-12-23, with Opus 5.6. Two chains of five sessions in Go (A) and two in Go with a table of commands (T): twenty sessions, each by a new agent, the four of each round at the
same time. The criterion was written before ([EXPERIMENT-4.md](../../EXPERIMENT-4.md)). `log.txt` has every run, `sum.py` makes the numbers, `shops/` has the programs at the end.

## What it says

**It ends: T took 1.12 times what A did, and even without an accident that has nothing to do with the table, 0.98.** What would have made it go on was 0.85. All twenty sessions were right.

| Seconds | 1 | 2 | 3 | 4 | 5 | All |
| --- | --- | --- | --- | --- | --- | --- |
| Go, a1 | 89 | 100 | 108 | 124 | 168 | 589 |
| Go, a2 | 92 | 84 | 103 | 106 | 152 | 537 |
| Table, t1 | 82 | 89 | 107 | 94 | 318 | 690 |
| Table, t2 | 76 | 93 | 116 | 120 | 170 | 575 |
| T over A | 0.87 | 0.99 | 1.06 | 0.93 | 1.52 | **1.12** |

- **The accident:** in its last session, the agent of t1 left a `cat > /dev/null` with no input in its script, which waited until the 120 s limit, and then waited 48 s more for what was left. Without
  those two waits t1 takes about 525 s, and T over A is 0.98. That was looked at after seeing the result, so 1.12 is the number of the criterion. Both end the same.
- **It wins in the first session,** 0.87 with both of T under both of A, which is nearly all commands and states. After that, what is new is sums, reservations and refunds, which are Go in both.
- **The program is a third shorter** (947 lines against 1387, and 26k characters against 34k) and **what is written is only 6 % less** (tokens of output), at the same cost (1.00). The tests are as long, and
  T thinks 11 % more.
- **The table did not get in the way.** In twenty sessions, one mistake in a line of a table (`in` inside a longer condition), mended in the session.

Expected was 0.95.

## What to take with care

- It is the best case for a table: a program of commands and states, and what making `table` costs is not counted.
- Two chains of each, one model, a program of 1400 lines.
