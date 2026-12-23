# Reports

Each is `report` and a word; another word is a bad command. Products go in the order of their SKU. When a report has nothing to say of any, it writes only its
last line, if it has one.

**What was sold** of a product in an order is what was sent of it, less what came back. When a line of N cost C, X of them are C * X / N, rounded.

- `report sales`: for each product of which some was ever sent, how much was sold in all the orders, and for how much, with discounts and taxes: in each order, what those that were
  sent cost, less what was given back for returns. And the sum of them.

```
APPLE 11.5 kg 18.20
PEN 0 0.00
total 18.20
```

- `report margin`: for the same products, how much was sold, for how much without the tax, what it cost the shop, and the difference. Without the tax is by the net of the line: in
  each order, that of those that were sent, less that of those that came back, each rounded. What it cost is all that was sold of the product by its cost of today, rounded. Where the
  [cost](purchases.md) is not known it says so.

```
APPLE 11.5 kg sold for 16.55, cost 9.20, margin 7.35
PEN 3 sold for 6.00, cost unknown
```

- `report value`: for each product of which there is any in the warehouses, how much, and what it is worth by its cost, rounded. The total is of those whose cost is known, and it says how
  many products are not in it, if there are.

```
APPLE 8.75 kg 7.00
PEN 3 unknown
total 7.00, without 1
```

- `report taxes`: for each rate of the orders that are owed (the table of [orders.md](orders.md)), from the lowest and with that of 0%, the sum of the nets and that of the
  taxes of its lines. Returns do not change it.

```
0% 12.00 0.00
10% 15.30 1.53
```

- `report short`: each product with a [minimum](stock.md) of which what is free in all the warehouses, and what is [coming](purchases.md), are together less than it.

```
APPLE 3 kg free, 4 kg coming, minimum 10 kg
PEN 0 free, 0 coming, minimum 5
```

- `report customers`: for each customer, in the order of their names, how many orders they have, whatever their state, how many of them are open (waiting, placed or
  sending), and their [balance](accounts.md).

```
Ana Paz 3 orders, 1 open, owes 12.30
Bo 1 orders, 0 open, owes nothing
```
