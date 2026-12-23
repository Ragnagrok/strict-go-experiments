# What follows

1. * The state goes back: one that was `arrived` is `arriving`, or `asked` if nothing of it is left here.
   purchases.md: “on its way, and nothing of it has arrived”
   purchases.md: “on its way, and a part has arrived”

   ```
   > product APPLE Apple 1.00 kg
   > supplier Acme
   > buy Acme APPLE 10 0.80
   purchase 1
   > arrive 1
   > reject 1 2.5
   > purchases
   1 Acme arriving 10 kg APPLE at 0.80 (7.5 kg arrived)
   > reject 1 7.5
   > purchases asked
   1 Acme asked 10 kg APPLE at 0.80
   > reject 1 1
   error: purchase 1 is asked
   ```

2. * It is coming again, so in `report short` what is free is less and what is coming is more, and both together are the same.
   purchases.md: “**What is coming** of a product is all that was asked for and has not arrived, of the purchases that are asked or arriving.”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 10 1.00
   purchase 1
   > arrive 1
   > minimum PEN 10
   > reject 1 4
   > report short
   > minimum PEN 11
   > report short
   PEN 6 free, 4 coming, minimum 11
   ```

3. `arrive` with no QTY brings what was rejected, and `drop` says that it will not come: `dropped` if nothing is left here, though something had arrived once, and if not, for what is here.
   purchases.md: “It is `dropped` if nothing had, and if not, `arrived`, and is now for what did arrive.”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 10 1.00
   purchase 1
   > buy Acme PEN 3 1.00
   purchase 2
   > arrive 1
   > arrive 2
   > reject 1 4
   > drop 1
   > reject 2 3
   > drop 2
   > purchases
   1 Acme arrived 6 PEN at 1.00
   2 Acme dropped 3 PEN at 1.00
   > stock
   PEN 6
   ```

4. * It is a line of the history, and what there is goes down as much; what is reserved in that warehouse does not go, though there is more in another.
   README.md: “**What is in a warehouse only changes with a line in the history** of the product: the sum of its lines is what there is.”
   stock.md: “What is free is what there is and is not reserved.”

   ```
   > product PEN Pen 2.00
   > warehouse SOUTH
   > supplier Acme
   > buy Acme PEN 5 1.00 SOUTH
   purchase 1
   > arrive 1
   > order Ana
   order 1
   > add 1 PEN 4
   > place 1
   > receive PEN 9
   > reject 1 2
   error: not enough PEN in SOUTH
   > reject 1 1
   > history PEN
   +5 SOUTH arrive 1
   +9 MAIN receive
   -1 SOUTH reject 1
   > stock
   PEN 13 (4 reserved)
     MAIN 9
     SOUTH 4 (4 reserved)
   ```

5. The part of what is sold by the unit is an error before those of the state and of how much arrived.
   commands.md: “It comes after those of what there is not (the order, the product, the supplier, the purchase, the warehouse) and before the others.”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 5 1.00
   purchase 1
   > reject 1 1.5
   error: PEN is sold by the unit
   > reject 2 1.5
   error: no purchase 2
   > arrive 1 2
   > reject 1 3
   error: only 2 of purchase 1 arrived
   ```

6. When it comes again it frees some, as any arrival, and that purchase is then the last that arrived, with its cost.
   purchases.md: “that of the purchase that last had some of it arrive”
   orders.md: “After each command that may leave more of something free (`receive`, `arrive`, `return`, `cancel`)”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 5 1.00
   purchase 1
   > buy Acme PEN 5 3.00
   purchase 2
   > arrive 1
   > arrive 2
   > reject 1 2
   > report value
   PEN 8 24.00
   total 24.00
   > order Ana
   order 1
   > add 1 PEN 9
   > place 1
   order 1 waits for PEN
   > arrive 1
   order 1 placed
   > report value
   PEN 10 10.00
   total 10.00
   ```
