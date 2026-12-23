# What follows

1. * If the first order is cancelled, the customer can use it again.
   orders.md: “If not, it is `cancelled`.”

   ```
   > product PEN Pen 2.00
   > code HELLO 10% once
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > use 1 HELLO
   > order Ana
   order 2
   > add 2 PEN 1
   > use 2 HELLO
   > place 1
   > place 2
   error: Ana has used HELLO
   > cancel 1
   > place 2
   > orders
   1 Ana cancelled 1.80
   2 Ana placed 1.80
   ```

2. * But if a part had left, `cancel` leaves it `shipped`, with its discount, and then it is used.
   orders.md: “If it was sending, what has not left is no longer in the order, which is then `shipped`”

   ```
   > product PEN Pen 2.00
   > code HELLO 10% once
   > warehouse SOUTH
   > receive PEN 1
   > receive PEN 1 SOUTH
   > order Ana
   order 1
   > add 1 PEN 2
   > use 1 HELLO
   > place 1
   > ship 1 MAIN
   parcel 1 from MAIN: 1 PEN
   > cancel 1
   > order Ana
   order 2
   > add 2 PEN 1
   > use 2 HELLO
   > place 2
   error: Ana has used HELLO
   ```

3. * One that waits uses it. When there is enough for it, it is placed with no more questions: it does not find itself, nor anything given again meanwhile.
   orders.md: “One of which there is now enough of every line is placed, and it writes `order 7 placed`”

   ```
   > product PEN Pen 2.00
   > code HELLO 10%
   > order Ana
   order 1
   > add 1 PEN 1
   > use 1 HELLO
   > place 1
   order 1 waits for PEN
   > order Ana
   order 2
   > add 2 PEN 1
   > use 2 HELLO
   > place 2
   order 2 waits for PEN
   > code HELLO 20% once
   > receive PEN 5
   order 1 placed
   order 2 placed
   > orders
   1 Ana placed 1.80
   2 Ana placed 1.80
   > order Ana
   order 3
   > add 3 PEN 1
   > use 3 HELLO
   > place 3
   error: Ana has used HELLO
   ```

4. The one that could not be placed is as it was, a draft with its code. It can leave the code, and be placed.
   README.md: “**A command that answers with an error changes nothing.**”
   orders.md: “`use ORDER none` leaves it with none”

   ```
   > product PEN Pen 2.00
   > code HELLO 10% once
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > use 1 HELLO
   > place 1
   > order Ana
   order 2
   > add 2 PEN 1
   > use 2 HELLO
   > place 2
   error: Ana has used HELLO
   > orders draft
   2 Ana draft 1.80
   > use 2 none
   > place 2
   > orders placed
   1 Ana placed 1.80
   2 Ana placed 2.00
   ```

5. A code given again is the new one in all: with no `once`, it is for as many orders as before.
   products.md: “The same code given again is the new one.”

   ```
   > product PEN Pen 2.00
   > code HELLO 10% once PEN
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 1
   > use 1 HELLO
   > place 1
   > order Ana
   order 2
   > add 2 PEN 1
   > use 2 HELLO
   > code HELLO 10% PEN
   > place 2
   ```

6. Each customer has their own turn, and the same name, with quotes or without, is one customer. `once` is only after the discount.
   accounts.md: “The same name is the same customer.”
   commands.md: “with nothing more and nothing less, it is `error: bad command`”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > code HELLO 10% PEN once
   error: bad command
   > code HELLO 10% once PEN
   > order Ana
   order 1
   > add 1 PEN 1
   > use 1 HELLO
   > place 1
   > order Bo
   order 2
   > add 2 PEN 1
   > use 2 HELLO
   > place 2
   > order "Ana"
   order 3
   > add 3 PEN 1
   > use 3 HELLO
   > place 3
   error: Ana has used HELLO
   ```
