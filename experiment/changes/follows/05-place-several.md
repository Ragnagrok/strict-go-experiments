# What follows

1. * What the first ones wrote is not written if a later one has an error. It is a single line, as every error, and is counted as one.
   commands.md: “When something is wrong, the command writes one line, `error: ` and why, and changes nothing.”
   batch.md: “errors are those that answered one line that starts with `error: `”

   ```
   POST /run
   > product PEN Pen 2.00
   > order Ana
   order 1
   > add 1 PEN 3
   > order Ana
   order 2
   > place 1 2
   error: order 2 is empty
   GET /stats
   requests 1
   commands 5
   errors 1
   1 order 2 is empty
   ```

2. * The ones before the error are drafts again: nothing is reserved, they are not owed, and they do not wait. What comes later does not place them.
   README.md: “**A command that answers with an error changes nothing.**”

   ```
   > product PEN Pen 2.00
   > product CUP Cup 5.00
   > receive CUP 1
   > order Ana
   order 1
   > add 1 CUP 1
   > order Ana
   order 2
   > add 2 PEN 3
   > place 1 2 9
   error: no order 9
   > receive PEN 5
   > stock
   CUP 1
   PEN 5
   > orders
   1 Ana draft 5.00
   2 Ana draft 6.00
   > balance Ana
   Ana owes nothing
   ```

3. * As drafts, they cost what they cost today: the prices of the moment of the command that failed are not kept.
   products.md: “The names, prices, lists, codes and taxes of an order are those of today while it is a draft”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1 9
   error: no order 9
   > product PEN Pen 3.00
   > orders
   1 Ana draft 3.00
   ```

4. Each is over what the ones before it left: for the limit, what is owed has them in, also those that wait.
   accounts.md: “It is looked at when an order is [placed](orders.md), and only then.”
   orders.md: “if with this order the customer would owe more than their limit”

   ```
   > product PEN Pen 2.00
   > order Ana
   order 1
   > add 1 PEN 3
   > order Ana
   order 2
   > add 2 PEN 3
   > limit Ana 10.00
   > place 1 2
   error: Ana would owe 12.00, over 10.00
   > place 1
   order 1 waits for PEN
   ```

5. The same order twice is no longer a draft the second time.
   orders.md: “`order 7 is shipped` (if it is not a draft)”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1 1
   error: order 1 is placed
   > orders
   1 Ana draft 2.00
   ```

6. They begin to wait in the order in which they are written, not by number.
   orders.md: “the orders that wait are looked at, from the one that began to wait first”

   ```
   > product PEN Pen 2.00
   > order Ana
   order 1
   > add 1 PEN 3
   > order Bo
   order 2
   > add 2 PEN 3
   > place 2 1
   order 2 waits for PEN
   order 1 waits for PEN
   > receive PEN 4
   order 2 placed
   ```
