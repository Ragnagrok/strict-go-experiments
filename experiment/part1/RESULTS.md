# Part 1: what each one catches

2026-12-22. The rules, the criterion, the mistakes and the protocol were frozen before (`frozen.txt`), and `strict` ran as
it was then. In the programs, `p1` is Hago, `p2` strict Go and `p3` Go; the agent that put the mistakes in was not told
of any checker. The three programs were right before (64 of 64 and 15 of 15), and each mistake that no checker caught
does go wrong when it runs (`goeswrong.py`).

`C`: the checker catches it. `–`: it cannot be written, there is nothing like it. `t`: the tests that the program came with
catch it, and not the checker. A blank: nobody does.

| | Mistake | Go | Strict Go | Hago |
| --- | --- | --- | --- | --- |
| A1 | cancelling an order that has no code | | C | C |
| A2 | a limit for a customer that there is not | t | C | C |
| A3 | moving from a warehouse that never had it | t | C | C |
| A4 | a line that reaches no bulk quantity | t | | C |
| B1 | what is owed leaves out the waiting | t | C | t |
| B2 | a code for all the products | t | t | t |
| B3 | parcels by the kilo | t | t | t |
| B4 | the rest of an order that is sending | t | t | t |
| C1 | a script that cannot be read | t | C | C |
| C2 | a quantity that is not a number | | | C |
| C3 | placed though the reservation failed | t | t | C |
| C4 | a code kept after its error | | t | t |
| D1 | a placed order shares the product | t | t | t |
| D2 | a discount used up by looking at it | t | t | – |
| D3 | the taxes sort the lines of the order | t | C | – |
| D4 | the waiting list changes in the middle | t | | |
| E1 | counts of errors, shared | t | C | t |
| E2 | one order counter for all the shops | t | C | C |
| E3 | the summary does not wait | t | t | t |
| E4 | a place never given back | | | |
| | **Caught by the checker, or not possible** | **0** | **8** | **10** (8 and 2) |
| | Got past the checker and the tests | 4 | 4 | 2 |

## What the criterion says

Strict Go catches Hago's less 2, just, and Hago does not catch 4 more. So part 2, the cost, decides.

It is on the edge, and depends on how some are counted. In Hago D1 and D4 are harmless if written as they are said
(sharing a record that cannot change, going through a list that cannot change): the agent changed how the program
represents things to have them, as the protocol asks, and they were counted as possible. Counted as not possible,
Hago would have 12, 4 more than strict Go, and the other row of the criterion would hold. The other two programs had their
representation changed too, for eight mistakes in strict Go and nine in Go.

## What strict Go lets through

- **A4, C2, C3:** a zero that is not a nil (a price of 0.00 from a map), and a bool that nobody looks at. Rules could
  see these three: that every read of a map has its `ok`, and that no bool that says if it could is dropped. They were
  not written before, so they do not count here, and what they are worth has to be seen with new mistakes.
- **D1, D2:** data shared through a pointer. A pointer says that something may change, and not who may change it.
- **D4, E3, E4** and **B2, B3, B4, C4:** what the program means. No checker of the three sees them.

## What it cannot say

There is one program and one try for each language, the mistakes are of one agent, and of the kinds that I chose.

## What writing the three programs cost

This was not a question of part 1, and is one run of each, from nothing, with all of the spec at once. Go and strict Go had no
skill, and Hago had its own. By `cost.py`, and without the tests in the size:

| | Cost | Over Go | Turns | Lines | Characters |
| --- | --- | --- | --- | --- | --- |
| Go | 367k | 1.00 | 5 | 1727 | 42k |
| Strict Go | 466k | 1.27 | 8 | 2323 | 56k |
| Hago | 484k | 1.32 | 11 | 1080 | 40k |
