# Do guarantees make a change come out right?

> **It ended at its first step.** [None of the twelve sessions of Go was wrong](experiment/changes/calibration/RESULTS.md), so by the table below the comparison did not run.

Written on 2026-12-22, before anything of this is built or run, and accepted by the author that day up to the twelve sessions of Go. From the freeze on (step 5), nothing
here changes after seeing results. What building it changed, before any session, is in [the last section](#what-building-it-changed).

## What is known

- [The first experiment](EXPERIMENT.md) had 90 sessions that count, 60 with Opus 5.6 and 30 with Haiku 5.5, and **none was wrong**, in Go, strict Go
  or Hago. They say that strict Go costs 1.06 to 1.08 times Go, and Hago 1.14 to 1.15. They cannot say what a guarantee is worth.
- Of 60 mistakes put in by hand, the checker of Go caught none, that of strict Go 8 and that of Hago 10. So there is something to catch, if an
  agent makes the mistake.
- Haiku can fail in Go: in `hago/bench/agents/long`, with no skill, one of its two chains ended with 16 of 64 scripts right, and the other with 33. Most of
  that comes from one sentence that could be read in two ways.

Why did nobody fail? The program fitted in one reading, each session was told everything it had to do, and its tests followed from
that. A guarantee should be worth the most where that is not so. This looks there, and only there.

## The question

**When a change has consequences that nobody lists, in a program too long to read whole and with several clients at once, does the language
make more changes come out right? And how much does each right one cost?**

## The task

**One program, already there,** the same in the three languages: the shop of part 1 (five stages and the batch), which grows with three more
stages:

| | |
| --- | --- |
| 7 | an HTTP server: many clients at once on one shop |
| 8 | a journal on disk, and starting again from it; what cannot be written or read |
| 9 | suppliers and purchases, price lists by customer, and reports that go over everything |

It comes with `docs/`, one page for each part, and with tests: the same example scripts in the three, which cover each command once.

**Twelve changes, and each session does one,** from that same program, with a new agent. There are no chains, so a mistake does not pass on, and
every session counts by itself. A change is a page of up to 120 words, as the shop would ask for it. It says what is wanted, and not
what else it touches. All that it touches has to follow from `docs/`: "a state that holds stock counts in every report of stock" is there, and
the change only says that there is a new state.

| Changes | What is easy to forget in them | Can a checker see it? |
| --- | --- | --- |
| 2 | a value that may be missing | yes |
| 2 | a case more, in all the places that look at it | yes |
| 2 | a failure that somebody has to tell | yes |
| 2 | data that several clients share, or that is changed by who should not | in part |
| 4 | only what the program means: an order, a sum, a rule between two parts | no |

The last four are the control. If a language does better there too, what makes it better is not what its checker sees.

## What runs

| | |
| --- | --- |
| A | Go, with its skill |
| B | strict Go, with the same skill and the rules |
| C | Hago, with its skill and `AGENTS.md` |

Claude Haiku 5.5 at high effort, with the prompt of the round before. This is another round, so the three may get better **before the freeze**: Hago at
its last commit; the skill of strict Go with what stopped its agents (`State(i)`); that of Hago with `o.status` in plain sight. `strict` gets
the two rules that part 1 asked for: a map is read with its `ok`, and a bool that says if it could is not dropped.

## Before any run counts

1. **Rules and skills are finished first.** Then nobody touches them.
2. **An agent writes the twelve changes** and what each one touches. It gets `docs/` and the table above without its last column. It does not see
   the rules, the skills, nor this page, and is not told which languages there are.
3. **Three agents grow the program,** one in each language, with Opus. The three have to be right for the same judge.
4. **The judge is tried both ways.** For each change:
   - two agents that see only `docs/` and the change, and no program, say what each hidden script has to answer. Where one of them does not say
     what the judge does, the page is mended or the script goes. This is what a sentence with two readings cost the round before;
   - a program with the change done, and one that forgets what is easy to forget, in the three languages: the first has to pass and the second to fail.
5. **All is frozen,** with its hashes: programs, docs, changes, skills, checkers, judge, prompt.

## What counts

A session is **wrong** if any hidden script fails: of the change, of what the change touches, or of what was right before. The scripts with several clients
run twenty times, and one bad answer, a crash or a program that hangs is a failure.

Also told, and does not decide:

- **what a right change costs:** the tokens of all the sessions of a language, over how many came out right;
- the wrong ones by kind of change, with the four of control apart;
- the sessions whose agent said that it was done with a checker or a test failing;
- races that `go build -race` finds in the three (Hago gives Go), where no answer was bad.

## First, only Go: is it hard enough?

Twelve sessions of A, one of each change. **They do not count later.** With how many are wrong:

| Wrong of 12 | Then |
| --- | --- |
| 0 to 3 | It ends. In a program like this, Haiku with Go and tests does well enough, and there is little left for a guarantee to win. |
| 4 to 9 | It goes on. |
| 10 to 12 | Too hard to tell anything. The same twelve with Sonnet 5.5, once, and the same table; if it gives 10 or more again, it ends. |

This table looks at Go alone, so it cannot favour B or C by picking what they do well. It also says what a session costs, and with that number **the author
decides whether the rest runs.**

## Then the three

Four sessions of each change in each language, 48 in each, 144 in all, in two halves of 72, with the three languages mixed in the order.

**After the first half** it ends if neither B nor C has at least 3 wrong fewer than A in its 24. It is written as "no big
difference". It never ends early for a good result.

**At the end,** B against A and C against A: the wrong ones of each, shuffled within each change (`experiment/changes/power.py` has the same test), on
both sides, at 5 %.

| If | Then |
| --- | --- |
| C has fewer wrong than A, and B does not | Hago gives something that Go cannot get from a checker. It is what agents should write where a mistake is dear. |
| B has fewer wrong than A | The guarantees can be had in Go. Strict Go is what agents should write, unless C also has fewer wrong than B, by the same test. |
| B or C has more wrong than A | That language makes this model worse, whatever it catches. |
| None of these | Not told apart. With the costs known, that is a reason to stay in plain Go. |

If the ones that are fewer are as many fewer in the four of control as in the other eight, the row holds for the language and **not** for its guarantees, and it
is written so.

## What it can see, and what not

If Go has half of them wrong, the chance to find the difference (by `power.py`, without the stop in the middle, which takes a little away):

| Sessions of each | the other has 35 % wrong | 25 % | 20 % |
| --- | --- | --- | --- |
| 24 | 0.14 | 0.37 | 0.54 |
| 36 | 0.20 | 0.53 | 0.65 |
| 48 | 0.28 | 0.74 | 0.84 |

So it finds a language that halves the mistakes, about three times of four. One that takes away a third of them, it mostly misses, and "not told apart" will
not mean that they are the same.

## What may bias it

- **Eight of the twelve changes are of kinds that a checker may see,** and I chose the kinds. Real work may have fewer, so what this measures is the
  most that guarantees give, not what they give on an ordinary day.
- One program, one model, and changes by one agent. The three programs are by three agents, and one may be easier to change than another.
- Hago is new to every model, and has 9 kB more to read. That is part of what it costs.
- Whoever writes the rules, the skills and this page is the same, and knows the shop.

## What it costs

In thousands of tokens as `cost.py` counts them. The sessions of Haiku in the round before cost 390 to 1210, and these start with a program three times longer
but ask for less, so 600 to 1000 is a guess that the twelve of Go will correct.

| | |
| --- | --- |
| Growing the three programs, with Opus | 3000 to 5000 |
| The changes, the judge and trying it | not known; there is nothing like it to go by |
| Twelve of Go | 7000 to 12000 |
| The first half, 72 | 43000 to 72000 |
| The second half, 72 | as much again |

The whole round before was 21700.

# What building it changed

Added on 2026-12-22, before any session that counts, and before the freeze.

- **The program is smaller than was said:** 2859 lines of Go without its tests, 3532 of strict Go and 1941 of Hago (71, 87 and 72 thousand characters), and not 4000 to 5000. An agent can read all of it if it wants to. The
  three skills now say to look for what the change needs, and not to read every file. If that makes it too easy, the twelve of Go will say so.
- **The judge was tried both ways over a reference in Python, and not with programs in the three languages.** That was 36 programs right and 36 wrong, and the judge only sees what a program answers. There are twelve right ones, which
  all pass, and 24 that forget something, which all fail (`judge/self`). So nobody has shown yet that each change can be made in each language.
- **Two readers** wrote each a model of `docs/` and of the twelve changes, with no program and no answers. They say what the reference says in every script: 888 of 888, both. They had four doubts. Three were
  mended, in changes 06 and 10; one of the things that the author of 10 thought easy to forget, that the total of `report sales` has the delivery, is now said in the change. The fourth is that of 07, where one of the two saw that a line that was refused could be thought to
  go in the journal by the letter of `server.md`; both kept it out, since it does not run, and it stays as it was.
- **The three programs pass the 120 checks of the judge** with no change. Their tests are the same scripts and three of the server, and their README is the same but for the stack.
- **What looks at the clock** is tried again alone if it fails, twice, and has to pass both times: with the machine busy, it failed in all of them alike. A wrong answer is never tried again.
- **Hago is the one of 6b91ffc,** which is the same compiler as in the first experiment.
- The task of each session is `task.md`, and its directory has the program built, `docs/`, `tests/`, the skill, README.md and CHANGE.md.
