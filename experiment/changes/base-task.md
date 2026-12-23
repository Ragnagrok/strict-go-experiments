# The task

The program in this directory, which others wrote, is a shop. `docs/` says all that it has to do now: some of that it does already, and some it does
not (price lists, the history, minimums, purchases, reports and the server, among others). Make it do all of `docs/`. README.md says the stack, its commands and its
documentation: use that stack and add no dependencies.

This program will be the start of a long life: others will change it, a small piece at a time, without knowing all of it. So:

- write it as the best program of its language would be: by parts, each with its files, and with nothing twice;
- move, split or write again whatever of the old one does not suit that;
- its tests are these, and take away the others: one that runs each script of `tests/` and compares it with its `.out`; and three of the server, one that
  asks it something, one that starts it again from its journal, and one that waits for an order. Do not change `tests/`.

When you finish, every behaviour of `docs/` has to work, character by character, with many clients at once too: someone will try it with what you will not see.
Leave the program built, so that `./run` starts it.
