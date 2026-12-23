# What follows

1. * What it holds is still reserved, and it can be cancelled. Then the stock is free, and the orders that wait are looked at.
   orders.md: “`cancel ORDER` is of an order that is a draft, waits, is placed or is sending. What it had reserved ends.”
   README.md: “**Whenever there may be more of something free, the orders that wait are looked at,** in the same command”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 4
   > place 1
   > hold 1
   > stock
   PEN 5 (4 reserved)
   > order Bo
   order 2
   > add 2 PEN 3
   > place 2
   order 2 waits for PEN
   > cancel 1
   order 2 placed
   > orders
   1 Ana cancelled 8.00
   2 Bo placed 6.00
   ```

2. * It is owed: in the balance, for the limit, and in the taxes.
   accounts.md: “What a customer owes is the total of each order of theirs that is owed (the table of [orders.md](orders.md))”
   reports.md: “for each rate of the orders that are owed (the table of [orders.md](orders.md))”

   ```
   > product PEN Pen 2.00 10%
   > receive PEN 9
   > order Ana
   order 1
   > add 1 PEN 5
   > place 1
   > hold 1
   > balance Ana
   Ana owes 11.00
   > report taxes
   10% 10.00 1.00
   > limit Ana 12.00
   > order Ana
   order 2
   > add 2 PEN 1
   > place 2
   error: Ana would owe 13.20, over 12.00
   ```

3. * It is open in `report customers`, as the one that is placed.
   reports.md: “how many of them are open (waiting, placed or sending)”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1
   > hold 1
   > report customers
   Ana 1 orders, 1 open, owes 2.00
   ```

4. The other commands say its state in their errors, `orders held` is a new form, and `/orders/held` a new path. `orders placed` does not have it.
   orders.md: “`orders placed` is only those in that state, for each of the states of the table”
   server.md: “`GET /stock` `/orders` `/orders/STATE` `/customers` `/purchases`”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1
   > hold 1
   > ship 1
   error: order 1 is held
   > add 1 PEN 1
   error: order 1 is held
   > return 1 PEN 1
   error: order 1 is held
   > hold 1
   error: order 1 is held
   > orders placed
   GET /orders/held
   1 Ana held 2.00
   ```

5. It left the draft when it was placed: neither `hold` nor `resume` counts its prices again.
   README.md: “**What an order costs is that of today while it is a draft,** and that of the moment it left the draft from then on.”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1
   > product PEN Pen 3.00
   > hold 1
   > resume 1
   > orders
   1 Ana placed 2.00
   ```

6. `hold` and `resume` are kept in the journal.
   README.md: “**A command that changes something is kept in the journal.**”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1
   > hold 1
   (stop it, and start it again with the same FILE)
   GET /orders
   1 Ana held 2.00
   ```
