# What follows

1. * There are now three ways, and none can be changed for another. The error says the way that the product has, not the one that was asked for.
   products.md: “Error, for a product that there is: `APPLE is sold by the kilo` or `PEN is sold by the unit`, if it was sold in the other way.”

   ```
   > product APPLE Apple 1.00 kg
   > product ROPE Rope 1.20 m
   > product PEN Pen 2.00
   > product ROPE Rope 1.20 kg
   error: ROPE is sold by the metre
   > product ROPE Rope 1.20
   error: ROPE is sold by the metre
   > product APPLE Apple 1.00 m
   error: APPLE is sold by the kilo
   > product PEN Pen 2.00 m
   error: PEN is sold by the unit
   > product ROPE Rope 1.30 10% m
   ```

2. * The error of a purchase with less left has its own ` kg` in the text, and there it is ` m`. So has the part that arrived.
   purchases.md: “`purchase 3 has only 2 left` (with ` kg` where it is by the kilo)”

   ```
   > product ROPE Rope 1.20 m
   > supplier Acme
   > buy Acme ROPE 10 0.80
   purchase 1
   > arrive 1 7.5
   > arrive 1 3
   error: purchase 1 has only 2.5 m left
   > purchases
   1 Acme arriving 10 m ROPE at 0.80 (7.5 m arrived)
   ```

3. In the order, its parcels and its returns, also next to products of the other ways.
   orders.md: “It writes the parcels it sends, numbered 1, 2, 3... in each order, with what each has in the order of the order's lines”

   ```
   > product ROPE Rope 1.20 m
   > product PEN Pen 2.00
   > receive ROPE 10
   > receive PEN 1
   > order Bo
   order 1
   > add 1 ROPE 1.255
   > add 1 PEN 1
   > place 1
   > ship 1
   parcel 1 from MAIN: 1.255 m ROPE, 1 PEN
   > return 1 ROPE 0.5
   refund 0.60
   > show 1
   order 1 Bo: shipped
     1.255 m x ROPE Rope 1.20 = 1.51
     1 x PEN Pen 2.00 = 2.00
   total 3.51
   parcel 1 from MAIN: 1.255 m ROPE, 1 PEN
   returned 0.5 m ROPE 0.60
   ```

4. In the stock, with what is reserved and with nothing, and in the history.
   commands.md: “A quantity of what is sold by the kilo has ` kg` after it, and no decimals that say nothing: `2.5 kg`, `3 kg`, `0.125 kg`, `0 kg`.”

   ```
   > product ROPE Rope 1.20 m
   > stock
   ROPE 0 m
   > receive ROPE 8.50
   > order Bo
   order 1
   > add 1 ROPE 3
   > place 1
   > stock
   ROPE 8.5 m (3 m reserved)
   > history ROPE
   +8.5 m MAIN receive
   ```

5. * In each report that writes quantities, up to the three of `report short`.
   reports.md: “each product with a [minimum](stock.md) of which what is free in all the warehouses, and what is [coming](purchases.md), are together less than it”

   ```
   > product ROPE Rope 1.20 m
   > supplier Acme
   > buy Acme ROPE 4 0.80
   purchase 1
   > arrive 1 2.5
   > minimum ROPE 10
   > report short
   ROPE 2.5 m free, 1.5 m coming, minimum 10 m
   > report value
   ROPE 2.5 m 2.00
   total 2.00
   ```
