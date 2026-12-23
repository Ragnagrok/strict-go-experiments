# What follows

1. * Nothing of it is in FILE: if it were, it would happen when the server starts again.
   server.md: “When it starts,** FILE is run from its first line, if it exists”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 5
   POST /try
   > receive PEN 100
   > stock
   PEN 105
   (stop it, and start it again with the same FILE)
   GET /stock
   PEN 5
   ```

2. * It does not count in `/stats`, nor do its commands and its errors.
   server.md: “`requests` are those to `POST /run`.”

   ```
   POST /run
   > product PEN Pen 2.00
   POST /try
   > receive CUP 1
   error: no product CUP
   > receive
   error: bad command
   GET /stats
   requests 1
   commands 1
   errors 0
   ```

3. * All is as it was, also what is not seen at once: the number of the next order, the history, the prices of a draft that was placed only to try, and the place of each one that waits.
   orders.md: “Orders are numbered 1, 2, 3...”
   orders.md: “the orders that wait are looked at, from the one that began to wait first”

   ```
   POST /run
   > product PEN Pen 2.00
   > order Ana
   order 1
   > add 1 PEN 3
   > place 1
   order 1 waits for PEN
   > order Bo
   order 2
   > add 2 PEN 3
   > place 2
   order 2 waits for PEN
   > order Cy
   order 3
   > add 3 PEN 1
   POST /try
   > receive PEN 3
   order 1 placed
   > cancel 1
   order 2 placed
   > place 3
   order 3 waits for PEN
   > order Di
   order 4
   POST /run
   > product PEN Pen 5.00
   > order Eve
   order 4
   > history PEN
   > orders
   1 Ana waiting 6.00
   2 Bo waiting 6.00
   3 Cy draft 5.00
   4 Eve draft 0.00
   > receive PEN 3
   order 1 placed
   ```

4. * Another client that asks at that moment never sees the shop half tried, nor does what it changes get lost when the trial is undone. And who waits for an order is not answered because a trial placed it.
   server.md: “**The lines of a request run together,** with none of another in between, and each request sees all that was answered before it began.”
   server.md: “what `show 7` writes, once the order is not `waiting`; or after 2 seconds, even if it still is”

   With order 1 waiting for PEN: a client asks for `GET /order/1/wait`, and another sends `POST /try` with `receive PEN 9`, that answers `order 1 placed`. The first is answered after 2 seconds, with
   `order 1 Ana: waiting`. And while many clients send `receive PEN 1` to `/run`, 100 in all, and others send `receive PEN 1000` to `/try`, each `GET /stock` is at most `PEN 100`, and the last one is `PEN 100`.

5. What the trial sees is the shop of now, with its orders and its customers, and its own lines before each one.
   README.md: “**What clients ask at the same time does not mix:**”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 3
   POST /try
   > place 1
   > balance Ana
   Ana owes 6.00
   > ship 1
   parcel 1 from MAIN: 3 PEN
   GET /balance/Ana
   Ana owes nothing
   GET /order/1
   order 1 Ana: draft
     3 x PEN Pen 2.00 = 6.00
   total 6.00
   ```
