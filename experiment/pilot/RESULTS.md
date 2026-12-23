# The pilot of part 2: what strict Go costs

2026-12-22, with Opus 5.6 at high effort. Two chains of five sessions in Go with a skill (A) and two in strict Go with the same skill
and the rules (B), twenty sessions, each by a new agent. What decides was written before ([EXPERIMENT.md](../../EXPERIMENT.md)), and the skills,
the base and the rules were frozen (`frozen.txt`). `log.txt` has every run, and `shops/` the four programs at the end.

**Every session was right in everything,** and `strict` had nothing to say of any program of B at its end. The cost is that of `cost.py`,
in thousands:

| Session | 1 | 2 | 3 | 4 | 5 | All | Turns |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go, a1 | 164 | 157 | 193 | 230 | 265 | 1009 | 27 |
| Go, a2 | 161 | 159 | 185 | 191 | 267 | 964 | 22 |
| Strict Go, b1 | 172 | 166 | 196 | 201 | 248 | 983 | 23 |
| Strict Go, b2 | 177 | 183 | 208 | 291 | 276 | 1135 | 31 |
| B over A | 1.07 | 1.10 | 1.07 | 1.17 | 0.98 | **1.07** | |

- **B over A is 1.07, under the 1.20 of the pilot:** it goes on.
- **It does not decide more than that.** Over the average of A, b1 is 1.00 and b2 is 1.15, at both sides of the 1.10 of the table of
  part 2. A fourth session of b2 with ten turns, of which the checker caused one, is most of what sets them apart.
- **The checker stopped an agent four times, in three of the ten sessions,** two of them the first. Two were for `State(i)`, one for a
  table that goes into a function, and one for a pointer that was returned before a look at its `ok`.
- **The 1.27 of part 1 was not the price of the rules** alone: there the agent had no skill, and met the rules for the first time.
