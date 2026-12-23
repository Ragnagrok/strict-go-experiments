# What follows

1. * What was paid goes too, and so does what was given back: OTHER owes what both owed together.
   accounts.md: “less what was given back for returns, less what they paid”

   ```
   > product PEN Pen 2.00
   > receive PEN 9
   > order AnaP
   order 1
   > add 1 PEN 4
   > place 1
   > ship 1
   parcel 1 from MAIN: 4 PEN
   > return 1 PEN 1
   refund 2.00
   > pay AnaP 5.00
   > order Ana
   order 2
   > add 2 PEN 2
   > place 2
   > merge AnaP Ana
   > customers
   Ana owes 5.00
   > report customers
   Ana 2 orders, 1 open, owes 5.00
   ```

2. * A draft of the first costs now by the list of OTHER, or by none. One that has left the draft keeps its prices.
   products.md: “The names, prices, lists, codes and taxes of an order are those of today while it is a draft”
   README.md: “**What an order costs is that of today while it is a draft,**”

   ```
   > product PEN Pen 2.00
   > receive PEN 9
   > list TRADE PEN 1.00
   > order AnaP
   order 1
   > add 1 PEN 1
   > order AnaP
   order 2
   > add 2 PEN 1
   > assign AnaP TRADE
   > place 1
   > order Ana
   order 3
   > merge AnaP Ana
   > orders
   1 Ana placed 1.00
   2 Ana draft 2.00
   3 Ana draft 0.00
   ```

3. * The first is not a customer any more. If the name comes again, it is a new one, with no limit, no list and nothing paid.
   accounts.md: “`limit CUSTOMER none` is no limit, as at the start”
   accounts.md: “A customer is who has an order, whatever its state.”

   ```
   > product PEN Pen 2.00
   > receive PEN 9
   > list TRADE PEN 1.00
   > order AnaP
   order 1
   > limit AnaP 0.00
   > assign AnaP TRADE
   > pay AnaP 5.00
   > order Ana
   order 2
   > merge AnaP Ana
   > balance AnaP
   error: no customer AnaP
   > pay AnaP 1.00
   error: no customer AnaP
   > order AnaP
   order 3
   > add 3 PEN 1
   > place 3
   > customers
   Ana is owed 5.00
   AnaP owes 2.00
   ```

4. They may owe more than the limit of OTHER after it, and that is no error; the next order that is placed finds it. The one that waited is placed all the same.
   accounts.md: “It is looked at when an order is [placed](orders.md), and only then.”

   ```
   > product PEN Pen 2.00
   > order AnaP
   order 1
   > add 1 PEN 5
   > place 1
   order 1 waits for PEN
   > order Ana
   order 2
   > add 2 PEN 1
   > limit Ana 4.00
   > merge AnaP Ana
   > place 2
   error: Ana would owe 12.00, over 4.00
   > receive PEN 5
   order 1 placed
   > show 1
   order 1 Ana: placed
     5 x PEN Pen 2.00 = 10.00
   total 10.00
   ```

5. It is kept in the journal, and in the paths too the old name is no one.
   README.md: “**A command that changes something is kept in the journal.**”
   server.md: “When a `GET` answers an error, `error: no order 7`, the status is 400.”

   ```
   POST /run
   > order "Ana P"
   order 1
   > order "Ana Paz"
   order 2
   > pay "Ana P" 3.00
   > merge "Ana P" "Ana Paz"
   > merge "Ana Paz" "Ana Paz"
   error: same customer
   (stop it, and start it again with the same FILE)
   GET /balance/Ana%20Paz
   Ana Paz is owed 3.00
   GET /balance/Ana%20P
   error: no customer Ana P
   ```
