# Does strict Go give what Hago gives, at the price of Go?

Written on 2026-12-22, before any run. What is decided here does not change after seeing results: another question
that comes up is another round, with its own page.

## What is known

From `hago/bench/agents/long`, with Opus 5.5 at high effort and two chains of five sessions each: Go costs 1008k,
TypeScript 972k and Hago, with its skill and procedures, 1283k. Every run was right in everything, so that task says
what a language costs and not what its guarantees are worth. Go had no skill.

## Part 1: what each one catches, without agents building anything

1. An agent that has not seen the rules, nor this page, writes **20 mistakes** for the shop of the fifth session, as
   sentences: four of each of a missing value, a forgotten case, an ignored failure, data changed by who should not,
   and goroutines that share. The program of the shop gets a part with goroutines first, or there is nowhere to put
   the last four.
2. Each mistake goes into the shop in Go, in strict Go and in Hago. One that cannot be written in a language, because
   there is nothing like it, counts as caught, and is listed apart.
3. For each one: caught by the compiler or the checker, by the tests that the shop came with, or by nobody.

What counts is what the checker catches, since tests are the same in the three.

## Part 2: what each one costs

The five sessions of the shop, with Opus 5.5 at high effort, the judge and `cost.py` of Hago's repository, in
**four chains** each, in the same days:

| | |
| --- | --- |
| A | Go, with a skill as long as Hago's: the steps in few turns, a project to copy from |
| B | The same, with `strict` and its rules |
| C | Hago as it is that day, with its skill |

Two chains are not enough: two runs of a session differ by up to a sixth, which is more than the 10 % that decides.

## What decides

With *caught* as what the checker catches of the 20, and *cost* as the average of a chain over that of A:

| If | Then |
| --- | --- |
| B catches at least C's less 2, and costs up to 1.10 | Strict Go is what agents should write. Hago goes on for the book, Hög, Vef and research. |
| C catches at least 4 more than B | Hago has its reason: it goes on, and its page says which mistakes those are. |
| B costs more than C | Strict Go is not worth it, whatever it catches. |
| Anything else, or chains of B on both sides of 1.10 | Not decided. It is written so. |

If a run is wrong for the judge, it counts with its cost, and the number of those is given next to it.

Part 1 goes first, and is cheap. If C catches at least 4 more than B there, part 2 only says at what price.

## What may bias it

- Whoever wrote the rules knows the shop, and wrote `examples/shop1` in strict Go knowing them. That it passed says that
  the rules can be lived with, not what they cost to who sees them for the first time.
- The messages of `strict` are new. Hago's were mended after dozens of runs.
- With Sonnet, Haiku and open models it may come out otherwise. That is a second round.

# The pilot of part 2

Added on 2026-12-22, after part 1 ([RESULTS.md](experiment/part1/RESULTS.md)) and before any run of part 2. All of the above stays
as it was written; this adds a cheaper step before, that can end it.

Part 1 left the decision to the cost, and the one run of each that it had says 1.27 for strict Go. So first, **two chains of A
and two of B**, the five sessions, with the rules frozen as in part 1. With the cost of B as its average chain over that of A:

| B over A | Then |
| --- | --- |
| more than 1.20 | It ends here: strict Go does not cost what Go does, and is not a cheap replacement of it. |
| up to 1.20 | The four chains of each are completed, with Hago's, and the table above decides. |

- A and B have the same skill, project to copy from, base and prompts. B has the rules, the checker, and what is known to cost
  a turn with them, all of it from the agent that used them in part 1.
- **The model is Opus 5.6,** at high effort, and not 5.5: it is the one that there is now, and part 1 ran with it too. So
  nothing here is compared with the numbers of `hago/bench/agents/long`.
- Each session is a new agent, which gets the directory that the one before left. The judge runs after each one. A session that
  is wrong counts with its cost, is told, and the next one goes on from what it left.

# The rest of part 2

