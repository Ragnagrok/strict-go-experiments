# The three that do not count

Run on 2026-12-23: Qwen4-35B-A3B `UD-IQ4_NL`, llama.cpp b13637, Claude Code 2.1.356, one session in each language, with a small change that is none of the twelve ([CHANGE.md](pilot/CHANGE.md)): a command that counts products.

| | Go | Strict Go | Hago |
| --- | --- | --- | --- |
| Time | 6 min 7 s | 4 min 36 s | 5 min 55 s |
| Turns | 23 | 23 | 29 |
| Written, tokens | 10416 | 6852 | 9853 |
| Longest conversation, tokens | 44266 | 41361 | 44405 |
| The 120 checks of the shop | 120 | 120 | 120 |
| The new command, 6 answers by hand | right | right | right |

- **It fits,** with a window of 196608 tokens: 11 GB of the card with the desktop, and the rest in memory. The server chooses what goes where.
- **It uses the tools** through this server: one call of a tool with an error in the three sessions.
- **It does not read all again** at each turn: 37 thousand tokens read in each session, and 489 to 779 thousand taken from what it had. That is with `-cms 1024`.
- It reads some 400 tokens a second and writes some 40.
- In the container Hago did not compile until `LANG=C.UTF-8` was set. It was found before any session.

**The size, by the rule of EXPERIMENT-3:** none takes over 30 minutes, so it is 48 of each language, 144. But this change is smaller than the twelve, so theirs will take longer: how much is not known. If the first look takes over 30 minutes a session on average, the size
goes down to 36 of each before its answers are looked at.
