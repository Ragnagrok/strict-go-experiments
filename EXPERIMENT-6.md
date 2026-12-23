# To ask the program, second try: now the task asks for it

> **Not run.** The author ended these experiments on 2026-12-23, before it was frozen. So whether it pays to ask the program is not known: there are only the two sessions of the trial.

[EXPERIMENT-5.md](EXPERIMENT-5.md) stopped, since no agent ran `look` when only README.md and SKILL.md named it. Then two sessions that do not count (`experiment/look/trial.txt`: changes 05 and 09) had it in the task,
and both read the code with it. Both were right.

**They were not fast:** 193 and 160 s, where the old sessions of plain Go took 150 and 125 for the same changes, on another day. Part of that was a fault of `look`: they asked for some thirty names at once, the answer was longer
than a terminal of an agent shows, and they asked again in parts. That is mended: the same question went from 37 to 24 thousand characters, and there is a limit, with a list of what was left out.

## What runs

The twelve changes, program, docs, judge, prompt and model (Haiku 5.5, effort high) of EXPERIMENT-5.

| | |
| --- | --- |
| A | Go, with its skill |
| V | and `look`, whole, and a paragraph in the task (`experiment/look/task-look.md`) that says to read the code with it, and not with `cat`, `sed`, `head` or `grep` |

There is no way without the real calls. If V pays, that is the next question; if not, there is no need of it.

Both ways have in the task to write what they try in a directory of their own, and a port of their own for the server: in the round before, some crossed.

**Two halves of 24 sessions,** each with every change once in each way, 12 at the same time.

## What decides

For each change, the difference of the logarithms of the seconds, each way with the mean of its sessions. The ratio is the geometric mean of the twelve. `experiment/look/sum2.py` says which row holds.

**After the first half** it ends if V takes more than 0.95 of A, or if V has 3 wrong sessions more. It never ends early for a good result.

**At the end,** the first row that holds:

| If | Then |
| --- | --- |
| V has 3 wrong sessions more than A, or more | It harms, however fast it is. |
| V takes 0.85 of A or less, and is faster in 9 changes of 12 or more | **To ask the program pays.** Next, with and without the real calls. |
| Neither | It does not pay for changes like these, in a program of this size. |

A wrong session counts with its time. One cut from outside runs again, and is told. One that does not use `look` counts as it is, and is told. Cost, turns, what was read and the seconds before the first change are told, and do not decide.

## What it can see

By `power2.py`, with the deviation that the last round showed (0.245):

| V in truth takes | It ends at the half | It pays | It does not pay |
| --- | --- | --- | --- |
| the same as A | 0.70 | 0.01 | 0.29 |
| 0.85 | 0.13 | 0.44 | 0.43 |
| 0.75 | 0.01 | 0.92 | 0.07 |

## What I expect

V takes 1.05 of A, and it ends at the half. The two of the trial read as much as the others did, and thought as much.

## What may bias it

- `look` was tried and mended on this same program, with two of these same twelve changes.
- The program can be read whole. In a bigger one it should be worth more, and this does not say how much.
- V has to obey about how to read, and A reads as it likes. That is part of what is compared.
