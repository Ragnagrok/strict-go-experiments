# With an open model, do guarantees pay?

> **Paused.** The author put it off on 2026-12-23, after the three sessions that do not count ([PILOT.md](experiment/open/PILOT.md)) and before the freeze, since it keeps the card of the machine busy for hours. No session that counts has run, so the question is open. It goes on from step 4.

Written on 2026-12-22, before anything of it was built or run, and **accepted by the author that day.** The author asked for a round with open models, which were in the idea from the start.

## What is known

- With Opus 5.6 and Haiku 5.5, none of 102 sessions was wrong, 42 of them in plain Go ([first](EXPERIMENT.md), [second](EXPERIMENT-2.md)). There was no mistake for a guarantee to catch.
- Strict Go costs 1.06 to 1.08 times Go, and Hago 1.14 to 1.15.
- An open model that runs at home may make more mistakes, and then a guarantee may pay. Or it may manage worse with a language that it never saw, and then Hago loses more than it gives. This round can tell
  both, so here the three languages run from the start, and not only Go.

## The model

**Qwen4-35B-A3B,** of 2026-12-03, licence Apache 2.0, as compressed by Unsloth, `UD-IQ4_NL`: two files, 21.6 and 11.5 GB. It is chosen because it is recent, really open, and may fit in this machine (an RTX 3080 Ti with 12 GB, and 31 GB of
memory), with part of it out of the card. If it does not fit, `UD-Q3_K_XL`, 19.4 GB. What a compressed one does is not what the whole one does, and the results are of the compressed one.

It runs with `llama-server`, of llama.cpp, whose version is fixed in the freeze. Thinking `high` and the sampling of its card: temperature 1.0, top_p 0.95, top_k 20. No service is paid, and nothing leaves the machine.

**If it is too good or too bad** (below), there is one more model and no third: `gpt-oss-20b` if it was too good. If it was too bad, it ends, since nothing stronger fits here.

## The sessions

- **The same as in the second experiment,** from commit `59ec396`: twelve changes, three programs, `docs/`, skills, task and judge. Nothing is made harder or easier. The Hago is still that of 6b91ffc.
- **The agent is Claude Code** 2.1.356 with the same prompt, pointed at the server of this machine. The sessions before were subagents of another session, so these are not compared with them: only between the three languages.
- **Each one is in a container** that sees its own directory and the tools, with no network but the model, and without the credentials or the files of whoever runs it. An open model with a shell is not let loose in a personal machine.
- One at a time, with the three languages mixed in an order drawn before the start.
- **A session is wrong** if any hidden script fails, as before, or if it does not end in 120 minutes or 150 turns. Those that do not end are also counted apart. One that the machine breaks (the server falls, memory runs out) is void, and is
  repeated; how many, and why, is told.

## First, does it work?

Three sessions that **never count**, one in each language, with a small change that is none of the twelve. They must show:

- that the model fits, with a window of at least 160 thousand tokens: those of Haiku ended with 93 to 150;
- that it calls the tools well through this server;
- that the server does not read all the conversation again at each turn. With models of this kind of attention it is not sure, and without it a session may take three times as long;
- how long a session takes.

If it cannot use the tools, or a session takes over 90 minutes, it stops there and the author decides. **The size is set by this time and nothing else:** 48 sessions of each language if one takes up to 30 minutes, and 36 if it takes more.

## Then the three

**First look, with 12 of each,** one of each change. They count for the end.

| Wrong of 12 | Then |
| --- | --- |
| At most 3 in Go, and neither of the others has 3 more than Go | Too good: the other model, from the start. If it is the second, it ends: guarantees have little to win here either. |
| 10 or more in the three | Too bad to tell anything. It ends. |
| Strict Go or Hago differs from Go by the test, at 1 % | It ends for that language, with the row below. |
| Anything else | It goes on. |

**At the end,** each against Go: the wrong ones, shuffled within each change, on both sides, at 4 %. With the 1 % of the first look, each comparison errs at most 5 % of the times. There are two comparisons, and it is not corrected for that.

| If | Then |
| --- | --- |
| Hago has fewer wrong, and strict Go does not | With this model, Hago gives what a checker over Go does not. |
| Strict Go has fewer wrong | The guarantees can be had in Go, and they pay with this model. |
| One of them has more wrong | That language makes this model worse, whatever it catches. |
| None of these | Not told apart. |

The four changes of control are as before: if a language wins as much in them as in the other eight, it is not for its guarantees, and it is written so.

**It is also counted, and decides nothing:** the minutes and tokens of each session, those that do not end, what each checker stopped, and those that end with a checker or a test failing.

## What it can see

If Go has half of them wrong, the chance to find a language that has a quarter is about 0.74 with 48 of each, and 0.53 with 36 (`power.py`; a little less for the first look). So with 36, "not told apart" says little.

## What it costs

No tokens of Claude but for whoever runs it. The time of the machine is a guess until the first three run: another card, an RTX 3060, was measured by others at some 34 tokens a second written and 400 read. A session of Haiku wrote 26 thousand and read
some 110 thousand, which makes **17 minutes if it does as Haiku did**, and two or three times that if it thinks more or reads again.

| Sessions | At 17 minutes | At 50 minutes |
| --- | --- | --- |
| The first look, 36 | 10 hours | 30 hours |
| All, 144 (or 108) | 41 hours | 90 hours |

While it runs, the card is taken and about 14 GB of memory are too, which is what is free today with the browser and the rest open.

## In order

1. The author accepts this page.
2. The server, the container and the model: some 33 GB to download, all in one directory.
3. The three sessions that do not count. **It stops, and the author sees the times.**
4. The freeze: versions, size, order, limits.
5. The first look. **It stops, and the author decides.**
6. The rest, the test and the results.
