# Does it help an agent to ask the program, as in Pharo?

> **Accepted by the author on 2026-12-23, and frozen before any session.** Nothing here changes after seeing results.
>
> **Stopped after its first round:** [no agent ran `look`](experiment/look/RESULTS.md).

The author asked if a live environment like that of Pharo Smalltalk would make agents faster in Go. What a running image gives is mostly that one asks it: who calls this, what is in
this object. `look` ([experiment/look/tool](experiment/look/tool)) does that for Go with no image: it gives, in one answer, a function, who uses it, what it uses, and **real calls of it**, noted
while the tests run, with what each one changed. `look Shop.Place` says `s.orders[0].state: "draft" -> "waiting"`.

## What is known

In the twelve sessions of [EXPERIMENT-2.md](EXPERIMENT-2.md) (Haiku 5.5, plain Go, a change each in a shop of 3000 lines), all right, a session took 139 s, and 85 of them, 8.8 turns of 15.6,
went before the first change to a file. The agents read nearly all of the program. If `look` made that half as long and nothing else changed, a session would take 0.7 of what it does.

## What runs

The same twelve changes, program, docs, judge, prompt and model (Haiku 5.5, effort high). Each session is a new agent, from the same program.

| | |
| --- | --- |
| A | Go, with its skill, as it was |
| N | and `look`, without the real calls: only the text, the uses and the types |
| V | and `look`, whole |

N and V have a section on `look` in README.md, and the first step of their skill names it where that of A names `grep`. N is there to tell what is alive from what `gopls` could give.

36 sessions, in three rounds of 12: four changes, each in the three ways at the same time. The twelve old ones of A do not count.

## What decides

The time of a session, as `experiment/table/time.py` measures it. For two ways, the ratio is the geometric mean of the twelve ratios, one for each change. The first row that holds
(`experiment/look/sum.py` says which):

| If | Then |
| --- | --- |
| N or V has 3 wrong sessions more than A, or more | It harms, however fast it is. |
| V takes 0.85 of A or less, and 0.90 of N or less, and is faster in 9 changes of 12 or more, against each | **What is alive pays.** `look` is made well, and tried on another program. |
| V or N takes 0.85 of A or less, and is faster in 9 of 12 or more | To look pays, and what is alive is not told apart from navigating. |
| None of these | It does not pay for changes like these. |

A session is wrong if any check of the judge fails. A wrong one counts with its time, and is told. One that is cut from outside (a limit of the plan, the network) runs again, and is told. An agent that does not use
`look` counts as it is.

Also told, and does not decide: cost, turns, seconds and turns before the first change, what was read, and how many times `look` ran.

## What it can see

By `power.py`, if the time of a session varies by itself by 20 % (not known; 15 and 30 are there too):

| In truth | What is alive pays | To look pays | It does not pay |
| --- | --- | --- | --- |
| nothing changes | 0.01 | 0.02 | 0.97 |
| V and N take 0.85 | 0.04 | 0.55 | 0.41 |
| V and N take 0.75 | 0.04 | 0.92 | 0.04 |
| V takes 0.75, and N as A | 0.80 | 0.07 | 0.12 |

So it finds a big gain. One of 15 % it misses nearly half of the time.

## What I expect

N 0.95 and V 0.93: it does not pay. Haiku likes to read whole files, and most of its time is thinking, that reading less may not shorten.

## What may bias it

- `look` was tried on this same program, and its tests go through nearly every function (all but 7). With poor tests there is less to see.
- The program is small enough to be read whole. In a bigger one, `look` should be worth more, and this does not say how much.
- In the twelve sessions of before none was wrong, so this will hardly say if it helps to be right.
- One model, and one session for each change and way.
