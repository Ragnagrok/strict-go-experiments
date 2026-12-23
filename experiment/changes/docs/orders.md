# Orders

| An order that is | is | holds stock | is owed |
| --- | --- | --- | --- |
| `draft` | being written: its lines can change | no | no |
| `waiting` | placed, and there is not enough for it yet | no | yes |
| `placed` | reserved, and nothing has left | yes | yes |
| `sending` | a part has left, and a part has not | what has not left | yes |
| `shipped` | all has left | no | yes |
| `cancelled` | no more | no | no |

- `order CUSTOMER`: a new order, with no lines. Orders are numbered 1, 2, 3... It writes `order 1`.
- `add ORDER SKU QTY`: a line more. If the order has one of that SKU, the line has this many more. Errors: `no order 7`,
  `no product APPLE`, `order 7 is placed` (the state it is in, if it is not a draft).
- `remove ORDER SKU`: the line of that SKU goes away. Errors: `no order 7`, `order 7 is placed`, `order 7 has no APPLE`.
- `use ORDER CODE`: the order has the discount of the code. It has one at most: another takes its place, and `use ORDER none`
  leaves it with none. Errors: `no order 7`, `no code SPRING`, `order 7 is placed`.

## Placing

`place ORDER` reserves what it has. Errors: `no order 7`, `order 7 is shipped` (if it is not a draft), `order 7 is empty`, and, if with this order the
customer would owe more than their limit, `Ana Paz would owe 30.00, over 20.00`.

- The lines are reserved one after another. A line is reserved whole in the first warehouse, in the order they were made, that has
  all of it free. If none has, what each has free is taken, in that order, until there is enough.
- **If there is not enough** of some line in all the warehouses together, the order waits: nothing is reserved for it, and it writes
  `order 7 waits for APPLE`, for the first of its lines, in the order they were added, of which there is not.
- After each command that may leave more of something free (`receive`, `arrive`, `return`, `cancel`), the orders that wait are looked at, from the one that
  began to wait first. One of which there is now enough of every line is placed, and it writes `order 7 placed`, after what the command writes.
  One of which there is not goes on waiting, and the next is looked at.

## Sending

- `ship ORDER W` sends what the order has reserved in that warehouse. `ship ORDER` sends all that is left to send, a parcel from each
  warehouse that has some, in the order in which the warehouses were made. Errors: `no order 7`, `no warehouse SOUTH`, `order 7 is draft` (if it is
  neither placed nor sending), `order 7 has nothing in SOUTH`.
- It writes the parcels it sends, numbered 1, 2, 3... in each order, with what each has in the order of the order's lines:

```
parcel 1 from MAIN: 1.25 kg APPLE, 1 PEN
parcel 2 from SOUTH: 4 PEN
```

- `cancel ORDER` is of an order that is a draft, waits, is placed or is sending. What it had reserved ends. If it was sending, what has not left is no longer in
  the order, which is then `shipped`, with a line for what did leave: each keeps the price it had, though it is now for fewer, and the
  code and the taxes are counted again on those lines. If not, it is `cancelled`. Errors: `no order 7`, `order 7 is shipped`, `order 7 has returns`.

## Returns

`return ORDER SKU QTY` and `return ORDER SKU QTY W`: the customer brings back some of what was sent, which goes to that warehouse, or to MAIN with no W, and
can be sold again. Errors: `no order 7`, `no warehouse SOUTH`, `order 7 is placed` (if it is neither sending nor shipped), `order 7 has no APPLE`,
`not enough APPLE was sent` (counting those returned before).

It gives back what was paid for them: when a line of N cost C, with its tax and its discount, X of them are C * X / N, rounded. A return gives back what
all that has been returned of that line by now is, less what was given back before: so when all of it has come back, all of C has been given
back. It writes `refund 3.21`.

## Looking at them

- `show ORDER`: the order. Error: `no order 7`.

```
order 1 Ana Paz: sending
  1.25 kg x APPLE Red apple 1.50 = 1.88
  2 x PEN Blue pen 2.00 = 4.00
code SPRING -0.59
net 5.29
tax 10% 0.17
tax 21% 0.76
total 6.22
parcel 1 from MAIN: 1.25 kg APPLE
returned 0.5 kg APPLE 0.74
```

  Its lines are in the order they were added. `code` is there if the order has one, with all that it takes, which may be `-0.00`; a `tax` for each rate that a line has
  and is not 0%, from the lowest; and `net` if there is a `code` or a `tax`. After the total go its parcels, and then a `returned` for each product with
  returns, in the order of the lines, with all that came back and all that was given back for it. The lines and the total do not change with a return.
- `orders`: a line for each order, by number. `orders placed` is only those in that state, for each of the states of the table.

```
1 Ana Paz placed 5.00
2 Bo draft 0.00
```
