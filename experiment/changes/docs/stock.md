# Warehouses and stock

- `warehouse W`: a new warehouse. There is one from the start, `MAIN`. Error: `warehouse SOUTH exists`.
- `receive SKU QTY` and `receive SKU QTY W`: this many more of it arrive at that warehouse, or at MAIN with no W. Errors: `no product APPLE`,
  `no warehouse SOUTH`.
- `move SKU QTY FROM TO`: from a warehouse to another. What is reserved does not move. Errors: `no product APPLE`,
  `no warehouse SOUTH` (FROM is looked at first), `not enough APPLE in SOUTH`.
- `minimum SKU QTY`: the least that the shop wants to have of it, for `report short`. `minimum SKU none` is no minimum, as at the
  start. Error: `no product APPLE`.
- `stock`: a line for each product, in the order of their SKU, with how much there is in all the warehouses together, and how
  much of that is reserved, if any is. If there is more than one warehouse, a line follows for each one that has any of it, in the order in which
  the warehouses were made:

```
APPLE 8.75 kg (2 kg reserved)
  MAIN 6 kg (2 kg reserved)
  SOUTH 2.75 kg
PEN 0
```

What is free is what there is and is not reserved.

## The history

`history SKU` writes a line for each time that some of it came into a warehouse or left it, from the first, with how much, which warehouse and
why. Error: `no product APPLE`.

```
+10 kg MAIN receive
+20 kg SOUTH arrive 3
-4 kg MAIN move
+4 kg SOUTH move
-1.25 kg MAIN ship 1
+0.5 kg MAIN return 1
```

After `ship` and `return` goes the number of the order, and after `arrive` that of the purchase. A `move` is two lines, that of FROM first, also
from a warehouse to itself. What is reserved, or no longer is, has not moved, and is not here.
