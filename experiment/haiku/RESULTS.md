# A round with Haiku: does a checker make a weaker model right?

2026-12-22, with Haiku 5.5 at high effort. Two chains of five sessions in Go with a skill (A), in strict Go (B) and in Hago at 77005f1 (C):
thirty sessions, each by a new agent. The criterion was written before ([EXPERIMENT.md](../../EXPERIMENT.md)). `log.txt` has every run, `sum.py` makes
the numbers, and `shops/` has the programs at the end.

## What it says

**It ends in the first row: Haiku does not fail here either.** None of the thirty sessions was wrong, and none ended with its own checker or tests
failing. Go left no mistakes to prevent, so this task cannot say what the guarantees of the others are worth. That needs a harder task or a weaker model.

| In thousands | Wrong | Chains | Average | Over A | Turns | Written | The program at the end |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go (A) | 0 of 10 | 3435, 3305 | 3370 | 1.00 | 56.5 | 393 | 1501 lines, 40k characters |
| Strict Go (B) | 0 of 10 | 3623, 3660 | 3641 | 1.08 | 64 | 403 | 1675 lines, 47k |
| Hago (C) | 0 of 10 | 3725, 3969 | 3847 | 1.14 | 89 | 397 | 956 lines, 42k |

| Session | 1 | 2 | 3 | 4 | 5 |
| --- | --- | --- | --- | --- | --- |
| Go | 475 | 581 | 751 | 675 | 887 |
| Strict Go | 475 | 655 | 739 | 636 | 1137 |
| Hago | 559 | 746 | 756 | 677 | 1108 |

- **The costs over Go are much like those of Opus** (1.06 and 1.15 in [part 2](../part2/RESULTS.md)). With two chains of each, that is no proof of its own.
- **Haiku uses 3.4 times the tokens of Opus** for the same work in Go (3370 against 984), counted the same way.
- **Hago's compiler stopped nine of the ten sessions of C,** with 55 messages, and 36 of them are one mistake: reading a field as a function,
  `status o`, as in Haskell, where Hago wants `o.status`. 29 of the 36 are in the first two sessions of one chain. `AGENTS.md` says it, and the message says
  how to write it. All were mended before the end.
- **`strict` stopped four of the ten sessions of B,** with 12 messages: 8 of nil and 4 of check. Go's own compiler stopped four of the ten of A.

What a checker stopped was mended in the session, and Go with its tests got to the same place without it. So these messages do not count as mistakes prevented.

## What to take with care

- **A first round was thrown away** after one session of each chain (`void/`), because a sentence of the spec could be read in two ways. There the two
  of B were right, and the two of A and the two of C were wrong, all for that sentence. It was begun again with two of A and one of C known. The
  sentence was mended for all, so whatever made B read it well was not tested here.
- **Two chains only say whether to go on.** Zero wrong of ten does not mean that Haiku never fails in this task.
- **Agents left files of their own in the directory that the six chains share** (backups, inputs to try), though the prompt forbids it, and some
  listed it. In the transcripts, none opened the code of another chain.
- Messages are counted in all the output of the tools (`messages.py`, for Hago). In part 2 long outputs were left out, so its "two of twenty" for Hago
  may be low, and is not to be compared with the nine of ten.
