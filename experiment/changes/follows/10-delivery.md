# What follows

1. * What the customer owes has it, and so does what they would owe when the order is placed.
   accounts.md: “What a customer owes is the total of each order of theirs that is owed”
   orders.md: “if with this order the customer would owe more than their limit”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 2
   > delivery 1 3.00
   > limit Ana 6.00
   > place 1
   error: Ana would owe 7.00, over 6.00
   > limit Ana none
   > place 1
   > customers
   Ana owes 7.00
   > orders
   1 Ana placed 7.00
   ```

2. * It is in `report taxes`, in the rate of 0%, also when no product has it, from the moment the order is owed.
   reports.md: “from the lowest and with that of 0%, the sum of the nets and that of the taxes of its lines”

   ```
   > product PEN Pen 2.00 10%
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 5
   > delivery 1 3.00
   > report taxes
   > place 1
   > report taxes
   0% 3.00 0.00
   10% 10.00 1.00
   ```

3. * The total of `report sales` has it: it is the sum of the lines above. With one parcel sent, it is all there; with everything returned, it still is.
   reports.md: “And the sum of them.”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order Ana
   order 1
   > add 1 PEN 2
   > delivery 1 3.00
   > place 1
   > report sales
   total 0.00
   > ship 1
   parcel 1 from MAIN: 2 PEN
   > return 1 PEN 2
   refund 4.00
   > report sales
   PEN 0 0.00
   delivery 3.00
   total 3.00
   > balance Ana
   Ana owes 3.00
   ```

4. A code for all, also one with an amount larger than what the products cost, leaves it whole.
   products.md: “until the amount is used up, and never more than they cost”

   ```
   > product PEN Pen 2.00 10%
   > code GIFT 50.00
   > order Ana
   order 1
   > add 1 PEN 2
   > use 1 GIFT
   > delivery 1 3.00
   > show 1
   order 1 Ana: draft
     2 x PEN Pen 2.00 = 4.00
   delivery 3.00
   code GIFT -4.00
   net 3.00
   tax 10% 0.00
   total 3.00
   ```

5. When what has not left is cancelled, the order is counted again, with the delivery in it.
   orders.md: “which is then `shipped`, with a line for what did leave”

   ```
   > product PEN Pen 2.00
   > warehouse SOUTH
   > receive PEN 1
   > receive PEN 1 SOUTH
   > order Ana
   order 1
   > add 1 PEN 2
   > delivery 1 3.00
   > place 1
   > ship 1 SOUTH
   parcel 1 from SOUTH: 1 PEN
   > cancel 1
   > balance Ana
   Ana owes 5.00
   ```

6. AMOUNT may be 0.00 here, and then there is no line and no `net`; `delivery` is kept in the journal.
   commands.md: “It is above 0.00, but where it says that it may be 0.00”
   README.md: “**A command that changes something is kept in the journal.**”

   ```
   POST /run
   > product PEN Pen 2.00
   > order Ana
   order 1
   > delivery 1 3.00
   > place 1
   error: order 1 is empty
   > order Bo
   order 2
   > delivery 2 3.00
   > delivery 2 0.00
   > show 2
   order 2 Bo: draft
   total 0.00
   (stop it, and start it again with the same FILE)
   GET /orders
   1 Ana draft 3.00
   2 Bo draft 0.00
   ```
