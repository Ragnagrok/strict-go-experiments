# Purchases

| A purchase that is | is |
| --- | --- |
| `asked` | on its way, and nothing of it has arrived |
| `arriving` | on its way, and a part has arrived |
| `arrived` | here, all that will come |
| `dropped` | no more, and nothing of it arrived |

- `supplier SUPPLIER`: a new supplier. Error: `supplier Acme exists`.
- `buy SUPPLIER SKU QTY COST` and `buy SUPPLIER SKU QTY COST W`: the shop asks the supplier for this, to come to that warehouse, or to MAIN with no W. COST is
  that of a unit, or of a kilo. Purchases are numbered 1, 2, 3... It writes `purchase 1`. Errors: `no supplier Acme`, `no product APPLE`,
  `no warehouse SOUTH`.
- `arrive PURCHASE QTY`: that much of it has arrived, at its warehouse. `arrive PURCHASE` is all that has not yet. Errors: `no purchase 3`, `purchase 3 is dropped` (if
  it is neither asked nor arriving), `purchase 3 has only 2 left` (with ` kg` where it is by the kilo).
- `drop PURCHASE`: what has not arrived will not come. It is `dropped` if nothing had, and if not, `arrived`, and is now for what did arrive. Errors: `no purchase 3`,
  `purchase 3 is arrived`.
- `purchases`: a line for each, by number, with how much was asked for and its cost, and when it is arriving, how much has. `purchases asked` is only those in
  that state, for each of the four.

```
1 Acme arriving 10 kg APPLE at 0.80 (4 kg arrived)
2 Blue Sea asked 5 PEN at 1.10
```

**What is coming** of a product is all that was asked for and has not arrived, of the purchases that are asked or arriving.

**The cost of a product** is that of the purchase that last had some of it arrive. Of one that never came from a purchase, the cost is not known, whatever
was received by `receive`.
