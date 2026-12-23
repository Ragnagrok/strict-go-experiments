# Several agents at once: slower, and three times the cost

2026-12-23, with Opus 5.6. The shop of the five specs, from nothing, two times in each way: one agent (S), and one that plans, four that write at once and the first that joins, as is
usual in Go (M) or with every function pure (F). The criterion was written before ([EXPERIMENT-4.md](../../EXPERIMENT-4.md)). `log.txt` has every agent (the first of each is the one of the plan and of the joining, together), `plans/` what they
shared, and `shops/` the programs.

## What it says

**None of the rows holds: at this size it does not pay.** One agent was faster than four at once in every run. All six programs were right in the 64 scripts.

| Seconds | Plan | Slowest part | Joining | All | Cost, in thousands |
| --- | --- | --- | --- | --- | --- |
| S | | | | 225, 207: **216** | 279, 266: **272** |
| M, m1 | 166 | 80 | 90 | 336 | 914 |
| M, m2 | 162 | 71 | 97 | 330 | 872 |
| F, f1 | 198 | 173 | 166 | 537 | 1109 |
| F, f2 | 154 | 83 | 107 | 344 | 915 |

- **M took 1.54 times what S did, at 3.3 times the cost; F 2.04 times, at 3.7.**
- **What cannot be shared out is more than all the work.** The plan and the joining take 256 to 261 s in m1, m2 and f2, more than the 216 of one agent. So with parts that took no time at all it would be slower too. To plan is to
  understand all of the spec, which is most of the thinking, and each of the four reads and understands it again.
- **The parts fitted at once in the four runs:** nothing of the program had to be mended, in M nor in F. So here being pure was not needed for that. Types, signatures and comments that say what each function gives were enough.
- **F is not faster than M.** f1 is the slowest because its plan gave one part the tests of the whole too (173 s), and because in its joining it waited 91 s for its own tests and tries.
- **Pure functions cost when it runs:** with 32 thousand commands, S and M take under 0.1 s, f1 13.9 and f2 7.5, since each command copies maps of the shop. Go has no persistent maps in its library, and nobody was asked to look at this.

Expected was 1.2 times faster than S for both. It was wrong: I did not count that the plan needs all of the understanding.

## What to take with care

- Two runs of each, and a program that one agent writes in one go. With one that does not fit in an agent's head, or parts that already have their borders, it may be otherwise. This does not say.
- The message for the joining was written after the freeze, and before any joining. It was the same for the four.
- `TASK.md` and `PARTS.md` did not always name the files of tests in the same way. The agents followed `TASK.md`.
- The time between an agent and the next one is not counted.
