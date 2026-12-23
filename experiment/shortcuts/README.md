# Three shortcuts

The numbers of the article *Lo que cuesta es entender*
([español](https://blog.ragnagrok.com/es/2026-12-23-lo-que-cuesta-es-entender),
[English](https://blog.ragnagrok.com/en/2026-12-23-lo-que-cuesta-es-entender)), from three rounds that were run for
other questions: several agents at once ([../parallel](../parallel/RESULTS.md)), a table of commands
([../table](../table/RESULTS.md)), and a cheaper model ([../haiku](../haiku/RESULTS.md), against the sessions of Go of
[../pilot](../pilot/RESULTS.md) and [../part2](../part2/RESULTS.md)).

`python3 article.py` prints them, and `../../check.sh` compares them with [expected.txt](expected.txt).

[sessions.txt](sessions.txt) has the 90 sessions of those three rounds of part 2, the pilot and Haiku: their time, their
tokens, the cost of `cost.py`, and dollars. The time and the dollars come from the transcripts, which are not here; they
were matched to the lines of the logs by their cost. The dollars are request by request, with the prices of
[the pricing page](https://platform.claude.com/docs/en/about-claude/pricing) on 2026-12-23, per million tokens:

| | Input | Cache write (5 min) | Cache hit | Output |
| --- | --- | --- | --- | --- |
| Opus 5.6 | 4 | 5 | 0.20 | 20 |
| Haiku 5.5, prompt up to 100k | 0.10 | 0.125 | 0.01 | 0.50 |
| Haiku 5.5, prompt over 100k | 0.50 | 0.625 | 0.05 | 2.50 |

In the sessions of Go, 64 of Haiku's 113 requests had a prompt over 100k, and none of Opus's 103.
