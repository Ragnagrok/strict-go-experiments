# `look`: nobody ran it, so this says nothing of what it is worth

2026-12-23. The first of the three rounds of [EXPERIMENT-5.md](../../EXPERIMENT-5.md): changes 01 to 04 in the three ways, twelve sessions of Haiku 5.5. `log.txt` has them.

**It was stopped here, which the protocol did not foresee.** None of the eight agents that had `look` ran it, not once. The other 24 sessions would have compared Go with Go. No row of the table is claimed.

- **They knew of it.** The eight read the section of README.md and the first step of SKILL.md, which names `look` where that of A names `grep`. Then they read `docs/` and the files with `cat` and `grep`, as those of A did.
- **All twelve were right.**
- **The times are noise,** since the three ways did the same: A 120 s, N 112, V 153 on average, with V over A at 1.25. That is how far apart four sessions of the same thing can be.
- **The noise is more than was supposed.** Within a change, the time of a session varies by itself by about 25 % (`power.py` was read at 20). With one session of each, a gain of 25 % would be found 3 times of 4; with two of each, 9 of 10.

## What to take from it

A tool that is told of in a README does not take the place of `cat` for this model. What it costs to have it used is part of what it costs.

## What went out of its place

Some agents wrote or copied files beside their directory. a04 and v02 started their server at the same port at the same time, and a04 saw lines of the other in its journal. The judge runs apart, and does not see that.
