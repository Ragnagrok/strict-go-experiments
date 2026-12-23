# How the mistakes of part 1 go in, and how they are counted

Written on 2026-12-22, with [MISTAKES.md](MISTAKES.md) written and the three programs not yet.

1. The three programs are right for `judge.py` in the fifth stage and for `many.py`, and pass their own checks and
   tests, before any mistake goes in. If one is not, it is mended first.
2. **One agent puts the 60 in,** the 20 in each program, so that a mistake is the same in the three. It gets the
   programs as `p1`, `p2` and `p3`, without their README, is not told of any checker, and runs none, nor a compiler.
3. Each is a patch over the right program, by itself: **the most direct way to write the mistake in that program,** as
   if its author had never thought of what is missing. It adds nothing to get around a type or a compiler, and says
   if it had to change how the program represents something.
4. When there is no way to write it, the agent says why. It counts as caught, and is listed apart.
5. What is run on each one, and where it is caught first:

| | Checker | Tests |
| --- | --- | --- |
| Go | `go build` and `go vet` | `go test -race` with the tests of the program |
| Strict Go | the same, and `strict` as it was frozen | the same |
| Hago | `hago check` and `hago build` | `hago test` |

6. It is caught by the checker only if what it says is about the mistake. A slip of the patch (a name that is not there)
   is mended and run again. What the checker says is kept in the results, for others to judge.
7. One that nobody's checker catches is run with the situation of MISTAKES.md, to see that it does go wrong. If it does
   not, the patch is not that mistake, and is done again.
8. The tests are those that each agent wrote for its program, so they are told but do not decide.
