# The twelve sessions of Go: none wrong, so it ends

Run on 2026-12-22 over what commit `59ec396` froze, whose files are the same after the sessions (`frozen.txt`). One session for each change, Haiku 5.5 at effort high, plain Go with its skill.

| Change | Checks right | Turns | Cost, thousands | Lines changed |
| --- | --- | --- | --- | --- |
| 01 an order of nobody | 127 of 127 | 15 | 329 | 122 |
| 02 cost known later | 126 of 126 | 16 | 368 | 177 |
| 03 the metre | 126 of 126 | 18 | 389 | 105 |
| 04 hold | 128 of 128 | 13 | 364 | 137 |
| 05 place several | 128 of 128 | 17 | 412 | 234 |
| 06 exchange | 128 of 128 | 19 | 599 | 309 |
| 07 the customers' page | 138 of 138 | 14 | 397 | 237 |
| 08 try | 137 of 137 | 11 | 271 | 86 |
| 09 reject | 127 of 127 | 17 | 393 | 154 |
| 10 delivery | 127 of 127 | 18 | 492 | 253 |
| 11 once | 128 of 128 | 16 | 339 | 120 |
| 12 merge | 126 of 126 | 13 | 316 | 225 |

**0 of 12 wrong.** By the first row of the table in [EXPERIMENT-2.md](../../../EXPERIMENT-2.md), it ends: the 144 sessions that compare the three languages do not run.

`go vet` and the tests of each program pass in the twelve, and nobody changed `docs/` or `tests/`. Each session costs 389 on average, from 271 to 599. The twelve cost 4.7 million; the three programs before the changes, 2.0; the author of the changes and the two readers, 1.2.
That is 7.9 in all, without what the main session spent. Cost is that of `cost.py`: tokens weighed by their price, not a count of them.

## What it says

- Haiku with plain Go found what each change did not say: the held order that is still owed, the lines that must not go in the journal, the stock that comes back when the second order fails.
- With 0 of 12, the share of sessions that go wrong may still be up to 22 % (95 %, one side). So it is not "never".
- **It says nothing of strict Go or Hago:** neither ran. No guarantee was seen to fail or to help. There was no mistake for one to catch.

## What it does not say

- The pages are exact, and three readers understood the same from them. With a vague request, what fails is something else, that no checker sees either.
- The program has 3000 lines, and came from a better model than the one that changed it, with its tests. Nor was it a chain of changes, each over the one before.
- The agents wrote tests without being made to. Without them it could be otherwise.
- The task was not made harder after this to find one where Go fails. That would be to look for the answer that one wants.

Some sessions left a copy of their own directory beside it; none read that of another. The code of each is in `NN.diff`, against `base/a`, and what the judge said in `log.txt`.
