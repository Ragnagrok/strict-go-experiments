# The four parts

`shop/types.go` is done and is everyone's: nobody changes it, nor a signature or the comment of one. Each part replaces the `panic("part N")`
of its own files, and touches no other. The comments of the signatures say what each gives and the order of its errors, already with the
five parts of SPEC.md together: where a part of it changes one before, the comment has the last word.

For all four:

- Every function is pure, but for `Run`. Before changing an element of a slice or a map that was received, clone it (`slices.Clone`,
  `maps.Clone`); before adding to a slice, `slices.Clip` or `slices.Clone` it.
- All is one package. So that no name is there twice when they are put together, **every name that a part adds at the level of the package,
  in its tests too, starts with the words given for it below**, and tests with `Test` and those words.
- What another part does is still a `panic`: read its comment, call it, and do not write a copy. Test, with values of `types.go` made
  by hand, what does not call others. Run only your tests, `go vet ./... && go test ./shop -run 'TestRead|TestWrite'`: those of others, and
  `TestSaysNothing`, fail until all is together.

| Part | Files, and the test of each | Its names start with | Calls |
| --- | --- | --- | --- |
| 1 | `read.go`, `write.go` | `read`, `write` | nothing |
| 2 | `find.go`, `catalogue.go`, `stock.go`, `drafts.go` | `find`, `catalogue`, `stock`, `draft` | nothing |
| 3 | `orders.go`, `shop_test.go` | `order`, `script` | parts 2 and 4 |
| 4 | `bill.go`, `accounts.go`, `shop.go` (its test is `run_test.go`) | `bill`, `account`, `run` | all |

## Part 1: reading and writing

- `read.go`: "Lines" of SPEC.md, and the form of every command, in its last version: decimals in QTY, `product SKU NAME PRICE [TAX] [kg]`, the W that may
  be left out, `limit CUSTOMER none`, `use ORDER none`, the six states of `orders`. An amount of 0.00 is bad but in `limit`.
- `write.go`: all that is written: money, quantities (with ` kg` or without), `stock`, `show`, a line of `orders`, a balance, the events.

## Part 2: the products, the stock and the drafts

- `find.go`: the first shop, and what others look for in one.
- `catalogue.go`: `product`, `bulk`, `code`, `warehouse`, `receive`, `move`.
- `stock.go`: reserving, releasing and sending the lines of an order, in the warehouses.
- `drafts.go`: `order`, `add`, `remove`, `use`.

## Part 3: the orders, and the scripts

- `orders.go`: `place`, `ship`, `cancel`, `return`, and the orders that wait.
- `shop_test.go`: the tests of the whole program, scripts through `Run` with what they have to write: every example of SPEC.md, the errors of
  each command and their order, and the cases in which its parts meet (a code and taxes on an order cancelled while sending; refunds that add up
  to all that was paid; an order that waits and then is placed, with the prices of when it was placed; the limit with one that would wait). Work out what
  they have to write from SPEC.md, by hand. They cannot pass until the parts are together: here they only have to pass `go vet`.

## Part 4: the money, and the program

- `bill.go`: the prices of today, what an order costs (code, net, tax of each line, total), and the refund. A price by a quantity is in
  thousandths of a cent. Cost by quantity, in a refund, does not fit in an int64: use `math/bits` or `math/big`.
- `accounts.go`: what a customer owes (orders Waiting, Placed, Sending and Shipped, less Refunded, less Paid), who is a customer, and `pay`, `limit`,
  `balance`, `customers`, with their error `noCustomer`.
- `shop.go`: `Run`, and the function, pure, that takes a shop and a command and gives the shop after it and what it writes. `show` and `orders`
  price each order before its bill. After a `receive`, `return` or `cancel` with no error it calls `placeWaiting`, whose events go after those
  of the command.

## Putting them together

Copy the files of each part, then `gofmt -l . ; go vet ./... && go test ./... && go build -o shop.bin .`
