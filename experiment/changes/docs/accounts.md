# Accounts

A customer is who has an order, whatever its state. The same name is the same customer. What a customer owes is the total of each order of theirs that
is owed (the table of [orders.md](orders.md)), less what was given back for returns, less what they paid.

- `pay CUSTOMER AMOUNT`: they paid it. It may be more than what they owe. Error: `no customer Ana`.
- `balance CUSTOMER`: one of these. Error: `no customer Ana`.

```
Ana Paz owes 12.30
Ana Paz owes nothing
Ana Paz is owed 2.00
```

- `customers`: that line for each customer, in the order of their names.
- `limit CUSTOMER AMOUNT`: the most that they may owe, which may be 0.00. `limit CUSTOMER none` is no limit, as at the start.
  Error: `no customer Ana`. It is looked at when an order is [placed](orders.md), and only then.