Added on 2026-12-22, after the pilot (B over A is 1.07, [RESULTS.md](experiment/pilot/RESULTS.md)) and before any other run. The table
of above decides, as it is written.

- **C is Hago at 77005f1,** the last commit of that day, with its `SKILL.md` and its `AGENTS.md` copied into the directory, a starter as
  small as Go's, and the same prompts, specs and judge. Part 1 used bb96f3d; between them only the messages for a `do` after a `then` of a
  procedure change.
- **What the pilot already says of the table:** its two chains of B are at both sides of 1.10 (1.00 and 1.15), and that is "not
  decided". It can still change if the average of A goes over 1032k, or if C costs less than B. So the most likely end is
  "not decided", and what these runs add is what Hago costs next to the others, and four chains of A and of B instead of two.
- **Order:** the four chains of C first, then the two of A and the two of B that are missing.
- **What C has that A and B do not:** `AGENTS.md`, 9 kB more to read, since Hago is new. It is part of what Hago costs.

# A round with Haiku

Added on 2026-12-22, after part 2 ([RESULTS.md](experiment/part2/RESULTS.md)) and before any run of this. There, sixty sessions with Opus were all
right, so it said what each language costs and not what its guarantees are worth. This asks the other: **with a model that makes mistakes,
does a checker turn them into right programs, or only into more turns?**

- **What runs:** Claude Haiku 5.5 at high effort, two chains of five sessions in each of A, B and C. Everything else is that of part 2, frozen:
  rules, skills, starters, prompts, specs, judge, and Hago at 77005f1, with the bug that part 2 found in it. What part 2 taught is not put in
  the skills.
- **What counts:** a session is *wrong* if any script of the judge at its stage is answered wrong. The next session goes on from what it left,
  so a mistake may be inherited: next to the wrong ones goes how many were wrong having received a right program, and the part of the scripts
  that fail.
- **Also told, and does not decide:** the cost over A, the sessions that end with their own checker or tests failing, and the cause of each
  failure, with the kinds of part 1 (a missing value, a forgotten case, an ignored failure, data changed by who should not) or as logic, which
  no checker sees. I read the causes knowing the language of each, so that is not blind.

With *wrong* out of the ten sessions of each:

| If | Then |
| --- | --- |
| A has at most 1 | It ends: Haiku does not fail here either, and the question needs a harder task or a weaker model. |
| B or C has at least 4 fewer than A | A sign that its guarantees prevent mistakes. It goes on to four chains of A and of it, to confirm it. |
| B or C has at least 4 more than A | A sign that it makes this model worse. The same, to confirm it. |
| Anything else | Two chains do not tell them apart. It is written so, and it ends. |

Two chains only say whether to go on. None of these rows is a conclusion.

## It starts again, with two sentences of the specs mended

Added on 2026-12-22, after the first session of the six chains (`experiment/haiku/void`) and before any run of what follows.

- **What happened:** `SPEC-1.md` said that an AMOUNT has "no 0 at the start but for `0.05`". The two agents of A and the two of C took it to
  the letter and refuse `0.50`. All four fail the same 14 scripts of 47, all for that, and nothing else. The two of B read it as it
  was meant, and are right in everything.
- **Why it does not go on:** the mistake goes from each session to the next, so every session of those chains would count as wrong for one sentence, and
  the count of wrong sessions would say who read it how.
- **What it favoured:** B, two of two against none of four. No rule of `strict` looks at that, but it may not be chance either: the
  agents of B wrote more (78 thousand tokens, against 54 to 70). It was decided to start again with three results known, two of A and one
  of C, and none of B.
- **What changes:** that sentence, and the one of `SPEC-5.md` with the same form about a QTY ("no 0 at the start but for `0.5`"). They now say that
  the digits before the point do not start with 0 unless they are just a 0. The specs are in `experiment/haiku/spec`. The judge was already
  so, and all the rest stays, with the table of above. The six runs count for nothing in it.
