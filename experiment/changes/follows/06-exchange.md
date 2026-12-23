# What follows

1. * If the new order cannot be, the return was not either: nothing is given back, the goods are not in the warehouse nor in the history, and the number of the order is not used.
   README.md: “**A command that answers with an error changes nothing.**”

   ```
   > product PEN Pen 2.00
   > product CUP Cup 5.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 2
   > place 1
   > ship 1
   parcel 1 from MAIN: 2 PEN
   > exchange 1 PEN 1 CUP
   error: not enough CUP
   > balance Ana
   Ana owes 4.00
   > history PEN
   +5 MAIN receive
   -2 MAIN ship 1
   > order Bo
   order 2
   ```

2. * It leaves more of SKU free, so the orders that wait are looked at. It is once, when all is written, and not between the `refund` and the rest.
   README.md: “**Whenever there may be more of something free, the orders that wait are looked at,** in the same command, after what it writes.”

   ```
   > product PEN Pen 2.00
   > product CUP Cup 5.00
   > receive PEN 2
   > receive CUP 1
   > order Ana
   order 1
   > add 1 PEN 2
   > place 1
   > ship 1
   parcel 1 from MAIN: 2 PEN
   > order Bo
   order 2
   > add 2 PEN 1
   > place 2
   order 2 waits for PEN
   > exchange 1 PEN 1 CUP
   refund 2.00
   order 3
   parcel 1 from MAIN: 1 CUP
   order 2 placed
   ```

3. An exchange that fails does not place the orders that wait, though for a moment there was enough.
   orders.md: “After each command that may leave more of something free”

   ```
   > product PEN Pen 2.00
   > product CUP Cup 5.00
   > receive PEN 2
   > order Ana
   order 1
   > add 1 PEN 2
   > place 1
   > ship 1
   parcel 1 from MAIN: 2 PEN
   > order Bo
   order 2
   > add 2 PEN 1
   > place 2
   order 2 waits for PEN
   > exchange 1 PEN 1 CUP
   error: not enough CUP
   > orders waiting
   2 Bo waiting 2.00
   ```

4. * The limit is looked at for the new order, with what was given back already taken from what they owe.
   accounts.md: “less what was given back for returns, less what they paid”
   orders.md: “if with this order the customer would owe more than their limit, `Ana Paz would owe 30.00, over 20.00`”

   ```
   > product PEN Pen 2.00
   > product CUP Cup 5.00
   > receive PEN 5
   > receive CUP 5
   > order Ana
   order 1
   > add 1 PEN 2
   > place 1
   > ship 1
   parcel 1 from MAIN: 2 PEN
   > limit Ana 6.00
   > exchange 1 PEN 1 CUP
   error: Ana would owe 7.00, over 6.00
   > limit Ana 7.00
   > exchange 1 PEN 1 CUP
   refund 2.00
   order 2
   parcel 1 from MAIN: 1 CUP
   > balance Ana
   Ana owes 7.00
   ```

5. What is given back is what was paid, with its discount and tax. The new order is at the prices of today, by the list of the customer and with no code.
   orders.md: “It gives back what was paid for them”
   products.md: “**The price of a line** is that of the list of its customer, if they have one and the product is in it”

   ```
   > product PEN Pen 2.00
   > product CUP Cup 5.00
   > code HALF 50%
   > receive PEN 5
   > receive CUP 5
   > order Ana
   order 1
   > add 1 PEN 2
   > use 1 HALF
   > place 1
   > ship 1
   parcel 1 from MAIN: 2 PEN
   > list TRADE CUP 4.00
   > assign Ana TRADE
   > exchange 1 PEN 1 CUP
   refund 1.00
   order 2
   parcel 1 from MAIN: 1 CUP
   > orders
   1 Ana shipped 2.00
   2 Ana shipped 4.00
   ```

6. The history has both, each with its own order, and so has the journal, with the one line of the command.
   stock.md: “After `ship` and `return` goes the number of the order”
   README.md: “**A command that changes something is kept in the journal.**”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 1
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1
   > ship 1
   parcel 1 from MAIN: 1 PEN
   > exchange 1 PEN 1 PEN
   refund 2.00
   order 2
   parcel 1 from MAIN: 1 PEN
   (stop it, and start it again with the same FILE)
   GET /history/PEN
   +1 MAIN receive
   -1 MAIN ship 1
   +1 MAIN return 1
   -1 MAIN ship 2
   ```
