# What follows

1. * If the last that arrived has no cost, that of the product is not known, though one before had it. It is not that of the one before, nor 0.00.
   purchases.md: “**The cost of a product** is that of the purchase that last had some of it arrive.”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 4 1.00
   purchase 1
   > arrive 1
   > buy Acme PEN 6 unknown
   purchase 2
   > arrive 2
   > report value
   PEN 10 unknown
   total 0.00, without 1
   ```

2. * `cost` changes the cost of the purchase, and the product has it only if that purchase is the last of which some arrived: not if another came later, nor if nothing of it has arrived.
   purchases.md: “that of the purchase that last had some of it arrive”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 4 unknown
   purchase 1
   > buy Acme PEN 6 1.50
   purchase 2
   > buy Acme PEN 5 unknown
   purchase 3
   > arrive 1
   > arrive 2
   > cost 1 9.00
   > cost 3 7.00
   > report value
   PEN 10 15.00
   total 15.00
   ```

3. * When it is said after the goods arrived, the reports have it at once, also for what was sold before.
   reports.md: “What it cost is all that was sold of the product by its cost of today, rounded. Where the [cost](purchases.md) is not known it says so.”
   README.md: “**What the shop does not know, it says so.** It does not count it as nothing.”

   ```
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 5 unknown
   purchase 1
   > arrive 1
   > order Bo
   order 1
   > add 1 PEN 3
   > place 1
   > ship 1
   parcel 1 from MAIN: 3 PEN
   > report margin
   PEN 3 sold for 6.00, cost unknown
   > cost 1 1.10
   > report margin
   PEN 3 sold for 6.00, cost 3.30, margin 2.70
   ```

4. `purchases` writes `unknown` in every state, next to how much arrived.
   purchases.md: “with how much was asked for and its cost, and when it is arriving, how much has”

   ```
   > product APPLE Apple 1.00 kg
   > supplier Acme
   > buy Acme APPLE 10 unknown
   purchase 1
   > arrive 1 4
   > purchases arriving
   1 Acme arriving 10 kg APPLE at unknown (4 kg arrived)
   > drop 1
   > purchases
   1 Acme arrived 4 kg APPLE at unknown
   ```

5. `cost` changes something, so it is kept in the journal, and so is the `buy` with `unknown`.
   README.md: “**A command that changes something is kept in the journal.**”

   ```
   POST /run
   > product PEN Pen 2.00
   > supplier Acme
   > buy Acme PEN 5 unknown
   purchase 1
   > cost 1 1.10
   (stop it, and start it again with the same FILE)
   GET /purchases
   1 Acme asked 5 PEN at 1.10
   ```
