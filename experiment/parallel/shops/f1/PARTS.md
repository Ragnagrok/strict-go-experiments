# Where each thing is, in `shop/`

Every function is pure but for `Run`: a command takes a `Shop` and gives another. Before changing an element of a slice or a map that was
received, clone it. What a function adds at the level of the package starts with the words of its file.

| File | What it does | Its tests |
| --- | --- | --- |
| `types.go` | the types, the commands, the events and the text of the errors | |
| `read.go`, `write.go` | the form of each command; all that is written | `read_write_test.go` |
| `find.go` | the first shop, and looking for things in one | `stock_test.go` |
| `catalogue.go` | `product`, `bulk`, `code`, `warehouse`, `receive`, `move` | `stock_test.go` |
| `stock.go` | reserving, releasing and sending the lines of an order | `stock_test.go` |
| `drafts.go` | `order`, `add`, `remove`, `use` | `stock_test.go` |
| `orders.go` | `place`, `ship`, `cancel`, `return`, and the orders that wait | `orders_test.go` |
| `bill.go` | the prices of today, what an order costs, refunds | `bill_accounts_test.go` |
| `accounts.go` | what a customer owes, `pay`, `limit` | `bill_accounts_test.go` |
| `shop.go` | `Run`, and which function does each command | |

`shop_test.go` has scripts of the whole program, with what they write, and `random_test.go` what has to hold after any commands.
