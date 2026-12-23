# The four parts

SPEC.md is read whole, as its later sections change the earlier ones; each part does the final state of what is its own.
`shop/types.go` and `shop/command.go` are shared and finished: no part changes them. The comment on each function
says what it gives and its errors, in order, already with all five sections together.

| part | files in `shop/` | what it does of SPEC.md |
| --- | --- | --- |
| 1 | `shop.go`, `read.go`, `numbers.go` | **Reading and writing.** "Lines", the form of every command of all the sections (words, quotes, SKU, ORDER, QTY with decimals, AMOUNT, TAX, `kg`, DISCOUNT, states) and `bad command`; calling the method of each; how money and quantities are written |
| 2 | `catalog.go`, `stock.go`, `customers.go` | **What there is, and who owes.** `product`, `bulk`, `code`, `warehouse`, `receive`, `move`, `stock`; in which warehouses a line is reserved; `pay`, `balance`, `customers`, `limit` |
| 3 | `orders.go`, `bill.go`, `show.go` | **Orders and what they cost.** `order`, `add`, `remove`, `use`, `show`, `orders`; prices, `bulk`, discounts, the tax of each line, rounding; what is of today and what is kept |
| 4 | `place.go`, `ship.go`, `returns.go` | **What happens to an order.** `place`, waiting and the limit, `ship` and its parcels, `cancel` in each state, `return` and its refund |

## For all

- Write the bodies in your files, and your tests in `X_test.go` next to each `X.go` (part 1 also has `shop_test.go`, whose
  `answers` is for all to use). Only your files are taken back.
- Call what the other parts have by its comment, and do not write it again. Until all are together it panics, so a test that
  goes through it cannot pass yet: write it all the same, as a script with `answers`, see that `go vet ./...` passes, and
  leave it. Run those that need only your part, with `go test ./shop -run`, on values made by hand from the types.
- All is one package: name your own helpers and tests for what they are of (`TestBillHalfCent`, `reserveIn`), so that two
  parts do not choose the same name.
- A method checks all its errors before it changes anything.

## For each

- **1.** Only the space separates words. A quote is good only around a whole NAME or CUSTOMER: `"APPLE"` as a SKU is bad. What
  is left out has its value in `command.go`. A line may be longer than what `bufio.Scanner` takes by itself.
- **2.** `owes` gets the total of an order from `bill`. A warehouse has a line in `stock` if it has any, reserved or not.
- **3.** `code X -0.00` and `tax 10% 0.00` are written too. The price kept in `terms` is the one used, of `bulk` or not, and
  does not change when a line is later for fewer; the discount kept is counted again each time.
- **4.** `place` looks at the limit with `owes` and the `bill` of the draft, and only then calls `freeze`; a draft that is
  cancelled is frozen too. An order that waits is frozen when it begins to wait, and neither that nor the limit is looked at
  again when it is placed. Cancelling one that is sending leaves each line with what was sent of it, and takes out those of which
  nothing was. The refund is from `net + tax` of the line in `bill`, with `mulDiv`.

## Putting them together

Copy the files of each part, and `gofmt -l . && go vet ./... && go test ./... && go build -o shop.bin .`; then try the examples of SPEC.md.
