# Part 2: what each one costs

2026-12-22, with Opus 5.6 at high effort. Four chains of five sessions in Go with a skill (A), in strict Go with the same skill and the rules
(B), and in Hago at 77005f1 with its own (C): sixty sessions, each by a new agent. Two of A and two of B are those of the
[pilot](../pilot/RESULTS.md). The criterion was written before ([EXPERIMENT.md](../../EXPERIMENT.md)), and rules, skills and bases were frozen
(`../pilot/frozen-rest.txt`). `log.txt` has every run, `sum.py` makes these numbers, and `shops/` has the programs at the end.

## What it says

**Not decided.** B catches 8 of the 60 mistakes of part 1 and C 10, which is within the 2 that the table allows. B costs 1.06
times A, under 1.10, but one of its chains is over it, and the table asks for all of them on the same side. No other row holds
either: C does not catch 4 more than B, and B does not cost more than C.

| In thousands | Chains | Average | Over A | Turns | Written | The program at the end |
| --- | --- | --- | --- | --- | --- | --- |
| Go (A) | 1009, 964, 1005, 959 | 984 | 1.00 | 25.8 | 78 | 1446 lines, 36k characters |
| Strict Go (B) | 983, 1135, 997, 1045 | 1040 | 1.06 | 26.8 | 83 | 1568 lines, 40k |
| Hago (C) | 1086, 1243, 1115, 1096 | 1135 | 1.15 | 29.5 | 90 | 860 lines, 37k |

| Session | 1 | 2 | 3 | 4 | 5 |
| --- | --- | --- | --- | --- | --- |
| Go | 156 | 161 | 198 | 201 | 268 |
| Strict Go | 165 | 176 | 204 | 235 | 260 |
| Hago | 177 | 182 | 235 | 222 | 319 |

- **All sixty sessions were right in everything.** So nothing here says that what the checkers guarantee made a program better: with
  this model, in this task, there was nothing left for them to catch once the tests passed.
- **Hago costs more than Go, and that can be told apart:** every chain of C is over every one of A (the least likely split of the 70 there
  are). **Strict Go and Go cannot be told apart** (12 of the 70 splits differ as much), and neither can strict Go and Hago (8 of 70).
- **The checker stopped an agent in five of the twenty sessions of B, with nine messages.** Four of those sessions are the first of each
  chain, and in all four one of the messages is the same: a `State(i)`, or the like, that may be none of its constants.
- **Hago's compiler stopped one in two of twenty,** and in one it was a bug of its own: a local called `lines` or `words` inside the
  function given to `map` passes `hago check`, and gives Go that does not compile (`hago-lines-bug.hgo`).

## What to take with care

- **The cache was cold for the first session of eight chains** (the pilot's four and C's four), which costs them 16k each. With all of
  them equal, B over A is 1.06 and C over A 1.15 all the same.
- C ran between the pilot and the other half of A and B; its last session ran along with their first.
- C reads `AGENTS.md`, 9 kB more than the others.
- It is one model, one task, and programs of some 1500 lines. A weaker model may make mistakes that these did not.
