# The four parts

All are written and put together. `shop/types.go` and `shop/commands.go` are the types that all share, and the comment of each function is
its contract. The tests of part N are in `shop/partN_test.go`, and those of the whole in `shop/shop_test.go`.

| | Files in `shop/` | What of SPEC.md |
| --- | --- | --- |
| 1 | `shop.go`, `text.go`, `read.go` | The form of every command, in all five sections, and what is a bad command; `Run`; how money and quantities are written |
| 2 | `catalog.go`, `stock.go`, `accounts.go` | `product`, `bulk`, `code`, `warehouse`, `receive`, `move`, `stock`; how a line is reserved in the warehouses; `pay`, `balance`, `customers`, `limit` |
| 3 | `orders.go`, `bill.go` | `order`, `add`, `remove`, `use`, `show`, `orders`; prices, discounts, taxes, and what a return gives back |
| 4 | `delivery.go` | `place`, `ship`, `cancel`, `return`; parcels, and the orders that wait |

## To go on from here

- **Pure.** Only `Run` reads and writes. Before changing a map or a slice that came in, `maps.Clone` or `slices.Clone` it; `append` to one
  that came in can write in its array. `TestRandom` checks it.
- A new command is a type in `commands.go`, its form in `readCommand`, and its `do`.
