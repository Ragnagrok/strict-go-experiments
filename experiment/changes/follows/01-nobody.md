# What follows

1. * Nobody is not a customer: there is no line for them, with an empty name or any other, in `customers` nor in `report customers`.
   accounts.md: “A customer is who has an order, whatever its state.”
   reports.md: “for each customer, in the order of their names, how many orders they have”

   ```
   > product PEN Pen 2.00
   > receive PEN 5
   > order
   order 1
   > add 1 PEN 1
   > place 1
   > order Bo
   order 2
   > customers
   Bo owes nothing
   > report customers
   Bo 1 orders, 0 open, owes nothing
   ```

2. * `order` alone was a bad command, and now it changes something: it has to be in FILE. If it is not, the shop that starts again has other orders.
   server.md: “Each line of a script whose form is right and is of a command that changes something”

   ```
   POST /run
   > product PEN Pen 2.00
   > order
   order 1
   > order Bo
   order 2
   > add 1 PEN 3
   (stop it, and start it again with the same FILE)
   GET /orders
   1 draft 6.00
   2 Bo draft 0.00
   ```

3. It is an order in all the rest: it waits, is placed when there is enough, is sent and gives back. No limit and no price list are looked for, since they are of a customer.
   products.md: “that of the list of its customer, if they have one and the product is in it, or else that of `product`”
   orders.md: “if with this order the customer would owe more than their limit”

   ```
   > product PEN Pen 2.00
   > order
   order 1
   > add 1 PEN 3
   > place 1
   order 1 waits for PEN
   > orders waiting
   1 waiting 6.00
   > receive PEN 5
   order 1 placed
   > ship 1
   parcel 1 from MAIN: 3 PEN
   > return 1 PEN 1
   refund 2.00
   > show 1
   order 1: shipped
     3 x PEN Pen 2.00 = 6.00
   total 6.00
   parcel 1 from MAIN: 3 PEN
   returned 1 PEN 2.00
   ```

4. It is in the sales and in the taxes, though it is in the balance of no one.
   reports.md: “for each rate of the orders that are owed (the table of [orders.md](orders.md))”

   ```
   > product PEN Pen 2.00 10%
   > receive PEN 5
   > order
   order 1
   > add 1 PEN 5
   > place 1
   > ship 1
   parcel 1 from MAIN: 5 PEN
   > report sales
   PEN 5 11.00
   total 11.00
   > report taxes
   10% 10.00 1.00
   > customers
   ```

5. An empty name is still no name, and `none` is still one that a customer may have.
   commands.md: “it has at least one character, and no quotes inside”

   ```
   > order ""
   error: bad command
   > order none
   order 1
   > orders
   1 none draft 0.00
   ```
